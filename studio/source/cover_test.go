// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testFrame(f func(x, y int) color.RGBA) *image.RGBA {
	p := image.NewRGBA(image.Rect(0, 0, 480, 270))
	for y := 0; y < 270; y++ {
		for x := 0; x < 480; x++ {
			p.SetRGBA(x, y, f(x, y))
		}
	}
	return p
}

func plain(c color.RGBA) *image.RGBA { return testFrame(func(int, int) color.RGBA { return c }) }

func noisy() *image.RGBA {
	return testFrame(func(x, y int) color.RGBA {
		v := uint8((x*7919 ^ y*104729) >> 3)
		return color.RGBA{v, v * 3, 255 - v, 255}
	})
}

// contrast is the WCAG ratio of a grey word (0-255) over the lightest or the
// darkest ground around a place of the picture.
func contrast(p image.Image, word float64, at image.Rectangle) float64 {
	worst := 99.0
	w := linear[int(word)]
	for y := at.Min.Y; y < at.Max.Y; y += 3 {
		for x := at.Min.X; x < at.Max.X; x += 3 {
			var g float64 // a letter is wider than a pixel of the picture
			for dy := 0; dy < 3; dy++ {
				for dx := 0; dx < 3; dx++ {
					r, gg, b, _ := p.At(x+dx, y+dy).RGBA()
					g += (0.2126*linear[r>>8] + 0.7152*linear[gg>>8] + 0.0722*linear[b>>8]) / 9
				}
			}
			worst = min(worst, (max(w, g)+0.05)/(min(w, g)+0.05))
		}
	}
	return worst
}

// The words on the picture stay readable whatever the game looked like.
func TestCoverWordsAreReadable(t *testing.T) {
	frames := map[string]*image.RGBA{
		"white": plain(color.RGBA{255, 255, 255, 255}), "black": plain(color.RGBA{0, 0, 0, 255}),
		"red": plain(color.RGBA{255, 20, 10, 255}), "blue": plain(color.RGBA{10, 20, 255, 255}),
		"yellow": plain(color.RGBA{255, 240, 0, 255}), "noise": noisy(),
	}
	// where the words of the home page are, in parts of the window
	zones := map[string][4]float64{
		"menu": {0.02, 0.02, 0.45, 0.11}, "name": {0.60, 0.03, 0.98, 0.09}, "title": {0.04, 0.25, 0.42, 0.60},
		"friends": {0.04, 0.86, 0.75, 0.99}, "ready": {0.75, 0.88, 0.98, 0.99},
	}
	for name, f := range frames {
		for _, look := range coverLooks[:4] {
			p := lookOf(f, look)
			b := p.Bounds()
			strong, soft := 255.0, 196.0 // ink and sub of the dark theme (Shell.qml)
			if strings.HasSuffix(look, "light") {
				strong, soft = 18, 70
			}
			for zone, z := range zones {
				r := image.Rect(int(z[0]*float64(b.Dx())), int(z[1]*float64(b.Dy())), int(z[2]*float64(b.Dx())), int(z[3]*float64(b.Dy())))
				if c := contrast(p, strong, r); c < 7 {
					t.Errorf("%s, %s, %s: the ink has %.1f", name, look, zone, c)
				}
				if c := contrast(p, soft, r); c < 4.5 && zone != "name" {
					t.Errorf("%s, %s, %s: the small print has %.1f", name, look, zone, c)
				}
			}
		}
	}
	// the other side of the picture is still a picture
	open := image.Rect(400, 100, 470, 140)
	if c := contrast(lookOf(plain(color.RGBA{200, 200, 200, 255}), "dark"), 0, open); c < 7 {
		t.Fatalf("the picture itself went dark: %.1f", c)
	}
}

