// SPDX-License-Identifier: GPL-3.0-only
package main

// 10.2: one-click update. The panel asks for a release tag; the bridge
// downloads that release's update pack from this project's GitHub releases,
// checks it against the SHA-256 the release workflow writes into the notes,
// unpacks it next to the installation and swaps the files in.
//
// Windows lets a loaded DLL or a running EXE be renamed but not overwritten,
// so every replaced file is first renamed to "<name>.vtold" and the new file
// is moved into place. If any step fails, the files already swapped are put
// back. The old copies are removed on the next start. The new version runs
// after Veyra restarts.

import (
	"archive/zip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	oldFilePattern = regexp.MustCompile(`(?i)\.vtold\d*$`)
	releaseTagAPI  = "https://api.github.com/repos/mixazin02-svg/Veyra-Together/releases/tags/"
	downloadPrefix = releasesPage + "/download/"
	updateRoot     = installRoot // the folder with Veyra.exe and app/
)

const (
	packPrefix  = "Veyra-Together/"
	maxPackSize = 768 << 20
	oldSuffix   = ".vtold"
)

// 11.0: the release workflow signs update-manifest.json with Ed25519
// (tools/sign). updateSignKey is the public key, base64; while it is empty a
// release is checked by the SHA-256 in its notes alone. Once it is set, an
// update without a valid signature is refused.
var updateSignKey = ""

const manifestName = "update-manifest.json"

type updateManifest struct {
	Tag    string `json:"tag"`
	Pack   string `json:"pack"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// verifyManifest checks the signature of a manifest and reads it.
func verifyManifest(data, sig []byte, key string) (updateManifest, error) {
	var m updateManifest
	pub, err := base64.StdEncoding.DecodeString(key)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return m, errors.New("Неверный ключ подписи обновлений.")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil || !ed25519.Verify(ed25519.PublicKey(pub), data, raw) {
		return m, errors.New("Подпись обновления не совпала. Пакет не установлен.")
	}
	if json.Unmarshal(data, &m) != nil || len(m.SHA256) != 64 {
		return m, errors.New("Манифест обновления повреждён.")
	}
	return m, nil
}

// fetchSmall reads a small release asset (the manifest and its signature).
func fetchSmall(url string) ([]byte, error) {
	res, err := (&http.Client{Timeout: 15 * time.Second}).Get(url)
	if err != nil {
		return nil, errors.New("Нет связи с GitHub.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub ответил %d.", res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, 64<<10))
}

var tagPattern = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[a-z]+\.\d+)?$`)
var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)
var packHashPattern = regexp.MustCompile(`SHA-256 пакета обновления · ([0-9a-f]{64})`)

type updateState struct {
	Phase string `json:"phase"` // idle, downloading, checking, installing, ready, error
	Tag   string `json:"tag,omitempty"`
	Got   int64  `json:"got"`
	Total int64  `json:"total"`
	Files int    `json:"files,omitempty"`
	Error string `json:"error,omitempty"`
}

var updater struct {
	sync.Mutex
	st updateState
}

func updateStatus() updateState {
	updater.Lock()
	defer updater.Unlock()
	if updater.st.Phase == "" {
		updater.st.Phase = "idle"
	}
	return updater.st
}

func setUpdate(f func(*updateState)) {
	updater.Lock()
	f(&updater.st)
	updater.Unlock()
}

