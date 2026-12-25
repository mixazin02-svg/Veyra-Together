package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtcp"
	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"github.com/pion/webrtc/v4/pkg/media/h264reader"
)

// mediaPCStamped also returns the 10.1 owner-time stamper (hostext.go).
// With fec, video packets are also protected by parity (fec.go); with pace
// (11.1, pacer.go) they leave at an even rate.
// 13.1: with bwe, TWCC feedback and our delay-based estimate (bwe.go).
func mediaPCStamped(local, lan, tailscale bool, codec string, fec *fecEncoder, pace *pacer, bwe *bweWatch, relay ...rtc.ICEServer) (*rtc.PeerConnection, *rtc.TrackLocalStaticSample, *rtc.RTPSender, *hostStamper, error) {
	cap := rtpCapability(codec) // 11.9: H.264 or H.265
	if codec == "av1" {
		cap.MimeType = rtc.MimeTypeAV1
		cap.SDPFmtpLine = "profile=0"
	}
	me := &rtc.MediaEngine{}
	if e := me.RegisterCodec(rtc.RTPCodecParameters{RTPCodecCapability: cap, PayloadType: 105}, rtc.RTPCodecTypeVideo); e != nil {
		return nil, nil, nil, nil, e
	}
	// NACK retransmission and RTCP sender reports. Without a registry Pion
	// sends neither: a lost packet then costs a keyframe, and the receiver
	// reports carry no round trip.
	ir := &interceptor.Registry{}
	if bwe != nil {
		// 13.1: nearest the network, so NACKs for probe padding are
		// dropped before the responder resends them (bwe.go).
		ir.Add(&padFilter{rtt: bwe.roundTrip})
		if e := bwe.register(me, ir); e != nil {
			return nil, nil, nil, nil, e
		}
	}
	if e := rtc.ConfigureNack(me, ir); e != nil {
		return nil, nil, nil, nil, e
	}
	if e := rtc.ConfigureRTCPReports(ir); e != nil {
		return nil, nil, nil, nil, e
	}
	stamp := &hostStamper{}
	if e := registerHostExt(me); e != nil {
		return nil, nil, nil, nil, e
	}
	// The first interceptor added is the one nearest the network. A write
	// from the track passes the stamper, then the pacer, then FEC and NACK.
	// 11.1: the stamper reads the frame's time synchronously, so it stays
	// outside the pacer; FEC builds parity from packets as they leave.
	if fec != nil {
		ir.Add(fec)
	}
	if pace != nil {
		ir.Add(pace)
	}
	ir.Add(stamp)
	se := rtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(local)
	se.SetSCTPMinCwnd(fecWindow) // 13.2 (fec.go)
	applyRoute(&se, tailscale)   // the «Tailscale» choice (tailscale.go)
	config := mediaConfig(lan, relay)
	pc, e := rtc.NewAPI(rtc.WithMediaEngine(me), rtc.WithSettingEngine(se), rtc.WithInterceptorRegistry(ir)).NewPeerConnection(config)
	if e != nil {
		return nil, nil, nil, nil, e
	}
	track, e := rtc.NewTrackLocalStaticSample(cap, "render", "veyra", fec.trackOptions()...)
	if e != nil {
		pc.Close()
		return nil, nil, nil, nil, e
	}
	tr, e := pc.AddTransceiverFromTrack(track, rtc.RTPTransceiverInit{Direction: rtc.RTPTransceiverDirectionSendonly})
	if e != nil {
		pc.Close()
		return nil, nil, nil, nil, e
	}
	if fec != nil {
		if e := fec.attach(pc); e != nil {
			pc.Close()
			return nil, nil, nil, nil, e
		}
	}
	return pc, track, tr.Sender(), stamp, nil
}

type frameWriter func([]byte) error

