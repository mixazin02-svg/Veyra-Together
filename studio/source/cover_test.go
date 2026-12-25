// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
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
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if m, err := jpeg.Decode(bytes.NewReader(data)); err != nil || m.Bounds().Dx() != coverW {
		t.Fatal(m, err)
	}
	// the history knows how long the game was
	c.end("owner", 4800, 24)
	wait("the length of the game", func() bool {
		friendFileLock.Lock()
		defer friendFileLock.Unlock()
		h := loadFriends().Friends[0].History
		return len(h) == 1 && h[0].Sec == 4800 && h[0].Ping == 24 && h[0].Role == "owner"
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
	// 17.0 kept four large ones too
	for _, look := range []string{"dark", "light", "calmdark", "calmlight"} {
		os.WriteFile(filepath.Join(dir, "x-1-"+look+".jpg"), []byte("x"), 0600)
	}
	tidyCovers()
	if list, _ := filepath.Glob(filepath.Join(dir, "*.jpg")); len(list) != 1 {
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
	playedWith(key, "guest", since, 3000, 31)
	f := loadFriends().Friends[0]
	if f.Count != 1 || len(f.History) != 1 || f.History[0].Sec != 3000 || f.History[0].Ping != 31 || f.Total != 3000 || f.History[0].Role != "guest" {
		t.Fatalf("%+v", f)
	}
	touchFriend(key, "owner")
	playedWith(key, "owner", time.Now(), 60, 0)
	f = loadFriends().Friends[0]
	if f.Count != 2 || len(f.History) != 2 || f.History[1].Sec != 60 || f.Total != 3060 {
		t.Fatalf("%+v", f)
	}
}

// A list written before 18.0 has no sum: the games it remembers are the start of it.
func TestTogetherBefore18(t *testing.T) {
	x := friendEntry{History: []friendVisit{{Sec: 600}, {}, {Sec: 60}}}
	if together(x) != 660 {
		t.Fatal(together(x))
	}
	x.Total = 7000
	if together(x) != 7000 {
		t.Fatal(together(x))
	}
}

// With no game and no screen that shows the buttons the gamepads rest.
func TestPadPeriod(t *testing.T) {
	now := time.Now()
	old := padSeen.Load()
	defer padSeen.Store(old)
	padSeen.Store(now.Add(-5 * time.Second).UnixMilli())
	if menuLive.Load() || sender.active() {
		t.Skip("another test plays")
	}
	if p := padPeriod(now); p != padRest {
		t.Fatal(p)
	}
	padSeen.Store(now.UnixMilli())
	if p := padPeriod(now); p >= padRest {
		t.Fatal(p)
	}
}
