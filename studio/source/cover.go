// SPDX-License-Identifier: GPL-3.0-only
package main

// 18.0: the colours of a game. Around the picture the guest sees a wall of dots
// that takes its colours from the last game with this friend (DotHalo, Dots.cpp).
// They come from a small frame of the video that is being received anyway: a
// keyframe now and then, decoded once by the packed ffmpeg.exe. It
// stays on this PC, beside the friends list, and goes away with the friend or
// with the setting. In 17.0 the same frame lay behind every page, in full size,
// and the owner took one too.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const coverW, coverH = 480, 270

// ---- taking a frame ---------------------------------------------------------

// coverTaker picks keyframes out of the running video. offer is on the path of
// every frame, so all it does most of the time is one look at a clock.
type coverTaker struct {
	next  atomic.Int64 // Unix ms: no keyframe is wanted before that
	mu    sync.Mutex
	key   string // of the session: it finds the friend (friends.go)
	best  float64
	pic   *image.RGBA
	busy  bool
	runs  int
	since time.Time // the game began
}

var covers coverTaker

const (
	coverFirst = 25 * time.Second // whichever game it is today: until then the dots have the colours of the last one
	coverEvery = 3 * time.Minute
	coverMost  = 12 // the first half hour: enough to choose from
)

// begin starts a game with the friend of this key, "" while nobody knows them.
func (c *coverTaker) begin(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.key, c.best, c.pic, c.runs = key, 0, nil, 0
	c.since = time.Now()
	if readView().Frames == "off" {
		c.next.Store(0)
		return
	}
	c.next.Store(time.Now().Add(coverFirst).UnixMilli())
}

// known says who it is once the two have made friends during the game.
func (c *coverTaker) known(key string) {
	c.mu.Lock()
	c.key = key
	pic := c.pic
	c.mu.Unlock()
	if pic != nil {
		saveCover(key, pic)
	}
}

// end is the end of a game that lasted so many seconds; the friend's history
// remembers it («Вчера играли 1 ч 20 мин») and its average ping.
func (c *coverTaker) end(role string, seconds, ping int) {
	c.mu.Lock()
	key, since := c.key, c.since
	c.next.Store(0)
	c.key, c.pic = "", nil
	c.mu.Unlock()
	if key != "" && seconds > 0 {
		go playedWith(key, role, since, seconds, ping)
	}
}

// offer sees every encoded frame. Only a whole keyframe that is due is copied.
func (c *coverTaker) offer(codec string, data []byte) {
	next := c.next.Load()
	if next == 0 || time.Now().UnixMilli() < next || !keyframe(codec, data) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busy || c.next.Load() != next {
		return
	}
	c.busy = true
	if c.runs++; c.runs >= coverMost {
		c.next.Store(0)
	} else {
		c.next.Store(time.Now().Add(coverEvery).UnixMilli())
	}
	au, key := append([]byte(nil), data...), c.key
	go func() {
		defer guard("cover")
		pic, err := decodeFrame(codec, au)
		c.mu.Lock()
		c.busy = false
		if err != nil || c.key != key && c.key == "" {
			c.mu.Unlock()
			if err != nil {
				logEvent("cover: %v", err)
			}
			return
		}
		worth := frameWorth(pic)
		// a later frame is more likely the game itself than its menu
		if worth <= 0 || worth < c.best*0.85 {
			c.mu.Unlock()
			return
		}
		c.best, c.pic, key = worth, pic, c.key
		c.mu.Unlock()
		saveCover(key, pic)
	}()
}

// keyframe reports whether an access unit can be decoded on its own. It stops
// at the first slice, so it does not read a frame through.
func keyframe(codec string, b []byte) bool {
	if codec == codecAV1 {
		for len(b) > 1 {
			kind, ext, size := b[0]>>3&15, b[0]&4 != 0, b[0]&2 != 0
			if kind == 1 {
				return true // a sequence header: VTEncode and NVENC send it with every keyframe
			}
			at := 1
			if ext {
				at++
			}
			if !size || kind != 2 {
				return false
			}
			n, shift := 0, 0
			for ; at < len(b); at++ {
				n |= int(b[at]&127) << shift
				shift += 7
				if b[at]&128 == 0 {
					at++
					break
				}
			}
			if at+n > len(b) {
				return false
			}
			b = b[at+n:]
		}
		return false
	}
	for i := 0; i+4 < len(b); i++ {
		if b[i] != 0 || b[i+1] != 0 || b[i+2] != 1 {
			continue
		}
		if h := b[i+3]; codec == codecHEVC {
			if t := h >> 1 & 63; t < 32 {
				return t >= 16 && t <= 21
			}
		} else if t := h & 31; t >= 1 && t <= 5 {
			return t == 5
		}
		i += 3
	}
	return false
}

