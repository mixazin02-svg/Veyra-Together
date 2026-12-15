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
