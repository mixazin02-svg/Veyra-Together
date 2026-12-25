// SPDX-License-Identifier: GPL-3.0-only
package main

// 17.0: the pictures of the «Консоль» look. A friend is shown by a frame of the
// last game with them, over the whole window. The frame is taken from the video
// that is being sent or received anyway: a keyframe now and then, decoded once
// by the packed ffmpeg.exe. It stays on this PC, beside the friends list, and
// goes away with the friend or with the setting.
//
// The words lie on the picture, so the picture is prepared for them here: one
// for the dark theme and one for the light, darkened (washed) where the words
// are, whatever the game looked like; a calm one for the pages with settings;
// and a small one for the friend's tile. Prepared once, the window only has to
// put it on the screen: no translucent layers to paint again and again.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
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

const (
	coverW, coverH = 1920, 1080
	tileW, tileH   = 480, 270
)

// The looks of one frame: the names of the files on disk.
var coverLooks = []string{"dark", "light", "calmdark", "calmlight", "tile"}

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
	coverFirst = 75 * time.Second // the menus and the loading are over by then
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
// remembers it («Вчера играли 1 ч 20 мин»).
func (c *coverTaker) end(role string, seconds int) {
	c.mu.Lock()
	key, since := c.key, c.since
	c.next.Store(0)
	c.key, c.pic = "", nil
	c.mu.Unlock()
	if key != "" && seconds > 0 {
		go playedWith(key, role, since, seconds)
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
		"-vf", "scale="+size+":force_original_aspect_ratio=increase:in_color_matrix=bt709:in_range=tv:flags=bicubic,crop="+size+",format=rgba", "-f", "rawvideo", "pipe:1")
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
			for y := b.Min.Y + cy*b.Dy()/cells; y < b.Min.Y+(cy+1)*b.Dy()/cells; y += 6 {
				for x := b.Min.X + cx*b.Dx()/cells; x < b.Min.X+(cx+1)*b.Dx()/cells; x += 6 {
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

// ---- preparing it ------------------------------------------------------------

var linear [256]float64 // sRGB to light

func init() {
	for i := range linear {
		if v := float64(i) / 255; v <= 0.04045 {
			linear[i] = v / 12.92
		} else {
			linear[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
}

func ease(from, to, x float64) float64 {
	t := min(1, max(0, (x-from)/(to-from)))
	return t * t * (3 - 2*t)
}

// wordsAt is how much of the ground the words need at a place of the window, 0
// to 1: all of it on the left, along the bottom and under the menu on top.
func wordsAt(x, y float64, day bool) float64 {
	left := 1 - ease(0.38, 0.78, x)
	if day {
		left = 1 - ease(0.28, 0.96, x) // white fog shows its edge sooner than a shadow
	}
	bottom := ease(0.50, 0.86, y)
	top := 1 - ease(0.08, 0.27, y)
	return 1 - (1-left)*(1-bottom)*(1-0.95*top)
}

var (
	nightBase = [3]float64{9, 11, 23}
	dayBase   = [3]float64{245, 245, 247}
)

// lookOf prepares one look of a frame. The light behind the words is capped
// (dark) or lifted (light), so they read the same over snow and over a cave.
func lookOf(src *image.RGBA, look string) *image.RGBA {
	if look == "tile" {
		return shrink(src, tileW, tileH)
	}
	day, calm := strings.HasSuffix(look, "light"), strings.HasPrefix(look, "calm")
	if calm {
		// a blur of the whole picture: a colour to sit in, nothing to look at
		src = grow(soften(shrink(src, 48, 27), 5), coverW, coverH)
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	base := nightBase
	if day {
		base = dayBase
	}
	// a light window over a dark game: open the shadows first
	open := [256]float64{}
	lift := 1.0
	if day {
		if m := meanLight(src); m < 0.40 {
			lift = max(0.42, math.Log(0.40)/math.Log(max(0.02, m)))
		}
	}
	for i := range open {
		open[i] = 255 * math.Pow(float64(i)/255, lift)
	}
	seed := uint32(1)
	const steps = 128 // the ground changes slowly: every column of 15 pixels is enough
	need := make([]float64, steps+1)
	for y := 0; y < h; y++ {
		if !calm {
			for i := range need {
				need[i] = wordsAt(float64(i)/steps, float64(y)/float64(h), day)
			}
		}
		for x := 0; x < w; x++ {
			at := y*src.Stride + x*4
			c := [3]float64{open[src.Pix[at]], open[src.Pix[at+1]], open[src.Pix[at+2]]}
			k := 1.0
			if !calm {
				f := float64(x) / float64(w) * steps
				i := int(f)
				k = need[i] + (need[i+1]-need[i])*(f-float64(i))
			}
			var mix float64
			switch {
			case calm && day:
				mix = 0.60
			case calm:
				mix = 0.70
			case day:
				mix = 0.14 + 0.76*k
			default:
				mix = 0.04 + 0.68*k
			}
			for j := range c {
				c[j] += (base[j] - c[j]) * mix
			}
			if calm && day {
				// so pale that only a stronger colour stays a colour
				m := (c[0] + c[1] + c[2]) / 3
				for j := range c {
					c[j] = min(255, max(0, m+(c[j]-m)*1.5))
				}
			}
			lum := 0.2126*linear[int(c[0])] + 0.7152*linear[int(c[1])] + 0.0722*linear[int(c[2])]
			if day {
				// dark words: at least this much light under them, and no edge
				// where the lift begins
				least := 0.68 * math.Pow(k, 2.4)
				if calm {
					least = 0.88
				}
				if lum < least*1.6 && lum < 0.93 {
					to := min(0.93, math.Pow(math.Pow(lum, 5)+math.Pow(least, 5), 0.2))
					from := math.Pow(lum, 1/2.2)
					t := (math.Pow(to, 1/2.2) - from) / (0.96 - from)
					for j := range c {
						c[j] += (base[j] - c[j]) * min(1, max(0, t))
					}
				}
			} else {
				most := 1 - 0.962*k
				if calm {
					most = 0.045
				}
				if knee := most * (0.95 - 0.35*k); lum > knee { // where there are no words a sun stays a sun
					// softly: a bright sky keeps its shape
					to := knee + (most-knee)*(1-math.Exp(-(lum-knee)/(most-knee)))
					s := math.Pow(to/lum, 1/2.2)
					for j := range c {
						c[j] *= s
					}
				}
			}
			// a grain of one step: no bands in the slow gradients
			seed = seed*1664525 + 1013904223
			g := float64(seed>>24)/255 - 0.5
			to := y*out.Stride + x*4
			for j := range c {
				out.Pix[to+j] = uint8(min(255, max(0, c[j]+0.5+g)))
			}
			out.Pix[to+3] = 255
		}
	}
	return out
}

// meanLight is how bright a picture looks, 0 to 1.
func meanLight(p *image.RGBA) float64 {
	var sum, n float64
	for i := 0; i+3 < len(p.Pix); i += 4 * 37 {
		sum += 0.2126*float64(p.Pix[i]) + 0.7152*float64(p.Pix[i+1]) + 0.0722*float64(p.Pix[i+2])
		n++
	}
	return sum / max(1, n) / 255
}

// shrink averages: every pixel of the source counts.
func shrink(src *image.RGBA, w, h int) *image.RGBA {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0, y1 := y*sh/h, max(y*sh/h+1, (y+1)*sh/h)
		for x := 0; x < w; x++ {
			x0, x1 := x*sw/w, max(x*sw/w+1, (x+1)*sw/w)
			var r, g, b, n int
			for v := y0; v < y1; v++ {
				at := v*src.Stride + x0*4
				for u := x0; u < x1; u++ {
					r, g, b, n = r+int(src.Pix[at]), g+int(src.Pix[at+1]), b+int(src.Pix[at+2]), n+1
					at += 4
				}
			}
			out.SetRGBA(x, y, color.RGBA{uint8(r / n), uint8(g / n), uint8(b / n), 255})
		}
	}
	return out
}

// soften blurs a small picture.
func soften(p *image.RGBA, times int) *image.RGBA {
	w, h := p.Rect.Dx(), p.Rect.Dy()
	for ; times > 0; times-- {
		q := image.NewRGBA(p.Rect)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				var r, g, b int
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						c := p.RGBAAt(min(w-1, max(0, x+dx)), min(h-1, max(0, y+dy)))
						r, g, b = r+int(c.R), g+int(c.G), b+int(c.B)
					}
				}
				q.SetRGBA(x, y, color.RGBA{uint8(r / 9), uint8(g / 9), uint8(b / 9), 255})
			}
		}
		p = q
	}
	return p
}

// grow spreads a small picture smoothly over a large one.
func grow(src *image.RGBA, w, h int) *image.RGBA {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	at := func(x, y int) color.RGBA { return src.RGBAAt(min(sw-1, max(0, x)), min(sh-1, max(0, y))) }
	for y := 0; y < h; y++ {
		fy := (float64(y)+0.5)*float64(sh)/float64(h) - 0.5
		y0 := int(math.Floor(fy))
		ty := ease(0, 1, fy-float64(y0))
		for x := 0; x < w; x++ {
			fx := (float64(x)+0.5)*float64(sw)/float64(w) - 0.5
			x0 := int(math.Floor(fx))
			tx := ease(0, 1, fx-float64(x0))
			a, b, c, d := at(x0, y0), at(x0+1, y0), at(x0, y0+1), at(x0+1, y0+1)
			mix := func(a, b, c, d uint8) uint8 {
				up, down := float64(a)+(float64(b)-float64(a))*tx, float64(c)+(float64(d)-float64(c))*tx
				return uint8(up + (down-up)*ty + 0.5)
			}
			out.SetRGBA(x, y, color.RGBA{mix(a.R, b.R, c.R, d.R), mix(a.G, b.G, c.G, d.G), mix(a.B, b.B, c.B, d.B), 255})
		}
	}
	return out
}

// ---- keeping it ----------------------------------------------------------------

func coverDir() (string, error) {
	dir, err := togetherDir()
	return filepath.Join(dir, "frames"), err
}

var coverLock sync.Mutex

// saveCover prepares the frame and keeps it for the friend of this key; without
// one (played by a code, not friends yet) nothing is written.
func saveCover(key string, pic *image.RGBA) {
	id := friendIDOf(key)
	dir, err := coverDir()
	if id == "" || err != nil {
		return
	}
	stamp := id + "-" + strconv.FormatInt(time.Now().Unix(), 36)
	coverLock.Lock()
	defer coverLock.Unlock()
	if err = writeLooks(dir, stamp, pic); err != nil {
		logEvent("cover: %v", err)
		dropFiles(dir, stamp+"-", "")
		return
	}
	dropFiles(dir, id+"-", stamp+"-")
}

// writeLooks writes all the looks of a frame as <name>-<look>.jpg.
func writeLooks(dir, name string, pic *image.RGBA) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	for _, look := range coverLooks {
		var out bytes.Buffer
		if err := jpeg.Encode(&out, lookOf(pic, look), &jpeg.Options{Quality: 88}); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name+"-"+look+".jpg"), out.Bytes(), 0600); err != nil {
			return err
		}
	}
	return nil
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

// coverList finds the frames of the friends: id to the start of the address,
// the screens add "-dark.jpg" and so on. The tile is written last, so a friend
// is listed only when the whole set is there.
func coverList() map[string]string {
	out := map[string]string{}
	dir, err := coverDir()
	if err != nil {
		return out
	}
	list, _ := os.ReadDir(dir) // by name: the newest of a friend comes last
	for _, f := range list {
		name, ok := strings.CutSuffix(f.Name(), "-tile.jpg")
		id, _, two := strings.Cut(name, "-")
		if !ok || !two {
			continue
		}
		path := filepath.ToSlash(filepath.Join(dir, name))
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
