// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.4: small updates. The release carries a list of the pack's files with
// their SHA-256 and places inside the ZIP (tools/filelist, made by the
// release workflow). The updater compares its own files with the list and
// takes only the changed ones out of the full pack, by HTTP Range: about 6 MB
// instead of 135 between two versions, whichever version is installed. The
// list itself is checked by its SHA-256 from the release, every file by the
// one in the list.
//
// The optional engine with the Together stream (Zero Copy) is a second pack
// in the list: where it is installed it is updated too. Before 13.4 every
// update put the official player back.

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	listSuffix  = "-files.json"
	maxListSize = 4 << 20
	rangeGap    = 64 << 10 // files this close are fetched together
)

type listFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	At     int64  `json:"at"`     // of the data in the ZIP
	Packed int64  `json:"packed"` // bytes there
	Stored bool   `json:"stored,omitempty"`
}

type listPack struct {
	Name   string     `json:"name"`
	Size   int64      `json:"size"`
	Engine bool       `json:"engine,omitempty"`
	Files  []listFile `json:"files"`
}

type updateList struct {
	Tag   string     `json:"tag"`
	Packs []listPack `json:"packs"`
}

// errNoList: this release has no usable list, take the full pack.
var errNoList = errors.New("no file list")

// readList checks the list against the release it came with.
func readList(data []byte, tag string, assets map[string]packAsset) (updateList, error) {
	var l updateList
	if json.Unmarshal(data, &l) != nil || l.Tag != tag || len(l.Packs) == 0 || len(l.Packs) > 4 || l.Packs[0].Engine {
		return l, errors.New("Список файлов обновления повреждён.")
	}
	for _, p := range l.Packs {
		a, ok := assets[p.Name]
		if !ok || a.Size != p.Size {
			return l, errors.New("Список файлов обновления не совпадает с релизом.")
		}
		seen := map[string]bool{}
		link := false
		for _, f := range p.Files {
			if err := packPath(f.Path, seen); err != nil {
				return l, err
			}
			if f.Size < 0 || f.Size > maxPackSize || f.At < 0 || f.Packed < 0 || f.At > p.Size-f.Packed || f.Stored && f.Packed != f.Size || !sha256Hex.MatchString(f.SHA256) {
				return l, fmt.Errorf("Неверная запись в списке файлов: %s", f.Path)
			}
			link = link || f.Path == "app/VeyraLink.dll"
		}
		if !p.Engine && !link {
			return l, errors.New("Это не пакет обновления Veyra Together.")
		}
	}
	return l, nil
}

// engineMark is a text only the patched player has (studio/veyra-patch).
const engineMark = "together-stream"

// hasEngine tells that the player in root has the Together stream.
func hasEngine(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, "app", "veyra_qml_ui.exe"))
	if err != nil {
		return false
	}
	wide := make([]byte, 0, 2*len(engineMark))
	for _, c := range []byte(engineMark) {
		wide = append(wide, c, 0)
	}
	return bytes.Contains(b, []byte(engineMark)) || bytes.Contains(b, wide)
}

type fetchPart struct {
	pack string
	file listFile
}

// changedFiles compares the installation with the list.
func changedFiles(root string, l updateList, engine bool) []fetchPart {
	want := map[string]fetchPart{}
	var order []string
	for _, p := range l.Packs {
		if p.Engine && !engine {
			continue
		}
		for _, f := range p.Files {
			key := strings.ToLower(f.Path)
			if _, ok := want[key]; !ok {
				order = append(order, key)
			}
			want[key] = fetchPart{p.Name, f}
		}
	}
	var out []fetchPart
	for _, key := range order {
		w := want[key]
		if fileHash(filepath.Join(root, filepath.FromSlash(w.file.Path)), w.file.Size) != w.file.SHA256 {
			out = append(out, w)
		}
	}
	return out
}

