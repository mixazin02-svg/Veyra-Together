// Windows 11 x64. WASAPI process loopback, including the target's children.
// No endpoint loopback or microphone fallback. See Microsoft's ApplicationLoopback sample.
package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	kernel       = syscall.NewLazyDLL("kernel32.dll")
	imageName    = kernel.NewProc("QueryFullProcessImageNameW")
	processTimes = kernel.NewProc("GetProcessTimes")
	waitObject   = kernel.NewProc("WaitForSingleObject")
	createEvent  = kernel.NewProc("CreateEventW")
	visible      = user.NewProc("IsWindowVisible")
	windowTitle  = user.NewProc("GetWindowTextW")
	enumWindows  = user.NewProc("EnumWindows")
	ole          = syscall.NewLazyDLL("ole32.dll")
	coInit       = ole.NewProc("CoInitializeEx")
	coEnd        = ole.NewProc("CoUninitialize")
	activate     = syscall.NewLazyDLL("mmdevapi.dll").NewProc("ActivateAudioInterfaceAsync")
)

type appQuery struct{ apps map[uint32]soundApp }

func processID(handle syscall.Handle, id uint32) string {
	var times [4]uint64
	ok, _, _ := processTimes.Call(uintptr(handle), uintptr(unsafe.Pointer(&times[0])), uintptr(unsafe.Pointer(&times[1])), uintptr(unsafe.Pointer(&times[2])), uintptr(unsafe.Pointer(&times[3])))
	if ok == 0 {
		return ""
	}
	return fmt.Sprintf("%d-%x", id, times[0])
}

var enumApp = syscall.NewCallback(func(hwnd uintptr, q *appQuery) uintptr {
	if ok, _, _ := visible.Call(hwnd); ok == 0 {
		return 1
	}
	var id uint32
	pidFor.Call(hwnd, uintptr(unsafe.Pointer(&id)))
	if id == 0 || q.apps[id].ID != "" {
		return 1
	}
	var title [384]uint16
	if n, _, _ := windowTitle.Call(hwnd, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title))); n == 0 {
		return 1
	}
	h, err := syscall.OpenProcess(0x1000, false, id)
	if err != nil {
		return 1
	}
	defer syscall.CloseHandle(h)
	key := processID(h, id)
	if key == "" {
		return 1
	}
	var name [1024]uint16
	size := uint32(len(name))
	if ok, _, _ := imageName.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&size))); ok == 0 {
		return 1
	}
	app := filepath.Base(syscall.UTF16ToString(name[:]))
	q.apps[id] = soundApp{key, fmt.Sprintf("%s · %d · %s", app, id, syscall.UTF16ToString(title[:]))}
	return 1
})

func listApps() ([]soundApp, error) {
	if activate.Find() != nil {
		return nil, errors.New("Нужна Windows 11 с поддержкой звука приложения.")
	}
	q := &appQuery{map[uint32]soundApp{}}
	enumWindows.Call(enumApp, uintptr(unsafe.Pointer(q)))
	out := make([]soundApp, 0, len(q.apps))
	for _, a := range q.apps {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i].Name), strings.ToLower(out[j].Name)
		if strings.HasPrefix(a, "veyra.exe") != strings.HasPrefix(b, "veyra.exe") {
			return strings.HasPrefix(a, "veyra.exe")
		}
		return a < b
	})
	return out, nil
}

type guid syscall.GUID

var (
	audioIID    = guid{0x1cb9ad4c, 0xdbfa, 0x4c32, [8]byte{0xb1, 0x78, 0xc2, 0xf5, 0x68, 0xa7, 3, 0xb2}}
	captureIID  = guid{0xc8adbd64, 0xe71e, 0x48a0, [8]byte{0xa4, 0xde, 0x18, 0x5c, 0x39, 0x5c, 0xd3, 0x17}}
	completeIID = guid{0x41d949ab, 0x9862, 0x444a, [8]byte{0x80, 0xf6, 0xc2, 0x61, 0x33, 0x4d, 0xa5, 0xeb}}
	unknownIID  = guid{Data4: [8]byte{192, 0, 0, 0, 0, 0, 0, 70}}
	agileIID    = guid{0x94ea2b94, 0xe9cc, 0x49e0, [8]byte{0xc0, 0xff, 0xee, 0x64, 0xca, 0x8f, 0x5b, 0x90}}
)

type com struct{ vt *[16]uintptr }

//go:uintptrescapes
func (o *com) call(slot int, args ...uintptr) uintptr {
	hr, _, _ := syscall.SyscallN(o.vt[slot], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return uintptr(uint32(hr))
}
func status(stage string, hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("Звук приложения · %s (0x%08X). Проверь Windows 11 и выбранное приложение.", stage, uint32(hr))
	}
	return nil
}

// The completion handler is agile. Keep it alive while Windows retains a reference.
type completion struct {
	vt   *[4]uintptr
	refs atomic.Int32
	done chan struct{}
}

var retained sync.Map

