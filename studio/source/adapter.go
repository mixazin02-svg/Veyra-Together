package main

import (
	_ "embed"
	"strings"
	"sync/atomic"
)

//go:embed player.js
var adapter string
var playerFailed atomic.Bool

func playerCode(port, key string) string {
	return strings.NewReplacer("__VEYRA_PORT__", port, "__VEYRA_SECRET__", key).Replace(adapter)
}
