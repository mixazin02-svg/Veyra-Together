// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"
	"testing"
)

func TestEngineCodec(t *testing.T) {
	for _, c := range []struct {
		bits  uint32
		codec string
		want  uint32
		err   error
	}{
		{0, codecH264, 0, nil},
		{0, codecHEVC, 0, errEngineHEVC},
		{0, codecAV1, 0, errEngineAV1},
		{3, codecHEVC, 1, nil},
		{3, codecAV1, 0, errEngineAV1}, // an 11.9.1 engine
		{7, codecAV1, 2, nil},
		{7, codecH264, 0, nil},
	} {
		got, err := engineCodec(c.bits, c.codec)
		if got != c.want || !errors.Is(err, c.err) {
			t.Errorf("engineCodec(%d, %s) = %d, %v; want %d, %v", c.bits, c.codec, got, err, c.want, c.err)
		}
	}
}