// decodeFrame turns one keyframe into a picture of coverW x coverH.
func decodeFrame(codec string, au []byte) (*image.RGBA, error) {
	kind := map[string]string{codecH264: "h264", codecHEVC: "hevc", codecAV1: "obu"}[codec]
	if kind == "" {
		return nil, errors.New("codec " + codec)
	}
	if codec == codecAV1 && (len(au) < 2 || au[0] != 0x12) {
		au = append([]byte{0x12, 0}, au...) // a temporal delimiter
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	size := strconv.Itoa(coverW) + ":" + strconv.Itoa(coverH)
	cmd := coverTool(ctx, "-hide_banner", "-loglevel", "error", "-threads", "1", "-f", kind, "-i", "pipe:0", "-frames:v", "1",
		"-vf", "scale="+size+":force_original_aspect_ratio=increase:in_color_matrix=bt709:in_range=tv:flags=area,crop="+size+",format=rgba", "-f", "rawvideo", "pipe:1")
	cmd.Stdin = bytes.NewReader(au)
	var out, said bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &limitWriter{&said, 400}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	if err := cmd.Wait(); out.Len() < coverW*coverH*4 {
		return nil, errors.New("no picture: " + strings.TrimSpace(said.String()) + " " + errText(err))
	}
	return &image.RGBA{Pix: out.Bytes()[:coverW*coverH*4], Stride: coverW * 4, Rect: image.Rect(0, 0, coverW, coverH)}, nil
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

type limitWriter struct {
	w io.Writer
	n int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if k := min(l.n, len(p)); k > 0 {
		l.w.Write(p[:k])
		l.n -= k
	}
	return len(p), nil
}

// frameWorth says how good a frame is as a picture: 0 for a black, white or
// empty one, more for one with light, colour and detail all over it.
func frameWorth(p *image.RGBA) float64 {
	b := p.Bounds()
	var n, sum, sq, chroma float64
	full := 0 // parts of the picture that show something
	const cells = 8
	for cy := 0; cy < cells; cy++ {
		for cx := 0; cx < cells; cx++ {
			var k, s, q float64
			for y := b.Min.Y + cy*b.Dy()/cells; y < b.Min.Y+(cy+1)*b.Dy()/cells; y += 2 {
				for x := b.Min.X + cx*b.Dx()/cells; x < b.Min.X+(cx+1)*b.Dx()/cells; x += 2 {
					c := p.RGBAAt(x, y)
					l := 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
					k, s, q = k+1, s+l, q+l*l
					chroma += float64(max(c.R, c.G, c.B) - min(c.R, c.G, c.B))
				}
			}
			if k > 0 && q/k-(s/k)*(s/k) > 36 {
				full++
			}
			n, sum, sq = n+k, sum+s, sq+q
		}
	}
	if n == 0 {
		return 0
	}
	mean, dev := sum/n, math.Sqrt(max(0, sq/n-(sum/n)*(sum/n)))
	if mean < 14 || mean > 238 || dev < 12 || full < cells*cells/4 {
		return 0
	}
	light := 1 - math.Abs(mean-105)/170 // neither night nor snow
	return light * (0.4 + min(1, dev/58)) * (0.4 + min(1, chroma/n/70)) * (0.4 + float64(full)/(cells*cells))
}

// ---- keeping it ----------------------------------------------------------------

func coverDir() (string, error) {
	dir, err := togetherDir()
	return filepath.Join(dir, "frames"), err
}

var coverLock sync.Mutex

// saveCover keeps the frame for the friend of this key; without one (played by a
// code, not friends yet) nothing is written.
func saveCover(key string, pic *image.RGBA) {
	id := friendIDOf(key)
	dir, err := coverDir()
	if id == "" || err != nil {
		return
	}
	var out bytes.Buffer
	if err = jpeg.Encode(&out, pic, &jpeg.Options{Quality: 88}); err != nil {
		return
	}
	stamp := id + "-" + strconv.FormatInt(time.Now().Unix(), 36)
	coverLock.Lock()
	defer coverLock.Unlock()
	if err = os.MkdirAll(dir, 0700); err == nil {
		err = os.WriteFile(filepath.Join(dir, stamp+coverEnd), out.Bytes(), 0600)
	}
	if err != nil {
		logEvent("cover: %v", err)
		return
	}
	dropFiles(dir, id+"-", stamp+"-")
}

const coverEnd = "-tile.jpg" // the name 17.0 gave to the small one

// tidyCovers removes the four large pictures 17.0 kept for every friend.
func tidyCovers() {
	dir, err := coverDir()
	if err != nil {
		return
	}
	coverLock.Lock()
	defer coverLock.Unlock()
	list, _ := os.ReadDir(dir)
	for _, f := range list {
		if n := f.Name(); strings.HasSuffix(n, "dark.jpg") || strings.HasSuffix(n, "light.jpg") {
			os.Remove(filepath.Join(dir, n))
		}
	}
}

// dropFiles removes the pictures that start with prefix, but not those of keep.
func dropFiles(dir, prefix, keep string) {
	list, _ := os.ReadDir(dir)
	for _, f := range list {
		if n := f.Name(); strings.HasPrefix(n, prefix) && strings.HasSuffix(n, ".jpg") && (keep == "" || !strings.HasPrefix(n, keep)) {
			os.Remove(filepath.Join(dir, n))
		}
	}
}

// dropCover forgets the frame of a friend who was removed; "" forgets all.
func dropCover(id string) {
	if dir, err := coverDir(); err == nil {
		coverLock.Lock()
		defer coverLock.Unlock()
		if id != "" {
			id += "-"
		}
		dropFiles(dir, id, "")
	}
}

// coverList finds the frames of the friends: id to address.
func coverList() map[string]string {
	out := map[string]string{}
	dir, err := coverDir()
	if err != nil {
		return out
	}
	list, _ := os.ReadDir(dir) // by name: the newest of a friend comes last
	for _, f := range list {
		name, ok := strings.CutSuffix(f.Name(), coverEnd)
		id, _, two := strings.Cut(name, "-")
		if !ok || !two {
			continue
		}
		path := filepath.ToSlash(filepath.Join(dir, name+coverEnd))
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		out[id] = (&url.URL{Scheme: "file", Path: path}).String()
	}
	return out
}

// viewFrames reads and, with "on" or "off", sets whether frames are kept. Off
// also removes the ones that are there.
func viewFrames(code string) []byte {
	v := readView()
	if code == "on" || code == "off" {
		v.Frames = map[string]string{"off": "off"}[code]
		writeView(v)
		if code == "off" {
			covers.next.Store(0)
			dropCover("")
		}
	}
	out, _ := json.Marshal(map[string]bool{"on": v.Frames != "off"})
	return out
}