func readFrames(src io.Reader, codec string, write frameWriter) error {
	if codec == "av1" {
		var header [32]byte
		if _, e := io.ReadFull(src, header[:]); e != nil {
			return e
		}
		if string(header[:4]) != "DKIF" || string(header[8:12]) != "AV01" {
			return errors.New("IVF header")
		}
		for {
			var h [12]byte
			if _, e := io.ReadFull(src, h[:]); e != nil {
				return e
			}
			size := binary.LittleEndian.Uint32(h[:4])
			if size == 0 || size > 16<<20 {
				return errors.New("IVF frame")
			}
			frame := make([]byte, size)
			if _, e := io.ReadFull(src, frame); e != nil {
				return e
			}
			if e := write(frame); e != nil {
				return e
			}
		}
	}
	reader, e := h264reader.NewReader(src)
	if e != nil {
		return e
	}
	var frame []byte
	for {
		n, e := reader.NextNAL()
		if e != nil {
			return e
		}
		if len(n.Data) == 0 {
			continue
		}
		typ := n.Data[0] & 31
		if typ != 7 && typ != 8 && typ != 1 && typ != 5 {
			continue
		}
		frame = append(frame, 0, 0, 0, 1)
		frame = append(frame, n.Data...)
		if typ == 1 || typ == 5 { // NVENC configured for one slice per frame
			if e := write(frame); e != nil {
				return e
			}
			frame = nil
		}
	}
}

// Read complete encoded access units with a strict size bound. The sender
// never queues an extra GOP or scans for a following slice to delimit one.
func readLive(src io.Reader, elapsed *atomic.Uint64, write frameWriter, onHost ...func(uint32)) error {
	var header [12]byte
	for {
		if _, e := io.ReadFull(src, header[:]); e != nil {
			return e
		}
		n := binary.LittleEndian.Uint32(header[:4])
		if n == 0 || n > 16<<20 {
			return errors.New("invalid VT8 frame size")
		}
		data := make([]byte, n)
		if _, e := io.ReadFull(src, data); e != nil {
			return e
		}
		us := binary.LittleEndian.Uint32(header[4:8])
		elapsed.Add(uint64(us))
		for _, f := range onHost {
			f(us)
		}
		if e := write(data); e != nil {
			return e
		}
	}
}

