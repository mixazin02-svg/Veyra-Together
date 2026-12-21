package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/interceptor"
	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"github.com/pion/webrtc/v4/pkg/media/h264reader"
)

// Manual end-to-end harness: VT_PANEL=owner|guest go test -run TestPanelHarness -timeout 10m
// serves the real panel; the owner also plays a fake Xbox V2 player and logs what reaches it.
func TestPanelHarness(t *testing.T) {
	role := os.Getenv("VT_PANEL")
	if role == "" {
		t.Skip("manual harness")
	}
	startOnce.Do(start)
	fmt.Println("URL", uiURL)
	// 10.0 native guest: VT_NG_SINK=dir stores what VTPlay and the audio sink would get.
	if dir := os.Getenv("VT_NG_SINK"); dir != "" {
		openVideoFeed = func(ctx context.Context, gpu bool) (*videoFeed, error) {
			f, err := os.Create(filepath.Join(dir, "video.h264"))
			if err != nil {
				return nil, err
			}
			return &videoFeed{w: f, stats: &rtpStats{}, line: &atomic.Value{}, alive: func() bool { return true }, close: func() { f.Close() }}, nil
		}
		n := 0
		openAudioSink = func(ctx context.Context, volume int) (io.WriteCloser, error) {
			n++
			return os.Create(filepath.Join(dir, fmt.Sprintf("audio%d-v%d.ogg", n, volume)))
		}
	}
	// 10.7: the native guest takes Native RTP and only counts the packets,
	// so two native PCs reach a ready session on Linux.
	if os.Getenv("VT_NG_RTP") != "" {
		nativeRTPAvailable = true
		receiveNativeRTP = func(ctx context.Context, b *bridge, sdp string, gpu bool, route string, relay []rtc.ICEServer, emit func(any) bool) {
			pc, err := rtpGuestPC(true)
			if err != nil {
				emit(map[string]any{"error": err.Error()})
				return
			}
			defer pc.Close()
			var pkts atomic.Uint64
			pc.OnTrack(func(t *rtc.TrackRemote, _ *rtc.RTPReceiver) {
				for {
					if _, _, err := t.ReadRTP(); err != nil {
						return
					}
					pkts.Add(1)
				}
			})
			if err := applyRTPOffer(pc, sdp); err != nil {
				emit(map[string]any{"error": err.Error()})
				return
			}
			answer, err := videoDescription(ctx, pc, false)
			if err != nil {
				emit(map[string]any{"error": err.Error()})
				return
			}
			emit(map[string]any{"sdp": answer})
			for {
				select {
				case <-ctx.Done():
					return
				case <-time.After(time.Second):
					emit(map[string]any{"frames": pkts.Load(), "rate": 1.0, "player": "harness"})
				}
			}
		}
	}
	// 10.2 native owner: Native RTP from an H.264 file instead of VTEncode.
	if file := os.Getenv("VT_OWNER_H264"); file != "" {
		ownerVideo = func(ctx context.Context, b *bridge, r vidRequest, in <-chan vidRequest, emit func(any) bool, fail func(string)) {
			// The watchdog of serveRTP (video7_windows.go): a session that is
			// ended or has no heartbeat for 10 s stops the video (10.6.2).
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()
			go func() {
				for range time.Tick(time.Second) {
					b.Lock()
					ended := b.ended || time.Since(b.beat) > 10*time.Second
					b.Unlock()
					if ctx.Err() != nil {
						return
					}
					if ended {
						fmt.Println("HARNESS watchdog: session ended")
						fail("Сеанс прерван или окно свёрнуто.")
						cancel()
						return
					}
				}
			}()
			harnessVideo(ctx, file, r, in, emit, fail)
		}
	}
	if role == "owner" {
		c, _, err := websocket.DefaultDialer.Dial("ws://127.0.0.1:"+playerPort+"/v2", nil)
		if err != nil {
			t.Fatal(err)
		}
		c.WriteMessage(websocket.TextMessage, []byte(playerSecret))
		c.WriteMessage(websocket.TextMessage, []byte("ready"))
		go func() {
			for range time.Tick(400 * time.Millisecond) {
				c.WriteMessage(websocket.TextMessage, []byte("ready"))
			}
		}()
		start := time.Now()
		for {
			_, msg, err := c.ReadMessage()
			if err != nil {
				t.Fatal(err)
			}
			fmt.Printf("XBOX %.1f %x\n", float64(time.Since(start).Microseconds())/1000, msg)
		}
	}
	select {}
}

func harnessVideo(ctx context.Context, file string, r vidRequest, in <-chan vidRequest, emit func(any) bool, fail func(string)) {
	me := &rtc.MediaEngine{}
	if me.RegisterCodec(rtc.RTPCodecParameters{RTPCodecCapability: h264Capability(), PayloadType: 105}, rtc.RTPCodecTypeVideo) != nil {
		fail("codec")
		return
	}
	ir := &interceptor.Registry{}
	rtc.ConfigureNack(me, ir)
	rtc.ConfigureRTCPReports(ir)
	var fec *fecEncoder
	if r.FEC {
		fec = newFECEncoder()
		ir.Add(fec)
	}
	se := rtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(true)
	pc, err := rtc.NewAPI(rtc.WithMediaEngine(me), rtc.WithInterceptorRegistry(ir), rtc.WithSettingEngine(se)).NewPeerConnection(rtc.Configuration{})
	if err != nil {
		fail("pc")
		return
	}
	defer pc.Close()
	track, _ := rtc.NewTrackLocalStaticSample(h264Capability(), "render", "veyra")
	tr, _ := pc.AddTransceiverFromTrack(track, rtc.RTPTransceiverInit{Direction: rtc.RTPTransceiverDirectionSendonly})
	go func() {
		for {
			if _, _, err := tr.Sender().ReadRTCP(); err != nil {
				return
			}
		}
	}()
	if fec != nil {
		dc, _ := fecChannel(pc)
		dc.OnOpen(func() { send := func(b []byte) { dc.Send(b) }; fec.send.Store(&send) })
	}
	offer, err := videoDescription(ctx, pc, true)
	if err != nil || !emit(map[string]string{"sdp": offer}) {
		return
	}
	select {
	case <-ctx.Done():
		return
	case a := <-in:
		if pc.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: a.SDP}) != nil {
			fail("answer")
			return
		}
	}
	fmt.Println("OWNER-VIDEO answered fec", r.FEC, "rate", r.Rate, "height", r.Height, "render", r.Render)
	var sent atomic.Uint64
	go func() {
		for range time.Tick(time.Second) {
			if ctx.Err() != nil {
				return
			}
			n := sent.Swap(0)
			emit(map[string]any{"rate": float64(n) * 8e-6, "details": "harness H.264" + fecLine(fec)})
		}
	}()
	frame := time.Second / 30
	for ctx.Err() == nil {
		f, err := os.Open(file)
		if err != nil {
			fail("file")
			return
		}
		rd, err := h264reader.NewReader(f)
		if err != nil {
			f.Close()
			fail("reader")
			return
		}
		for ctx.Err() == nil {
			nal, err := rd.NextNAL()
			if err != nil {
				break
			}
			d := time.Duration(0)
			if nal.UnitType == h264reader.NalUnitTypeCodedSliceNonIdr || nal.UnitType == h264reader.NalUnitTypeCodedSliceIdr {
				d = frame
			}
			track.WriteSample(media.Sample{Data: nal.Data, Duration: d})
			sent.Add(uint64(len(nal.Data)))
			if d > 0 {
				time.Sleep(d)
			}
		}
		f.Close()
	}
}
