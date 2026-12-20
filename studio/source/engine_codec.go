// SPDX-License-Identifier: GPL-3.0-only

package main

import "errors"

var errEngineHEVC = errors.New("движок Veyra до 11.9.1 кодирует только H.264")
var errEngineAV1 = errors.New("движок Veyra до 13.0 не кодирует AV1")

// engineCodec is the codec number Together writes at offset 96 of the engine
// stream, from the engine's codec bits at offset 100 (bit 0 H.264, bit 1
// H.265, 13.0: bit 2 AV1). An engine before 11.9.1 leaves the bits at 0 and
// encodes H.264 only.
func engineCodec(bits uint32, codec string) (uint32, error) {
	switch codec {
	case codecHEVC:
		if bits&2 == 0 {
			return 0, errEngineHEVC
		}
		return 1, nil
	case codecAV1:
		if bits&4 == 0 {
			return 0, errEngineAV1
		}
		return 2, nil
	}
	return 0, nil
}