func (b *bridge) serveRTP(ctx context.Context, r vidRequest, in <-chan vidRequest, emit func(any) bool, fail func(string)) {
	if r.FPS == 0 {
		r.FPS = 60
	}
	// 10.5: without NVENC the picture goes through FFmpeg with AMF, Quick
	// Sync or x264 (encoder.go); VTEncode is NVENC only.
	// 11.9: H.265 only from VTEncode, on a GPU whose NVENC has it; otherwise
	// H.264, which every guest takes.
	fullHeight := r.Height
	if r.Codec == codecH264 || r.Codec == codecHEVC || r.Codec == codecAV1 {
		if r.Encoder = pickEncoder(); r.Encoder != encNVENC {
			r.Codec = codecH264
			r.Live = false
			r.Height = startHeight(r.Encoder, r.Height)
		} else if r.Codec == codecAV1 && r.Live && !av1Encoder(ctx) {
			r.Codec = codecH264
			if hevcEncoder() {
				r.Codec = codecHEVC
			}
		} else if r.Codec == codecHEVC && (!r.Live || !hevcEncoder()) {
			r.Codec = codecH264
		}
	}
	emit(map[string]any{"codec": r.Codec})
	// 14.1: a PC with an NVIDIA card starts with the spare encoder only until
	// the card answers.
	var better <-chan struct{}
	if r.Encoder != encNVENC && encoderNVIDIA() {
		emit(map[string]any{"note": spareNote(r.Encoder)})
		better = awaitNVENC(ctx, true, 10*time.Second, nvencWorks)
	}
	if _, e := encoderArgs(r); e != nil {
		fail(e.Error())
		return
	}
	var fec *fecEncoder
	if r.FEC {
		fec = newFECEncoder()
		fec.protect(r.FEC2, r.FEC3) // 13.3 (fecrs.go), 13.4 (fecwide.go)
	}
	pace := newPacer()
	bwe := newBWE(r.Rate) // 13.1: TWCC from a 13.1 friend (bwe.go)
	pc, track, sender, stamp, e := mediaPCStamped(false, r.LAN, r.Tailscale, r.Codec, fec, pace, bwe, r.Relay...)
	if e != nil {
		fail("Ошибка RTP")
		return
	}
	defer pc.Close()
	offer, e := videoDescription(ctx, pc, true)
	if e != nil || !emit(map[string]string{"sdp": offer}) {
		return
	}
	select {
	case <-ctx.Done():
		return
	case <-time.After(30 * time.Second):
		fail("Нет ответа RTP")
		return
	case ans := <-in:
		if len(ans.SDP) > 32768 || strings.Count(ans.SDP, "m=video ") != 1 || strings.Contains(ans.SDP, "m=audio ") || (strings.Contains(ans.SDP, "m=application ") && fec == nil) || pc.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: ans.SDP}) != nil {
			fail("Гость не поддерживает кодек. Попробуй H.264.")
			return
		}
	}
	reports := make(chan rtcp.ReceptionReport, 4)
	refresh := make(chan struct{}, 1)
	var broken atomic.Bool // 13.2: the friend lost a frame (netControl)
	live := r.Live
	// Live with the engine frame: VTEncode reads the virtual camera queue
	// itself. If that fails stop rather than sharing a different source.
	vcam := r.Live && r.Render
	srcLabel := func() string {
		if r.Render {
			return "кадр Veyra"
		}
		return "окно (WGC)"
	}
	source := srcLabel()
	var controls io.WriteCloser
	var encodeTime atomic.Uint64
	var encInfo atomic.Value // 11.3: what VTEncode reported (video9.go)
	var priorTime uint64
	var lastKey time.Time
	go func() {
		for {
			pkts, _, err := sender.ReadRTCP()
			if err != nil {
				return
			}
			for _, pkt := range pkts {
				if _, ok := pkt.(*rtcp.PictureLossIndication); ok {
					broken.Store(true)
					select { // an FFmpeg encoder takes no requests (controls is nil)
					case refresh <- struct{}{}:
					default:
					}
				}
				if fb, ok := pkt.(*rtcp.TransportLayerCC); ok {
					bwe.feedback(fb, time.Now())
				}
				if rr, ok := pkt.(*rtcp.ReceiverReport); ok && len(rr.Reports) > 0 {
					select {
					case reports <- rr.Reports[0]:
					default:
					}
				}
			}
		}
	}()
	var total, frames atomic.Uint64
	rate := netControl{rate: r.Rate, limit: r.Rate}
	ls := &liveState{height: r.Height, fps: r.FPS, render: r.Render, auto: r.Adaptive, cap: r.Rate, rate: &rate, tier: newTierControl(r.Height, r.FPS, r.Codec, time.Now()), codec: r.Codec}
	// 11.1: the pace follows the target bitrate, the path and the network
	// state; checked four times a second.
	budget := &frameBudget{} // 16.2: the whole bitrate at 30 frames too
	budget.start(r.FPS)
	faster := make(chan struct{}, 1)
	left := func(now time.Time) { // a frame left the encoder
		if budget.seen(now) {
			select {
			case faster <- struct{}{}:
			default:
			}
		}
	}
	repace := func(congested bool) {
		if congested = congested || rate.queued > 0 || rate.bad > 0; congested {
			pace.setTarget(rate.rate, icePath(pc), true)
			return
		}
		pace.setTarget(paceRate(rate.rate, budget.boost(), rate.limit), icePath(pc), false)
	}
	repace(false)
	var stop context.CancelFunc
	var done chan error
	halt := func() {
		if stop != nil {
			stop()
			<-done
			stop = nil
		}
	}
	defer halt()
	var hold framePause // 14.1: Veyra gives no frames for a while (pause.go)
	told := 0           // 16.2: the rate the running encoder was last told, Mbit/s
	launch := func() error {
		budget.start(r.FPS)
		told = rate.limit // every live encoder starts at the limit
		if !r.Render && !ownedWindow(r.HWND) {
			return errors.New("Окно закрыто")
		}
		// 11.0 Zero Copy: a Veyra with the Together stream encodes the frame
		// on the GPU itself (engine_windows.go); no camera, no VTEncode.
		// 11.9.1: H.265 too, from an engine that lists it; 13.0: AV1 (low-
		// overhead OBUs, the same samples VTEncode's IVF frames give Pion).
		if vcam && r.Height <= 1080 && (r.Codec == codecH264 || r.Codec == codecHEVC || r.Codec == codecAV1) {
			sub, kill := context.WithCancel(ctx)
			es, e := openEngineStream(sub, r.Height, r.FPS, rate.limit, r.Codec)
			if e == nil {
				source = "кадр Veyra · GPU"
				emit(map[string]any{"camera": false})
				ls.encLimit = rate.limit
				controls = es
				stop = kill
				done = make(chan error, 1)
				go func() {
					last := time.Now()
					err := es.streamFrames(&encodeTime, func(data []byte) error {
						now := time.Now()
						left(now)
						d := now.Sub(last)
						last = now
						if d < time.Millisecond || d > 100*time.Millisecond {
							d = time.Second / time.Duration(r.FPS)
						}
						if e := track.WriteSample(media.Sample{Data: data, Duration: d}); e != nil {
							return e
						}
						total.Add(uint64(len(data)))
						frames.Add(1)
						covers.offer(r.Codec, data) // 17.0 (cover.go)
						return nil
					}, stamp.set)
					es.Close()
					kill()
					done <- err
				}()
				return nil
			}
			kill()
			logEvent("rtp: engine stream: %v", e)
		}
		if r.Render {
			emit(map[string]any{"camera": true})
		}
		if r.Render && hold.on() && !waitFrames(ctx, 2*time.Second) {
			return noRender // 14.1: serveRTP tries again; never the window instead
		}
		if r.Render && !waitFrames(ctx, 8*time.Second) {
			// 10.7.1: the virtual camera is off: share the window rather than nothing.
			if !ownedWindow(r.HWND) {
				return noRender
			}
			logEvent("rtp: no Veyra frame, window capture instead")
			r.Render, ls.render = false, false
			vcam = false
			source = srcLabel()
			emit(map[string]any{"fellBack": true, "note": "Камера Veyra не включилась, поэтому показываем окно Veyra. Включите виртуальную камеру в настройках записи Veyra и выберите «Кадр Veyra» снова."})
		}
		r.Rate = rate.rate
		args, e := encoderArgs(r)
		if e != nil {
			return e
		}
		sub, kill := context.WithCancel(ctx)
		cmd := nativeExe(sub, "ffmpeg", args...)
		if live {
			from := fmt.Sprint(r.HWND)
			if vcam {
				from = fmt.Sprintf("vcam:%d", os.Getpid())
			}
			cmd = nativeExe(sub, "VTEncode", from, fmt.Sprint(r.Height), fmt.Sprint(r.FPS), fmt.Sprint(rate.limit), r.Codec)
			ls.encLimit = rate.limit
			encInfo.Store(encoderInfo{})
			if errs, e := cmd.StderrPipe(); e == nil {
				go watchEncoder(errs, &encInfo) // 11.3: sizes and profile
			}
			controls, e = cmd.StdinPipe()
			if e != nil {
				kill()
				return e
			}
		}
		var feed *renderReader
		if r.Render && !live {
			feed, e = openFrames(sub, r.FPS)
			if e != nil {
				kill()
				return e
			}
			cmd = nativeExe(sub, "ffmpeg", feed.args(r, args)...)
			cmd.Stdin = feed
		}
		pipe, e := cmd.StdoutPipe()
		if e != nil || cmd.Start() != nil {
			kill()
			if feed != nil {
				feed.close()
			}
			return errors.New("Ошибка запуска кодировщика " + encoderLabel(r.Encoder))
		}
		stop = kill
		done = make(chan error, 1)
		framed := live // 14.1: live may change while this encoder stops
		go func() {
			if feed != nil {
				defer feed.close()
			}
			last := time.Now()
			write := func(data []byte) error {
				now := time.Now()
				left(now)
				d := now.Sub(last)
				last = now
				if d < time.Millisecond || d > 100*time.Millisecond {
					d = time.Second / time.Duration(r.FPS)
				}
				if e := track.WriteSample(media.Sample{Data: data, Duration: d}); e != nil {
					return e
				}
				total.Add(uint64(len(data)))
				frames.Add(1)
				covers.offer(r.Codec, data)
				return nil
			}
			var err error
			if framed {
				err = readLive(pipe, &encodeTime, write, stamp.set)
				controls.Close()
			} else {
				err = readFrames(pipe, r.Codec, write)
			}
			kill()
			cmd.Wait()
			done <- err
		}()
		return nil
	}
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	last := time.Now()
	changed := last
	// 10.5: what the owner's screen shows next to its quality controls.
	// tell gives the running encoder its rate (16.2: for the frames that really
	// come), and only when it changed: NVENC answers every change with a keyframe.
	tell := func() error {
		if !live || controls == nil || stop == nil {
			return nil
		}
		v := encoderRate(rate.rate, budget.boost(), min(rate.limit, ls.encLimit))
		if v == told {
			return nil
		}
		if _, e := controls.Write([]byte{byte(v)}); e != nil {
			return e
		}
		told = v
		return nil
	}
	status := func(m map[string]any) map[string]any {
		m["height"], m["fps"], m["target"], m["limit"], m["auto"], m["encoder"], m["source"] = ls.height, ls.fps, rate.rate, rate.limit, r.Adaptive, encoderLabel(r.Encoder), map[bool]string{true: "frame", false: "window"}[r.Render]
		m["bwe"] = rate.bwe // 13.1: the path's estimate, 0 without TWCC
		return m
	}
	restart := func() error {
		halt()
		r.Height, r.FPS, r.Render = ls.height, ls.fps, ls.render
		vcam = live && r.Render
		source = srcLabel()
		logEvent("rtp: %dp%d %s at %d Mbit/s", r.Height, r.FPS, source, rate.rate)
		if e := launch(); e != nil {
			return e
		}
		tell() // VTEncode starts at the limit
		return nil
	}
	var sent, num uint64
	var silent int
	probed := false   // 13.1: the start probe ran (bwe.go)
	var warned string // 11.3: the small-source advice already shown
	var loss uint8
	for {
		select {
		case <-ctx.Done():
			return
		case <-done:
			stop = nil
			if r.Render && hold.begin(frames.Load(), time.Now()) {
				logEvent("rtp: Veyra stopped giving frames, waiting for it")
				emit(map[string]any{"paused": true})
				continue
			}
			if vcam {
				fail("Поток кадра Veyra остановлен. Проверьте камеру Veyra и драйвер NVIDIA или выберите источник «Окно Veyra».")
				return
			}
			fail("Захват видео остановлен (" + encoderLabel(r.Encoder) + "). Попробуйте другой источник или размер.")
			return
		case u := <-in:
			act := ls.apply(u, time.Now())
			r.Adaptive = ls.auto
			if hold.on() && stop == nil { // 14.1: no encoder now, the next start takes it all
				r.Height, r.FPS, r.Render = ls.height, ls.fps, ls.render
				vcam = live && r.Render
				source = srcLabel()
				emit(status(map[string]any{}))
				continue
			}
			switch act {
			case liveRestart:
				if e := restart(); e != nil {
					fail(e.Error())
					return
				}
			case liveRate:
				if tell() != nil {
					fail("Ошибка настройки NVENC")
					return
				}
			}
			if act != liveNone {
				changed = time.Now()
			}
			emit(status(map[string]any{}))
		case <-better: // 14.1: the NVIDIA card is there after all
			better = nil
			logEvent("rtp: NVENC answers, the show moves to it")
			r.Encoder, r.Live, live = encNVENC, true, true
			if ls.height < fullHeight && r.Adaptive {
				ls.height = fullHeight
				ls.tier = newTierControl(ls.height, ls.fps, r.Codec, time.Now())
			}
			emit(status(map[string]any{"note": nvencBack}))
			r.Height, r.FPS, r.Render = ls.height, ls.fps, ls.render
			vcam = r.Render
			source = srcLabel()
			if stop == nil {
				continue // the next start takes it all
			}
			if e := restart(); e != nil {
				fail(e.Error())
				return
			}
			changed = time.Now()
		case <-refresh:
			if controls != nil && stop != nil && time.Since(lastKey) > 400*time.Millisecond {
				if _, err := controls.Write([]byte{0}); err != nil {
					fail("Кодировщик NVENC недоступен. Обновите драйвер NVIDIA или выберите другой источник.")
					return
				}
				lastKey = time.Now()
			}
		case rr := <-reports:
			loss = bwe.loss(rr.FractionLost)
			sample := bwe.sample(time.Now())
			sample.loss, sample.jitter, sample.broken = loss, time.Duration(rr.Jitter)*time.Second/90000, broken.Swap(false)
			if sample.rtt == 0 { // no TWCC (13.2: that round trip is smoothed, and known from a 13.1 friend too)
				sample.rtt = roundTrip(time.Now(), rr.LastSenderReport, rr.Delay)
			}
			if fec != nil {
				fec.runs.Store(rate.run(sample, time.Now(), bwe.lossRun(time.Now())))
				fec.adapt(rate.parity(sample, time.Now()))
			}
			// changed: the encoder's last start or a request; the rate's own
			// changes settle by rate.ready.
			if !r.Adaptive || stop == nil || time.Since(changed) <= 5*time.Second || !rate.ready(sample, time.Now()) {
				rate.note(sample, time.Now())
			} else {
				ls.tier.boost = budget.boost()
				rateChanged, tierChanged := ls.tier.adapt(&rate, sample, time.Now())
				if !rateChanged && !tierChanged {
					continue
				}
				if tierChanged {
					// 10.4: a new size or frame rate needs a new encoder.
					cur := ls.tier.current()
					ls.height, ls.fps = cur.height, cur.fps
					if e := restart(); e != nil {
						fail(e.Error())
						return
					}
					changed = time.Now()
				} else if live {
					if tell() != nil {
						fail("Ошибка настройки NVENC")
						return
					}
				} else {
					halt()
					if e := launch(); e != nil {
						fail(e.Error())
						return
					}
					changed = time.Now()
				}
			}
		case <-faster: // 16.2: more frames than a moment ago: fewer bits for each, at once
			if tell() != nil {
				fail("Ошибка настройки NVENC")
				return
			}
		case now := <-tick.C:
			ls.tier.boost = budget.boost()
			if r.Adaptive && stop != nil && live && now.Sub(changed) > 2*time.Second && rate.comeBack(bwe.sample(now), now) {
				logEvent("rtp: the stall is over, rate now %d", rate.rate)
			}
			if tell() != nil {
				fail("Ошибка настройки NVENC")
				return
			}
			// 13.1: a sharp fall of the path estimate acts before the next
			// receiver report (netControl.fast).
			if est := bwe.sample(now); r.Adaptive && stop != nil && now.Sub(changed) > 2*time.Second && rate.fast(est, now) {
				logEvent("rtp: path estimate %d Mbit/s, rate now %d", est.bwe, rate.rate)
				// 16.2: a stall may pass in a second; a new picture size costs one
				tierChanged := est.heal == 0 && ls.tier.step(rate.rate, now)
				if tierChanged {
					cur := ls.tier.current()
					ls.height, ls.fps = cur.height, cur.fps
				}
				if tierChanged {
					if e := restart(); e != nil {
						fail(e.Error())
						return
					}
					changed = time.Now()
				} else if live {
					if tell() != nil {
						fail("Ошибка настройки NVENC")
						return
					}
				} else {
					halt()
					if e := launch(); e != nil {
						fail(e.Error())
						return
					}
					changed = now
				}
			}
			repace(loss >= 5) // 2% or more lost
			b.Lock()
			ended := b.ended || now.Sub(b.beat) > 10*time.Second
			b.Unlock()
			// 10.7.1: the engine frame does not need the window on screen.
			if ended || (!r.Render && !ownedWindow(r.HWND)) {
				fail("Сеанс прерван или окно свёрнуто.")
				return
			}
			if hold.on() {
				switch {
				case hold.over(frames.Load()):
					logEvent("rtp: Veyra gives frames again after %v", hold.end(now).Round(100*time.Millisecond))
					emit(map[string]any{"paused": false})
				case hold.expired(now):
					fail("Veyra две минуты не показывает игру. Запустите источник и позовите друга снова.")
					return
				case stop == nil && now.Sub(changed) < time.Second:
					continue // one try a second
				}
				silent = 0
			}
			if pc.ConnectionState() == rtc.PeerConnectionStateConnected && stop == nil {
				// 13.1: before the first frame, a short probe tells what the
				// path carries (bwe.go); the picture starts at that rate.
				probedNow := false
				if !probed && r.Adaptive && !bwe.on() && icePath(pc) != "lan" {
					// 13.3: a friend before 13.1 answers no probe.
					probed = true
					probedNow = rate.feelOut()
				}
				if !probed && r.Adaptive && bwe.on() {
					probed, probedNow = true, true
					want := rate.rate
					got, lost := bwe.probe(ctx, track.GeneratePadding, want+want/4)
					start := probeStart(want, got, lost)
					logEvent("rtp: probe %.1f Mbit/s arrived (%.0f%% lost), start at %d of %d", got, lost*100, start, want)
					if start < want {
						rate.cut(start, int(got), time.Now())
						if ls.tier.step(rate.rate, time.Now()) {
							cur := ls.tier.current()
							ls.height, ls.fps = cur.height, cur.fps
							r.Height, r.FPS = cur.height, cur.fps
						}
					}
					if got > 0 {
						rate.bwe = int(got)
					}
				}
				if e := launch(); e != nil {
					if hold.on() {
						changed = time.Now()
						continue
					}
					fail(e.Error())
					return
				}
				if probedNow || hold.on() {
					tell() // VTEncode starts at the limit
				}
				changed = time.Now()
			}
			n, f := total.Load(), frames.Load()
			if now.Sub(last) < time.Second {
				continue
			}
			if n == sent {
				silent++
			} else {
				silent = 0
			}
			if silent == 2 && r.Render && !hold.on() && hold.begin(f, now) {
				logEvent("rtp: no frames from Veyra")
				emit(map[string]any{"paused": true})
			}
			if silent > 20 {
				fail("Нет кадров RTP. Проверь соединение и кодек.")
				return
			}
			sec := now.Sub(last).Seconds()
			timing := ""
			if live && f > num {
				us := encodeTime.Load()
				label := " · NVENC %.1f мс"
				if vcam {
					label = " · кадр→пакет %.1f мс"
				}
				timing = fmt.Sprintf(label, float64(us-priorTime)/1000/float64(f-num))
				priorTime = us
			}
			enc, _ := encInfo.Load().(encoderInfo)
			qAvg, qPeak := pace.waits() // 13.1: the send queue (pacer.go)
			if !emit(status(map[string]any{"queueMs": qAvg, "queuePeakMs": qPeak, "sentFps": float64(f-num) / sec, "loss": float64(loss) * 100 / 256, "rate": float64(n-sent) * 8e-6 / sec, "bytes": n, "details": fmt.Sprintf("%s · %s · %s · %.0f FPS · цель %d Мбит/с · потери %.1f%%", codecLabel(r.Codec), encoderLabel(r.Encoder), source, float64(f-num)/sec, rate.rate, float64(loss)*100/256) + ls.tier.note() + enc.summary() + rate.summary() + timing + pace.summary() + fecLine(fec)})) {
				return
			}
			if note := enc.smallSource(ls.height); note != "" && note != warned {
				warned = note
				emit(map[string]any{"note": note})
			}
			last = now
			sent = n
			num = f
		}
	}
}