// fileHash is the file's SHA-256, "" when it is absent or of another size.
func fileHash(p string, size int64) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || info.Size() != size || !info.Mode().IsRegular() {
		return ""
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

type byteSpan struct {
	pack     string
	from, to int64 // to is past the end
	files    []listFile
}

// spans joins the files that lie next to each other in the ZIP.
func spans(parts []fetchPart) []byteSpan {
	parts = slices.Clone(parts)
	slices.SortStableFunc(parts, func(a, b fetchPart) int {
		if c := strings.Compare(a.pack, b.pack); c != 0 {
			return c
		}
		return int(min(1, max(-1, a.file.At-b.file.At)))
	})
	var out []byteSpan
	for _, p := range parts {
		end := p.file.At + p.file.Packed
		if n := len(out) - 1; n >= 0 && out[n].pack == p.pack && p.file.At-out[n].to <= rangeGap {
			out[n].to = max(out[n].to, end)
			out[n].files = append(out[n].files, p.file)
			continue
		}
		out = append(out, byteSpan{p.pack, p.file.At, end, []listFile{p.file}})
	}
	return out
}

// updateParts brings the changed files of a release into the staging folder
// and returns their paths.
func updateParts(root, stage string, a packAsset) ([]string, error) {
	if a.List.URL == "" || a.List.Hash == "" {
		return nil, errNoList
	}
	var raw bytes.Buffer
	if err := fetchRange(a.List.URL, 0, a.List.Size, false, &raw, func(int64) {}); err != nil {
		return nil, errNoList
	}
	if s := sha256.Sum256(raw.Bytes()); hex.EncodeToString(s[:]) != a.List.Hash {
		return nil, errors.New("Контрольная сумма списка файлов не совпала. Обновление не установлено.")
	}
	l, err := readList(raw.Bytes(), a.Tag, a.All)
	if err != nil {
		return nil, err
	}
	parts := changedFiles(root, l, hasEngine(root))
	todo := spans(parts)
	var total int64
	for _, s := range todo {
		total += s.to - s.from
	}
	setUpdate(func(s *updateState) { s.Got, s.Total, s.Full = 0, total, l.Packs[0].Size })
	tmp := filepath.Join(stage, ".part")
	defer os.Remove(tmp)
	var done int64
	var names []string
	for _, s := range todo {
		f, err := os.Create(tmp)
		if err != nil {
			return nil, errors.New("Нет доступа на запись в папку Veyra.")
		}
		err = fetchRange(a.All[s.pack].URL, s.from, s.to, true, f, func(n int64) {
			setUpdate(func(u *updateState) { u.Got = done + n })
		})
		for _, one := range s.files {
			if err == nil {
				err = unpackPart(stage, one, io.NewSectionReader(f, one.At-s.from, one.Packed))
				names = append(names, one.Path)
			}
		}
		f.Close()
		if err != nil {
			return nil, err
		}
		done += s.to - s.from
	}
	return names, nil
}

// unpackPart writes one file into the staging folder and checks its hash.
func unpackPart(stage string, f listFile, data io.Reader) error {
	dst := filepath.Join(stage, filepath.FromSlash(f.Path))
	if os.MkdirAll(filepath.Dir(dst), 0o755) != nil {
		return errors.New("Нет доступа на запись в папку Veyra.")
	}
	if !f.Stored {
		data = flate.NewReader(data)
	}
	w, err := os.Create(dst)
	if err != nil {
		return errors.New("Нет доступа на запись в папку Veyra.")
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), io.LimitReader(data, f.Size+1))
	if e := w.Close(); e != nil {
		return errors.New("Не удалось распаковать пакет: нет места или доступа.")
	}
	if err != nil || n != f.Size || hex.EncodeToString(h.Sum(nil)) != f.SHA256 {
		return fmt.Errorf("Контрольная сумма файла %s не совпала. Обновление не установлено.", f.Path)
	}
	return nil
}

var (
	errNoRange = errors.New("Сервер не отдаёт файл частями.")
	fetchIdle  = 30 * time.Second // no byte for this long: the connection is dead
	fetchTries = 8                // failures in a row
	fetchPause = time.Second
)

// fetchRange writes bytes from..to of a file. A broken connection goes on
// from where it stopped. part: a server that ignores the range is an error;
// otherwise the start of the whole file is read again and skipped.
func fetchRange(url string, from, to int64, part bool, w io.Writer, progress func(int64)) error {
	var got int64
	last := errors.New("Загрузка прервалась: нет связи.")
	for fails := 0; from+got < to; {
		n, err := fetchOnce(url, from+got, to, part, w, func(k int64) { progress(got + k) })
		got += n
		if errors.Is(err, errNoRange) || errors.Is(err, errDisk) || errors.As(err, new(errRefused)) {
			return err
		}
		if err == nil && n == 0 {
			err = errors.New("Пакет скачан не полностью.")
		}
		if err != nil {
			last = err
			if fails++; n > 0 {
				fails = 1
			}
			if fails >= fetchTries {
				return last
			}
			time.Sleep(min(fetchPause<<(fails-1), 15*time.Second))
		}
	}
	return nil
}

var errDisk = errors.New("Не хватает места на диске.")

// errRefused is an answer that will not change: no use to try again.
type errRefused struct{ code int }

func (e errRefused) Error() string {
	return fmt.Sprintf("Загрузка: GitHub ответил %d.", e.code)
}

func fetchOnce(url string, from, to int64, part bool, w io.Writer, progress func(int64)) (int64, error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	idle := time.AfterFunc(fetchIdle, cancel)
	defer idle.Stop()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, err
	}
	if part || from > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", from, to-1))
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, errors.New("Загрузка прервалась: нет связи.")
	}
	defer res.Body.Close()
	body := io.Reader(res.Body)
	switch {
	case res.StatusCode == 206:
		if !strings.HasPrefix(res.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", from)) {
			return 0, errNoRange
		}
	case res.StatusCode == 200 && part:
		return 0, errNoRange
	case res.StatusCode == 200:
		if n, _ := io.CopyN(io.Discard, &alive{body, idle}, from); n < from {
			return 0, errors.New("Загрузка прервалась.")
		}
	case res.StatusCode >= 400 && res.StatusCode < 500 && res.StatusCode != 408 && res.StatusCode != 429:
		return 0, errRefused{res.StatusCode}
	default:
		return 0, fmt.Errorf("Загрузка: GitHub ответил %d.", res.StatusCode)
	}
	var got int64
	buf := make([]byte, 256<<10)
	for from+got < to {
		n, err := (&alive{body, idle}).Read(buf[:min(int64(len(buf)), to-from-got)])
		if n > 0 {
			if _, e := w.Write(buf[:n]); e != nil {
				return got, errDisk
			}
			got += int64(n)
			progress(got)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return got, errors.New("Загрузка прервалась.")
		}
	}
	return got, nil
}

// alive puts off the idle timer with every read.
type alive struct {
	r    io.Reader
	idle *time.Timer
}

func (a *alive) Read(p []byte) (int, error) {
	n, err := a.r.Read(p)
	a.idle.Reset(fetchIdle)
	return n, err
}
