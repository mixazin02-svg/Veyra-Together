// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	enumeratorCLS = guid{0xbcde0395, 0xe52f, 0x467c, [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
	enumeratorIID = guid{0xa95664d2, 0x9614, 0x4f35, [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
	renderIID     = guid{0xf294acfc, 0x3146, 0x4483, [8]byte{0xa7, 0xbf, 0xad, 0xdc, 0xa7, 0xc2, 0x60, 0xe2}}
	coCreate      = syscall.NewLazyDLL("ole32.dll").NewProc("CoCreateInstance")
	coFreeMem     = syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree")
	setMMCSS      = syscall.NewLazyDLL("avrt.dll").NewProc("AvSetMmThreadCharacteristicsW")
	endMMCSS      = syscall.NewLazyDLL("avrt.dll").NewProc("AvRevertMmThreadCharacteristics")
)

var errNoSpeaker = errors.New("нет устройства вывода звука")

func speakerErr(stage string, hr uintptr) error {
	if int32(hr) >= 0 {
		return nil
	}
	if uint32(hr) == 0x80070490 { // no endpoint
		return errNoSpeaker
	}
	return fmt.Errorf("%s: 0x%08X", stage, uint32(hr))
}

// defaultSpeaker opens Windows' current output device and tells its name.
func defaultSpeaker(list *com) (*com, string, error) {
	var dev *com
	if err := speakerErr("устройство", list.call(4, 0, 0, uintptr(unsafe.Pointer(&dev)))); err != nil {
		return nil, "", err
	}
	var id *uint16
	name := ""
	if int32(dev.call(5, uintptr(unsafe.Pointer(&id)))) >= 0 && id != nil {
		var u []uint16
		for p := unsafe.Pointer(id); *(*uint16)(p) != 0 && len(u) < 1024; p = unsafe.Add(p, 2) {
			u = append(u, *(*uint16)(p))
		}
		name = syscall.UTF16ToString(u)
		coFreeMem.Call(uintptr(unsafe.Pointer(id)))
	}
	return dev, name, nil
}

// runSpeaker plays what fill writes (stereo float, 48 kHz) on the default
// output device until ctx ends. It returns when the device goes away or
// Windows' choice of the device changes: the caller opens it again.
var runSpeaker = func(ctx context.Context, opened func(), fill func([]float32)) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInit.Call(0, 0)
	if err := speakerErr("COM", hr); err != nil {
		return err
	}
	defer coEnd.Call()
	var list *com
	hr, _, _ = coCreate.Call(uintptr(unsafe.Pointer(&enumeratorCLS)), 0, 1, uintptr(unsafe.Pointer(&enumeratorIID)), uintptr(unsafe.Pointer(&list)))
	if err := speakerErr("список устройств", hr); err != nil {
		return err
	}
	defer list.call(2)
	dev, name, err := defaultSpeaker(list)
	if err != nil {
		return err
	}
	defer dev.call(2)
	var client *com
	if err := speakerErr("IAudioClient", dev.call(3, uintptr(unsafe.Pointer(&audioIID)), 1, 0, uintptr(unsafe.Pointer(&client)))); err != nil {
		return err
	}
	defer client.call(2)
	// WAVEFORMATEX: 32-bit float, stereo, 48 kHz; Windows converts to the
	// device's own format. Shared mode, 20 ms, event driven.
	format := [9]uint16{3, 2, 48000, 0, 384000 % 65536, 384000 / 65536, 8, 32, 0}
	if err := speakerErr("формат", client.call(3, 0, 0x88040000, 200000, 0, uintptr(unsafe.Pointer(&format)), 0)); err != nil {
		return err
	}
	event, _, _ := createEvent.Call(0, 0, 0, 0)
	if event == 0 {
		return errors.New("событие звука")
	}
	defer syscall.CloseHandle(syscall.Handle(event))
	if err := speakerErr("событие", client.call(13, event)); err != nil {
		return err
	}
	var size uint32
	if err := speakerErr("буфер", client.call(4, uintptr(unsafe.Pointer(&size)))); err != nil {
		return err
	}
	var out *com
	if err := speakerErr("IAudioRenderClient", client.call(14, uintptr(unsafe.Pointer(&renderIID)), uintptr(unsafe.Pointer(&out)))); err != nil {
		return err
	}
	defer out.call(2)
	write := func() error {
		var queued uint32
		if err := speakerErr("очередь", client.call(6, uintptr(unsafe.Pointer(&queued)))); err != nil {
			return err
		}
		n := size - min(queued, size)
		if n == 0 {
			return nil
		}
		var data *float32
		if err := speakerErr("GetBuffer", out.call(3, uintptr(n), uintptr(unsafe.Pointer(&data)))); err != nil {
			return err
		}
		if data == nil {
			return errors.New("GetBuffer")
		}
		fill(unsafe.Slice(data, 2*n))
		return speakerErr("ReleaseBuffer", out.call(4, uintptr(n), 0))
	}
	if setMMCSS.Find() == nil {
		task, _ := syscall.UTF16PtrFromString("Pro Audio")
		var index uint32
		if h, _, _ := setMMCSS.Call(uintptr(unsafe.Pointer(task)), uintptr(unsafe.Pointer(&index))); h != 0 {
			defer endMMCSS.Call(h)
		}
	}
	if err := write(); err != nil {
		return err
	}
	if err := speakerErr("запуск", client.call(10)); err != nil {
		return err
	}
	defer client.call(11)
	opened()
	look := time.Now()
	for ctx.Err() == nil {
		if r, _, _ := waitObject.Call(event, 200); r != 0 && r != 258 {
			return errors.New("ожидание звука")
		}
		if err := write(); err != nil {
			return err
		}
		if time.Since(look) > time.Second {
			look = time.Now()
			d, now, err := defaultSpeaker(list)
			if err != nil {
				return err
			}
			d.call(2)
			if now != name {
				return errors.New("Windows выбрала другое устройство")
			}
		}
	}
	return ctx.Err()
}
