// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 13.3: a refused POST whose body comes a moment after its headers still gets
// its 403; one in fifteen lost it to a connection reset.
func TestRefuseAnswers(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(refuse))
	defer s.Close()
	for i := range 200 {
		c, err := net.Dial("tcp", s.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprint(c, "POST /x HTTP/1.1\r\nHost: a\r\nConnection: close\r\nContent-Length: 2\r\n\r\n")
		time.Sleep(time.Duration(i%4) * 300 * time.Microsecond)
		c.Write([]byte("{}"))
		time.Sleep(time.Millisecond)
		b, err := io.ReadAll(c)
		c.Close()
		if err != nil || !strings.HasPrefix(string(b), "HTTP/1.1 403") {
			t.Fatalf("request %d: %q %v", i, b, err)
		}
	}
}