func addRef(c *completion) uintptr { return uintptr(c.refs.Add(1)) }
func release(c *completion) uintptr {
	n := c.refs.Add(-1)
	if n == 0 {
		retained.Delete(c)
	}
	return uintptr(n)
}
func query(c *completion, i *guid, out **completion) uintptr {
	*out = nil
	if *i != completeIID && *i != unknownIID && *i != agileIID {
		return 0x80004002
	}
	*out = c
	addRef(c)
	return 0
}
func completed(c *completion, op *com) uintptr { close(c.done); return 0 }

var completeTable = [4]uintptr{syscall.NewCallback(query), syscall.NewCallback(addRef), syscall.NewCallback(release), syscall.NewCallback(completed)}

func openAudio(id uint32, done <-chan struct{}) (*com, error) {
	if activate.Find() != nil {
		return nil, errors.New("Нет поддержки захвата звука приложения.")
	}
	c := &completion{vt: &completeTable, done: make(chan struct{})}
	addRef(c)
	retained.Store(c, true)
	defer release(c)
	// PROPVARIANT (VT_BLOB) wrapping AUDIOCLIENT_ACTIVATION_PARAMS.
	params := [3]uint32{1, id, 0}
	variant := struct {
		tag    uint64
		length uint32
		pad    uint32
		data   *[3]uint32
	}{65, 12, 0, &params}
	device, _ := syscall.UTF16PtrFromString("VAD\\Process_Loopback")
	var op *com
	hr, _, _ := activate.Call(uintptr(unsafe.Pointer(device)), uintptr(unsafe.Pointer(&audioIID)), uintptr(unsafe.Pointer(&variant)), uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(&op)))
	if err := status("подключение", hr); err != nil {
		return nil, err
	}
	defer op.call(2)
	select {
	case <-done:
		return nil, errors.New("Захват отменён.")
	case <-c.done:
	}
	runtime.KeepAlive(variant)
	var result uint32
	var obj *com
	if err := status("активация", op.call(3, uintptr(unsafe.Pointer(&result)), uintptr(unsafe.Pointer(&obj)))); err != nil {
		return nil, err
	}
	if err := status("доступ", uintptr(result)); err != nil {
		return nil, err
	}
	if obj == nil {
		return nil, errors.New("Аудиоклиент не найден.")
	}
	defer obj.call(2)
	var client *com
	err := status("IAudioClient", obj.call(0, uintptr(unsafe.Pointer(&audioIID)), uintptr(unsafe.Pointer(&client))))
	return client, err
}
func captureApp(token string, done <-chan struct{}, emit func([]byte) error) error {
	var id uint32
	gone := errors.New("Приложение закрыто или изменилось. Обнови список и выбери его снова.")
	if _, e := fmt.Sscanf(token, "%d-", &id); e != nil || id == 0 {
		return gone
	}
	h, e := syscall.OpenProcess(0x101000, false, id)
	if e != nil {
		return gone
	}
	defer syscall.CloseHandle(h)
	if processID(h, id) != token {
		return gone
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInit.Call(0, 0)
	if e := status("COM", hr); e != nil {
		return e
	}
	defer coEnd.Call()
	client, e := openAudio(id, done)
	if e != nil {
		return e
	}
	defer client.call(2)
	// PCM, 48 kHz stereo. Shared, loopback, event callback, automatic conversion.
	fmtPCM := [9]uint16{1, 2, 48000, 0, 192000 % 65536, 192000 / 65536, 4, 16, 0}
	if e := status("формат PCM", client.call(3, 0, 0x80060000, 200000, 0, uintptr(unsafe.Pointer(&fmtPCM)), 0)); e != nil {
		return e
	}
	event, _, _ := createEvent.Call(0, 0, 0, 0)
	if event == 0 {
		return errors.New("Не удалось создать событие WASAPI.")
	}
	defer syscall.CloseHandle(syscall.Handle(event))
	if e := status("событие", client.call(13, event)); e != nil {
		return e
	}
	var reader *com
	if e := status("IAudioCaptureClient", client.call(14, uintptr(unsafe.Pointer(&captureIID)), uintptr(unsafe.Pointer(&reader)))); e != nil {
		return e
	}
	defer reader.call(2)
	if e := status("запуск", client.call(10)); e != nil {
		return e
	}
	defer client.call(11)
	if e := emit(nil); e != nil {
		return e
	}
	for {
		select {
		case <-done:
			return nil
		default:
		}
		if s, _, _ := waitObject.Call(uintptr(h), 0); s != 258 {
			return gone
		}
		ready, _, _ := waitObject.Call(event, 100)
		if ready == 258 {
			continue
		}
		if ready != 0 {
			return errors.New("Ошибка потока звука.")
		}
		for {
			var n, flags uint32
			var data *byte
			hr := reader.call(3, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&flags)), 0, 0)
			if e := status("чтение", hr); e != nil {
				return e
			}
			if hr == 0x08890001 || n == 0 {
				break
			}
			if n > 48000 {
				return errors.New("Ошибка длины аудиопакета.")
			}
			buf := make([]byte, n*4)
			if flags&2 == 0 && data != nil {
				copy(buf, unsafe.Slice(data, len(buf)))
			}
			if e := status("буфер", reader.call(4, uintptr(n))); e != nil {
				return e
			}
			if err := emit(buf); err != nil {
				return err
			}
		}
	}
}
