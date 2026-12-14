package main

import (
	"fmt"
	"os"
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
