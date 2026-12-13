package main

import "net/http"

func videoWindows(w http.ResponseWriter)                   { w.Write([]byte("[]")) }
func previewNative(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }
func (b *bridge) nativeSocket(w http.ResponseWriter, r *http.Request, origin, key string) {
	http.NotFound(w, r)
}