// versionParts parses v1.2.3 or v1.2.3-alpha.4; a release without a suffix
// is newer than any pre-release of the same version.
func versionParts(tag string) ([4]int, bool) {
	m := regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(?:-[a-z]+\.?(\d+))?`).FindStringSubmatch(tag)
	if m == nil {
		return [4]int{}, false
	}
	var v [4]int
	for i := 0; i < 3; i++ {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	v[3] = 1 << 30
	if m[4] != "" {
		v[3], _ = strconv.Atoi(m[4])
	}
	return v, true
}

func newerVersion(a, b string) bool {
	x, ok1 := versionParts(a)
	y, ok2 := versionParts(b)
	if !ok1 || !ok2 {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

// installRoot is the folder that holds Veyra.exe: the parent of app/.
func installRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(filepath.Base(exe), "veyra_qml_ui.exe") {
		return "", errors.New("Обновление работает только в сборке Veyra Together.")
	}
	return filepath.Dir(filepath.Dir(exe)), nil
}

type packAsset struct {
	Name, URL string
	Size      int64
	Hash      string
}

func findPack(tag string) (packAsset, error) {
	req, _ := http.NewRequest("GET", releaseTagAPI+tag, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "VeyraTogether/"+togetherVersion)
	res, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return packAsset{}, errors.New("Нет связи с GitHub.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return packAsset{}, fmt.Errorf("GitHub ответил %d.", res.StatusCode)
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Body   string `json:"body"`
		Draft  bool   `json:"draft"`
		Assets []struct {
			Name string `json:"name"`
			Size int64  `json:"size"`
			URL  string `json:"browser_download_url"`
			// 11.7.1: GitHub's own SHA-256 of the file ("sha256:…"), for
			// releases whose notes lack the line (11.5.2–11.7.0)
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&rel) != nil || rel.Tag != tag || rel.Draft {
		return packAsset{}, errors.New("Релиз не найден.")
	}
	notes := ""
	if m := packHashPattern.FindStringSubmatch(rel.Body); m != nil {
		notes = m[1]
	}
	urls := map[string]string{}
	var pack packAsset
	for _, a := range rel.Assets {
		if !strings.HasPrefix(a.URL, downloadPrefix+tag+"/") {
			continue
		}
		urls[a.Name] = a.URL
		if strings.HasSuffix(a.Name, "-update.zip") {
			if a.Size <= 0 || a.Size > maxPackSize {
				return packAsset{}, errors.New("Неверный размер пакета.")
			}
			pack = packAsset{a.Name, a.URL, a.Size, notes}
			if d, ok := strings.CutPrefix(a.Digest, "sha256:"); ok && sha256Hex.MatchString(d) {
				if notes != "" && notes != d {
					return packAsset{}, errors.New("Контрольная сумма в описании релиза не совпадает с GitHub. Пакет не установлен.")
				}
				pack.Hash = d
			}
		}
	}
	if pack.URL == "" {
		return packAsset{}, errors.New("В релизе нет пакета обновления.")
	}
	if updateSignKey == "" {
		if pack.Hash == "" {
			return packAsset{}, errors.New("В описании релиза нет контрольной суммы пакета. Скачайте его вручную.")
		}
		return pack, nil
	}
	// 11.0: the signed manifest decides; the notes, when present, must agree
	if urls[manifestName] == "" || urls[manifestName+".sig"] == "" {
		return packAsset{}, errors.New("Релиз не подписан. Пакет не установлен.")
	}
	data, err := fetchSmall(urls[manifestName])
	if err != nil {
		return packAsset{}, err
	}
	sig, err := fetchSmall(urls[manifestName+".sig"])
	if err != nil {
		return packAsset{}, err
	}
	man, err := verifyManifest(data, sig, updateSignKey)
	if err != nil {
		return packAsset{}, err
	}
	if man.Tag != tag || man.Pack != pack.Name || man.Size != pack.Size || (notes != "" && notes != man.SHA256) {
		return packAsset{}, errors.New("Манифест обновления не совпадает с релизом. Пакет не установлен.")
	}
	pack.Hash = man.SHA256
	return pack, nil
}

// download saves the pack and checks its hash.
func download(a packAsset, to string) error {
	res, err := (&http.Client{Timeout: 30 * time.Minute}).Get(a.URL)
	if err != nil {
		return errors.New("Загрузка прервалась: нет связи.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("Загрузка: GitHub ответил %d.", res.StatusCode)
	}
	f, err := os.Create(to)
	if err != nil {
		return errors.New("Не удалось записать файл обновления.")
	}
	h := sha256.New()
	buf := make([]byte, 256<<10)
	var got int64
	for {
		n, err := res.Body.Read(buf)
		if n > 0 {
			got += int64(n)
			if got > a.Size {
				f.Close()
				return errors.New("Пакет больше заявленного размера.")
			}
			h.Write(buf[:n])
			if _, e := f.Write(buf[:n]); e != nil {
				f.Close()
				return errors.New("Не хватает места на диске.")
			}
			setUpdate(func(s *updateState) { s.Got = got })
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			f.Close()
			return errors.New("Загрузка прервалась.")
		}
	}
	if f.Close() != nil || got != a.Size {
		return errors.New("Пакет скачан не полностью.")
	}
	if hex.EncodeToString(h.Sum(nil)) != a.Hash {
		return errors.New("Контрольная сумма не совпала. Пакет не установлен.")
	}
	return nil
}

// packFiles lists the pack's files relative to the installation and rejects
// anything outside it.
func packFiles(z *zip.Reader) (map[string]*zip.File, error) {
	out := map[string]*zip.File{}
	seen := make(map[string]bool)
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rel, ok := strings.CutPrefix(f.Name, packPrefix)
		clean := path.Clean(rel)
		if !ok || rel == "" || clean == "." || clean == ".." || clean != rel || strings.HasPrefix(clean, "../") || strings.Contains(rel, "\\") || strings.Contains(rel, ":") || path.IsAbs(rel) {
			return nil, fmt.Errorf("Недопустимый путь в пакете: %s", f.Name)
		}
		if f.Mode()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("Ссылка в пакете: %s", f.Name)
		}
		key := strings.ToLower(rel)
		if seen[key] || f.UncompressedSize64 > maxPackSize || strings.HasPrefix(key, "my-pads/") || key == "my-pads" {
			return nil, fmt.Errorf("Недопустимый файл обновления: %s", f.Name)
		}
		for _, part := range strings.Split(key, "/") {
			if strings.TrimRight(part, ". ") != part || oldFilePattern.MatchString(part) || strings.HasPrefix(part, ".vt-update-") {
				return nil, fmt.Errorf("Недопустимое имя файла: %s", f.Name)
			}
		}
		seen[key] = true
		out[rel] = f
	}
	if out["app/VeyraLink.dll"] == nil {
		return nil, errors.New("Это не пакет обновления Veyra Together.")
	}
	return out, nil
}

// install unpacks into a staging folder inside root, then swaps every file.
func install(root, packPath string) (int, error) {
	z, err := zip.OpenReader(packPath)
	if err != nil {
		return 0, errors.New("Пакет повреждён.")
	}
	defer z.Close()
	files, err := packFiles(&z.Reader)
	if err != nil {
		return 0, err
	}
	stage, err := os.MkdirTemp(filepath.Join(root, "app"), ".vt-update-")
	if err != nil {
		return 0, errors.New("Нет доступа на запись в папку Veyra.")
	}
	defer os.RemoveAll(stage)
	for rel, f := range files {
		dst := filepath.Join(stage, filepath.FromSlash(rel))
		if os.MkdirAll(filepath.Dir(dst), 0o755) != nil {
			return 0, errors.New("Нет доступа на запись в папку Veyra.")
		}
		r, err := f.Open()
		if err != nil {
			return 0, errors.New("Пакет повреждён.")
		}
		w, err := os.Create(dst)
		if err == nil {
			var n int64
			n, err = io.Copy(w, io.LimitReader(r, maxPackSize+1))
			if err == nil && uint64(n) != f.UncompressedSize64 {
				err = io.ErrUnexpectedEOF
			}
			if e := w.Close(); err == nil {
				err = e
			}
		}
		r.Close()
		if err != nil {
			return 0, errors.New("Не удалось распаковать пакет: нет места или доступа.")
		}
	}
	type swap struct{ dst, old string }
	var done []swap
	undo := func() {
		for i := len(done) - 1; i >= 0; i-- {
			s := done[i]
			os.Remove(s.dst)
			if s.old != "" {
				os.Rename(s.old, s.dst)
			}
		}
	}
	for rel := range files {
		dst := filepath.Join(root, filepath.FromSlash(rel))
		src := filepath.Join(stage, filepath.FromSlash(rel))
		if os.MkdirAll(filepath.Dir(dst), 0o755) != nil {
			undo()
			return 0, errors.New("Нет доступа на запись в папку Veyra.")
		}
		old := ""
		if info, err := os.Lstat(dst); err == nil {
			if !info.Mode().IsRegular() {
				undo()
				return 0, fmt.Errorf("Нельзя заменить каталог или ссылку %s.", rel)
			}
			old = freeOldName(dst)
			if old == "" {
				undo()
				return 0, fmt.Errorf("Не удалось сохранить старую версию %s.", rel)
			}
			if os.Rename(dst, old) != nil {
				undo()
				return 0, fmt.Errorf("Файл занят: %s. Закройте другие окна Veyra и попробуйте снова.", rel)
			}
		}
		if os.Rename(src, dst) != nil {
			if old != "" {
				os.Rename(old, dst)
			}
			undo()
			return 0, fmt.Errorf("Не удалось заменить %s.", rel)
		}
		done = append(done, swap{dst, old})
	}
	return len(done), nil
}

// freeOldName picks name.vtold, or name.vtoldN when an older copy is still
// loaded and cannot be deleted.
func freeOldName(dst string) string {
	for i := 0; i < 128; i++ {
		name := dst + oldSuffix
		if i > 0 {
			name += strconv.Itoa(i)
		}
		info, err := os.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) || (err == nil && info.Mode().IsRegular() && os.Remove(name) == nil) {
			return name
		}
	}
	return ""
}

// cleanupOld removes the copies left by the last update and stale staging
// folders. Files still loaded stay until the next start.
func cleanupOld(root string) {
	filepath.WalkDir(filepath.Join(root, "app"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), ".vt-update-") {
			os.RemoveAll(p)
			return filepath.SkipDir
		}
		if !d.IsDir() && oldFilePattern.MatchString(d.Name()) {
			os.Remove(p)
		}
		return nil
	})
}

func startUpdate(tag string) error {
	if !tagPattern.MatchString(tag) || !newerVersion(tag, togetherVersion) {
		return errors.New("Эта версия не новее установленной.")
	}
	root, err := updateRoot()
	if err != nil {
		return err
	}
	updater.Lock()
	if p := updater.st.Phase; p == "downloading" || p == "checking" || p == "installing" {
		updater.Unlock()
		return errors.New("Обновление уже идёт.")
	}
	updater.st = updateState{Phase: "downloading", Tag: tag}
	updater.Unlock()
	go func() {
		defer guard("update")
		fail := func(e error) {
			logEvent("update %s: %v", tag, e)
			setUpdate(func(s *updateState) { s.Phase, s.Error = "error", e.Error() })
		}
		a, err := findPack(tag)
		if err != nil {
			fail(err)
			return
		}
		setUpdate(func(s *updateState) { s.Total = a.Size })
		dir, err := togetherDir()
		if err == nil {
			err = os.MkdirAll(dir, 0o700)
		}
		if err != nil {
			fail(errors.New("Нет доступа к папке настроек."))
			return
		}
		pack := filepath.Join(dir, "update-"+tag+".zip")
		defer os.Remove(pack)
		if err = download(a, pack); err != nil {
			fail(err)
			return
		}
		setUpdate(func(s *updateState) { s.Phase = "installing" })
		n, err := install(root, pack)
		if err != nil {
			fail(err)
			return
		}
		logEvent("update %s installed: %d files", tag, n)
		setUpdate(func(s *updateState) { s.Phase, s.Files = "ready", n })
	}()
	return nil
}

// updateAPI: POST /update with a tag starts; an empty body reads the state.
func updateAPI(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 64))
	if tag := strings.TrimSpace(string(body)); tag != "" {
		if err := startUpdate(tag); err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updateStatus())
}

var refreshing atomic.Bool

// latestRelease returns the newest release above this version from the
// cached release list ("" when none or offline).
func latestRelease() (tag, name string) {
	releaseCache.Lock()
	data := releaseCache.data
	stale := data == nil || time.Since(releaseCache.at) > time.Hour
	releaseCache.Unlock()
	if stale && refreshing.CompareAndSwap(false, true) {
		// The Qt screen calls this on its UI thread: never wait for GitHub here.
		go func() {
			defer refreshing.Store(false)
			defer guard("releases")
			if d, e := fetchReleases(); e == nil {
				releaseCache.Lock()
				releaseCache.at, releaseCache.data = time.Now(), d
				releaseCache.Unlock()
			}
		}()
	}
	var list struct {
		Releases []releaseInfo `json:"releases"`
	}
	if json.Unmarshal(data, &list) != nil {
		return "", ""
	}
	for _, r := range list.Releases {
		if tagPattern.MatchString(r.Tag) && newerVersion(r.Tag, togetherVersion) && (tag == "" || newerVersion(r.Tag, tag)) {
			hasPack := false
			for _, a := range r.Assets {
				hasPack = hasPack || strings.HasSuffix(a.Name, "-update.zip")
			}
			if hasPack {
				tag, name = r.Tag, r.Name
			}
		}
	}
	return
}

// qtUpdate serves the update ops of the Qt screen (VeyraGuest channel).
func qtUpdate(op, tag string) []byte {
	out := map[string]any{"current": togetherVersion}
	switch op {
	case "update-check":
		t, n := latestRelease()
		out["latest"], out["name"] = t, n
	case "update-start":
		if err := startUpdate(tag); err != nil {
			out["startError"] = err.Error()
		}
	}
	out["state"] = updateStatus()
	b, _ := json.Marshal(out)
	return b
}
