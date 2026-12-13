package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNative6Eco(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("LOCALAPPDATA", temp)
	t.Setenv("XDG_CACHE_HOME", temp)
	for _, cmd := range []string{"on", "on", "", "off", "off", "invalid"} {
		w := httptest.NewRecorder()
		xboxEco(w, httptest.NewRequest("POST", "/xbox-eco", strings.NewReader(cmd)))
		if cmd == "invalid" {
			if w.Code != 400 {
				t.Fatal(w.Code)
			}
			continue
		}
		if w.Code != 200 || ecoEnabled() != (cmd != "off") {
			t.Fatal(cmd, w.Code, w.Body.String())
		}
	}
	if strings.Count(adapter, "e.videoBitrate&&h.setVideoBitrate(e.videoBitrate)") != 1 {
		t.Fatal("Xbox SDK changed")
	}
}