func TestFrameWorth(t *testing.T) {
	scene := testFrame(func(x, y int) color.RGBA {
		s := math.Sin(float64(x)/9) * math.Cos(float64(y)/7) * 60
		return color.RGBA{uint8(110 + s), uint8(90 + s/2), uint8(70 + y/3), 255}
	})
	good := frameWorth(scene)
	if good <= 0 {
		t.Fatal("a picture is worth nothing")
	}
	for name, p := range map[string]*image.RGBA{
		"black": plain(color.RGBA{2, 2, 2, 255}), "white": plain(color.RGBA{250, 250, 250, 255}), "blue": plain(color.RGBA{20, 60, 160, 255}),
		"a loading screen": testFrame(func(x, y int) color.RGBA {
			if y > 240 && x > 400 {
				return color.RGBA{uint8(x), uint8(x * y), 255, 255}
			}
			return color.RGBA{0, 0, 0, 255}
		}),
	} {
		if w := frameWorth(p); w != 0 {
			t.Errorf("%s: %.2f", name, w)
		}
	}
	dark := testFrame(func(x, y int) color.RGBA {
		c := scene.RGBAAt(x, y)
		return color.RGBA{c.R / 5, c.G / 5, c.B / 5, 255}
	})
	if w := frameWorth(dark); w >= good {
		t.Errorf("the dark one is worth more: %.2f and %.2f", w, good)
	}
}

func TestKeyframe(t *testing.T) {
	aud := []byte{0, 0, 0, 1, 9, 0x10}
	for _, x := range []struct {
		codec string
		data  []byte
		want  bool
	}{
		{codecH264, append(aud, 0, 0, 0, 1, 0x67, 1, 2, 0, 0, 0, 1, 0x68, 1, 0, 0, 1, 0x65, 9, 9), true},
		{codecH264, append(aud, 0, 0, 0, 1, 0x41, 9, 9, 9), false},
		{codecH264, nil, false},
		{codecHEVC, []byte{0, 0, 0, 1, 0x40, 1, 7, 0, 0, 0, 1, 0x26, 1, 9, 9}, true},
		{codecHEVC, []byte{0, 0, 0, 1, 0x02, 1, 9, 9}, false},
		{codecAV1, []byte{0x12, 0, 0x0a, 2, 1, 1, 0x32, 1, 1}, true},
		{codecAV1, []byte{0x12, 0, 0x32, 1, 1}, false},
		{codecAV1, []byte{0x12, 0xff, 0xff}, false},
	} {
		if keyframe(x.codec, x.data) != x.want {
			t.Errorf("%s % x: not %v", x.codec, x.data, x.want)
		}
	}
}

// A keyframe of every codec becomes a picture and lands with the friend.
func TestCoverOfAGame(t *testing.T) {
	home := t.TempDir()
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("XDG_CACHE_HOME", home)
	key := strings.Repeat("ab", 32)
	if err := addFriend(key, "Петя"); err != nil {
		t.Fatal(err)
	}
	id := friendIDOf(key)
	if id == "" || friendIDOf("") != "" || friendIDOf(strings.Repeat("cd", 32)) != "" {
		t.Fatal("friendIDOf")
	}
	tool := soundTestTool("ffmpeg")
	encode := func(kind string, args ...string) []byte {
		args = append([]string{"-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=size=1280x720:rate=1", "-frames:v", "1"}, args...)
		out, err := exec.Command(tool, append(args, "-f", kind, "pipe:1")...).Output()
		if err != nil {
			return nil // this ffmpeg has no such encoder
		}
		return out
	}
	h264 := encode("h264", "-c:v", "libx264", "-pix_fmt", "yuv420p")
	if h264 == nil {
		h264 = encode("h264", "-c:v", "h264_mf", "-pix_fmt", "nv12")
	}
	if h264 == nil {
		t.Skip("no encoder here")
	}
	old := coverTool
	defer func() { coverTool = old }()
	coverTool = testCoverTool(tool)
	for codec, au := range map[string][]byte{codecH264: h264, codecHEVC: encode("hevc", "-c:v", "libx265", "-pix_fmt", "yuv420p"), codecAV1: encode("obu", "-c:v", "libsvtav1", "-pix_fmt", "yuv420p")} {
		if au == nil {
			t.Log("no encoder:", codec)
			continue
		}
		if !keyframe(codec, au) {
			t.Errorf("%s: not a keyframe", codec)
		}
		p, err := decodeFrame(codec, au)
		if err != nil {
			t.Errorf("%s: %v", codec, err)
		} else if frameWorth(p) == 0 {
			t.Errorf("%s: an empty picture", codec)
		}
	}
	if _, err := decodeFrame(codecH264, []byte{0, 0, 0, 1, 0x65, 1, 2, 3}); err == nil {
		t.Error("a broken frame gave a picture")
	}

	var c coverTaker
	c.offer(codecH264, h264)
	if c.busy || c.runs != 0 {
		t.Fatal("a frame was taken without a game")
	}
	c.begin(key)
	c.offer(codecH264, h264)
	if c.runs != 0 {
		t.Fatal("a frame was taken at once")
	}
	c.next.Store(1)
	c.offer(codecH264, h264)
	wait := func(what string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(20 * time.Second); !ok(); time.Sleep(20 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatal(what)
			}
		}
	}
	wait("no frame of the game", func() bool { return coverList()[id] != "" })
	at, err := url.Parse(coverList()[id])
	if err != nil || at.Scheme != "file" {
		t.Fatal(coverList(), err)
	}
	path := at.Path
	if len(path) > 2 && path[2] == ':' {
		path = path[1:]
	}
	for _, look := range coverLooks {
		data, err := os.ReadFile(path + "-" + look + ".jpg")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = jpeg.Decode(bytes.NewReader(data)); err != nil {
			t.Fatal(look, err)
		}
	}
	// the history knows how long the game was
	c.end("owner", 4800)
	wait("the length of the game", func() bool {
		friendFileLock.Lock()
		defer friendFileLock.Unlock()
		h := loadFriends().Friends[0].History
		return len(h) == 1 && h[0].Sec == 4800 && h[0].Role == "owner"
	})
	if c.next.Load() != 0 || c.key != "" {
		t.Fatal("the game is not over")
	}
	// off: nothing is taken, and the kept ones are gone
	if string(viewFrames("")) != `{"on":true}` || string(viewFrames("off")) != `{"on":false}` || len(coverList()) != 0 {
		t.Fatal("frames off")
	}
	c.begin(key)
	if c.next.Load() != 0 {
		t.Fatal("taken although it is off")
	}
	viewFrames("on")
	// a removed friend takes the frame along
	saveCover(key, plain(color.RGBA{90, 80, 70, 255}))
	saveCover(key, plain(color.RGBA{90, 80, 70, 255}))
	dir, _ := coverDir()
	if list, _ := filepath.Glob(filepath.Join(dir, "*.jpg")); len(list) != len(coverLooks) {
		t.Fatal("old frames stay:", list)
	}
	dropCover(id)
	if list, _ := filepath.Glob(filepath.Join(dir, "*")); len(list) != 0 {
		t.Fatal(list)
	}
}