// receiveRTP is the guest half of Native RTP (9.3.1): the owner's RTP track
// is received here and played by VTPlay from raw H.264 instead of the
// browser's video element. Errors marked retry ask the owner to restart RTP.
func (b *bridge) receiveRTP(ctx context.Context, r vidRequest, emit func(any) bool, fail func(string)) {
	retry := func(s string) { emit(map[string]any{"error": s, "retry": true}) }
	pc, e := rtpGuestWithConfig(false, r.Tailscale, mediaConfig(r.LAN, r.Relay))
	if e != nil {
		fail("Ошибка RTP")
		return
	}
	defer pc.Close()
	tracks := make(chan *rtc.TrackRemote, 1)
	var extID atomic.Uint32
	pc.OnTrack(func(t *rtc.TrackRemote, rr *rtc.RTPReceiver) {
		if codecOfMime(t.Codec().MimeType) == "" {
			return
		}
		extID.Store(hostExtID(rr))
		go drainRTCP(rr) // 13.2 (rtpguest.go)
		select {
		case tracks <- t:
		default:
		}
	})
	lost := make(chan string, 1)
	gone := make(chan string, 1)
	abort := func(ch chan string, s string) {
		select {
		case ch <- s:
		default:
		}
	}
	pc.OnConnectionStateChange(func(s rtc.PeerConnectionState) {
		if s == rtc.PeerConnectionStateFailed || s == rtc.PeerConnectionStateClosed {
			abort(lost, "Соединение RTP потеряно.")
		}
	})
	// 10.2: parity from a 10.2 owner (fec.go)
	var fec *fecDecoder
	if strings.Contains(r.SDP, "m=application ") {
		dc, err := fecChannel(pc)
		if err != nil {
			fail("Ошибка RTP")
			return
		}
		fec = newFECDecoder()
		dc.OnMessage(func(m rtc.DataChannelMessage) {
			if !m.IsString {
				fec.push(fec.parity(m.Data))
			}
		})
	}
	if applyRTPOffer(pc, r.SDP) != nil {
		fail("Ошибка приглашения RTP")
		return
	}
	sdp, err := videoDescription(ctx, pc, false)
	if err != nil || !emit(map[string]any{"sdp": sdp}) {
		return
	}
	stats := &rtpStats{}
	var playerLine atomic.Value
	var playing bool
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	start := time.Now()
	last := start
	lastFrame := start
	var total, frames uint64
	var window netWindow // 13.3 (nethealth.go)
	for {
		select {
		case <-ctx.Done():
			return
		case s := <-lost:
			retry(s)
			return
		case s := <-gone:
			fail(s)
			return
		case t := <-tracks:
			if playing {
				continue
			}
			playing = true
			mode := "cpu"
			if r.GPU9 {
				mode = "gpu"
			}
			var parent uintptr
			if r.Embed {
				parent = embedParent()
			}
			cmd := nativeExe(ctx, "VTPlay", playerArgs8(mode, parent, codecOfMime(t.Codec().MimeType))...)
			if errs, err := cmd.StderrPipe(); err == nil {
				go watchPlayer(errs, &playerLine)
			}
			stdin, err := cmd.StdinPipe()
			if err != nil || cmd.Start() != nil {
				fail("Не удалось открыть проигрыватель.")
				return
			}
			pid := uint32(cmd.Process.Pid)
			nativeViewer.Store(pid)
			defer nativeViewer.CompareAndSwap(pid, 0)
			if parent != 0 {
				go adoptPlayer(ctx, parent, pid)
			}
			go func() {
				err := cmd.Wait()
				nativeViewer.CompareAndSwap(pid, 0)
				if err != nil && ctx.Err() == nil {
					abort(lost, "Сбой видеодекодера.")
					return
				}
				abort(gone, "Проигрыватель закрыт. При ошибке отключи GPU-вывод.")
			}()
			stats.hostID.Store(extID.Load())
			go func() {
				err := pumpRTP(ctx, t, stdin, func() { sendPLI(pc, t) }, stats, fec)
				stdin.Close()
				if ctx.Err() == nil {
					if errors.Is(err, io.EOF) {
						abort(lost, "Поток RTP завершён.")
					} else {
						abort(lost, "Ошибка видеодекодера.")
					}
				}
			}()
			lastFrame = time.Now()
		case now := <-tick.C:
			b.Lock()
			ended := b.ended || now.Sub(b.beat) > 10*time.Second
			b.Unlock()
			if ended {
				fail("Сеанс остановлен.")
				return
			}
			if !playing {
				if now.Sub(start) > 45*time.Second {
					fail("Нет прямого соединения для видео. Попробуйте сеть TURN.")
					return
				}
				continue
			}
			f := stats.frames.Load()
			if f != frames {
				lastFrame = now
			}
			if ownerPaused.Load() {
				lastFrame = now // 14.1: Veyra there rebuilds its picture, nothing broke
			}
			if now.Sub(lastFrame) > 12*time.Second {
				retry("Нет кадров RTP.")
				return
			}
			if now.Sub(last) < time.Second {
				continue
			}
			n := stats.bytes.Load()
			sec := now.Sub(last).Seconds()
			player, _ := playerLine.Load().(string)
			details := fmt.Sprintf("%.0f FPS · пропущено %d · запросов IDR %d", float64(f-frames)/sec, stats.skipped.Load(), stats.plis.Load())
			owner, spread, timed := stats.timing.p50()
			if owner > 0 {
				details += fmt.Sprintf(" · у владельца %.1f мс", owner)
			}
			if timed {
				details += fmt.Sprintf(" · приход кадра %.1f мс", spread)
			}
			if fec != nil {
				details += fmt.Sprintf(" · FEC восстановил %d", fec.recovered.Load())
			}
			// 11.0: gaps that waited for a retransmission and the wait (rtpguest.go lossWait)
			if g := stats.gaps.Load(); g > 0 {
				details += fmt.Sprintf(" · разрывы %d, не дождались %d", g, stats.gapSkips.Load())
			}
			details += fmt.Sprintf(" · окно потерь %d мс", stats.waitMs.Load())
			if stats.waiting.Load() {
				details += " · ждём ключевой кадр"
			}
			// 11.0: the same numbers one by one for the diagnostics page
			diag := map[string]any{"path": icePath(pc), "jitterMs": float64(stats.jitterUs.Load()) / 1000, "gaps": stats.gaps.Load(), "gapSkips": stats.gapSkips.Load(), "lossWaitMs": stats.waitMs.Load(), "plis": stats.plis.Load(), "skipped": stats.skipped.Load()}
			if fec != nil {
				diag["fec"] = fec.recovered.Load()
			}
			network := window.add(stats.counts(now)) // 13.3
			network.Jitter = float64(stats.jitterUs.Load()) / 1000
			if !emit(map[string]any{"net": &network, "ownerMs": owner, "spreadMs": spread, "rate": float64(n-total) * 8e-6 / sec, "bytes": n, "frames": f, "queue": 0, "focus": foregroundPID() == nativeViewer.Load(), "stalled": now.Sub(lastFrame) > 2500*time.Millisecond, "player": player, "details": details, "diag": diag}) {
				return
			}
			last = now
			total = n
			frames = f
		}
	}
}