// Two who made friends during a game: it is their first one.
func TestPlayedWith(t *testing.T) {
	home := t.TempDir()
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("XDG_CACHE_HOME", home)
	key := strings.Repeat("12", 32)
	addFriend(key, "Лена")
	since := time.Now().Add(-time.Hour)
	playedWith(key, "guest", since, 3000)
	f := loadFriends().Friends[0]
	if f.Count != 1 || len(f.History) != 1 || f.History[0].Sec != 3000 || f.History[0].Role != "guest" {
		t.Fatalf("%+v", f)
	}
	touchFriend(key, "owner")
	playedWith(key, "owner", time.Now(), 60)
	f = loadFriends().Friends[0]
	if f.Count != 2 || len(f.History) != 2 || f.History[1].Sec != 60 {
		t.Fatalf("%+v", f)
	}
}

func BenchmarkCoverLooks(b *testing.B) {
	src := grow(noisy(), coverW, coverH)
	for i := 0; i < b.N; i++ {
		for _, look := range coverLooks {
			lookOf(src, look)
		}
	}
}

// TestBakeScenes makes the drawn pictures of the package from big PNG files:
// VT_SCENES="from to" go test -run TestBakeScenes . (studio/tools/scenes)
func TestBakeScenes(t *testing.T) {
	dirs := strings.Fields(os.Getenv("VT_SCENES"))
	if len(dirs) != 2 {
		t.Skip("VT_SCENES is not set")
	}
	list, _ := filepath.Glob(filepath.Join(dirs[0], "*.png"))
	for _, f := range list {
		r, err := os.Open(f)
		if err != nil {
			t.Fatal(err)
		}
		m, _, err := image.Decode(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		p := image.NewRGBA(m.Bounds())
		for y := 0; y < p.Rect.Dy(); y++ {
			for x := 0; x < p.Rect.Dx(); x++ {
				p.Set(x, y, m.At(x, y))
			}
		}
		if err := writeLooks(dirs[1], strings.TrimSuffix(filepath.Base(f), ".png"), p); err != nil {
			t.Fatal(err)
		}
	}
}
