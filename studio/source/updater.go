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
	Files  string `json:"files"` // 13.4: SHA-256 of the file list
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
var listHashPattern = regexp.MustCompile(`SHA-256 списка файлов · ([0-9a-f]{64})`)
var packHashPattern = regexp.MustCompile(`SHA-256 пакета обновления · ([0-9a-f]{64})`)

type updateState struct {
	Phase string `json:"phase"` // idle, downloading, checking, installing, ready, error
	Tag   string `json:"tag,omitempty"`
	Got   int64  `json:"got"`
	Total int64  `json:"total"`
	Full  int64  `json:"full,omitempty"` // 13.4: the whole pack, when only its changed files are taken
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

	Tag  string
	List fileListAsset        // 13.4: the list of the pack's files (updatelist.go)
	All  map[string]packAsset // the release's files by name
}

type fileListAsset struct {
	URL  string
	Size int64
	Hash string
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
	all := map[string]packAsset{}
	var pack packAsset
	var list fileListAsset
	for _, a := range rel.Assets {
		if !strings.HasPrefix(a.URL, downloadPrefix+tag+"/") {
			continue
		}
		urls[a.Name] = a.URL
		all[a.Name] = packAsset{Name: a.Name, URL: a.URL, Size: a.Size}
		if strings.HasSuffix(a.Name, listSuffix) && a.Size > 0 && a.Size <= maxListSize {
			list = fileListAsset{URL: a.URL, Size: a.Size}
			d, _ := strings.CutPrefix(a.Digest, "sha256:")
			m := listHashPattern.FindStringSubmatch(rel.Body)
			switch {
			case m != nil && (d == "" || d == m[1]): // the notes and GitHub must agree
				list.Hash = m[1]
			case m == nil && sha256Hex.MatchString(d):
				list.Hash = d
			}
		}
		if strings.HasSuffix(a.Name, "-update.zip") {
			if a.Size <= 0 || a.Size > maxPackSize {
				return packAsset{}, errors.New("Неверный размер пакета.")
			}
			pack = packAsset{Name: a.Name, URL: a.URL, Size: a.Size, Hash: notes}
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
	pack.Tag, pack.List, pack.All = tag, list, all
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
	pack.List.Hash = man.Files // 13.4: signed too, else the full pack
	return pack, nil
}

// download saves the pack and checks its hash. 13.4: a broken connection goes
// on from where it stopped.
func download(a packAsset, to string) error {
	f, err := os.Create(to)
	if err != nil {
		return errors.New("Не удалось записать файл обновления.")
	}
	h := sha256.New()
	err = fetchRange(a.URL, 0, a.Size, false, io.MultiWriter(f, h), func(n int64) {
		setUpdate(func(s *updateState) { s.Got = n })
	})
	if e := f.Close(); err == nil && e != nil {
		err = errDisk
	}
	if err != nil {
		return err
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
		if !ok {
			return nil, fmt.Errorf("Недопустимый путь в пакете: %s", f.Name)
		}
		if f.Mode()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("Ссылка в пакете: %s", f.Name)
		}
		if f.UncompressedSize64 > maxPackSize {
			return nil, fmt.Errorf("Недопустимый файл обновления: %s", f.Name)
		}
		if err := packPath(rel, seen); err != nil {
			return nil, err
		}
		out[rel] = f
	}
	if out["app/VeyraLink.dll"] == nil {
		return nil, errors.New("Это не пакет обновления Veyra Together.")
	}
	return out, nil
}

// packPath refuses a path outside the installation, a repeated one and the
// names the updater keeps for itself.
func packPath(rel string, seen map[string]bool) error {
	clean := path.Clean(rel)
	if rel == "" || clean == "." || clean == ".." || clean != rel || strings.HasPrefix(clean, "../") || strings.Contains(rel, "\\") || strings.Contains(rel, ":") || path.IsAbs(rel) {
		return fmt.Errorf("Недопустимый путь в пакете: %s", rel)
	}
	key := strings.ToLower(rel)
	if seen[key] || strings.HasPrefix(key, "my-pads/") || key == "my-pads" {
		return fmt.Errorf("Недопустимый файл обновления: %s", rel)
	}
	for _, part := range strings.Split(key, "/") {
		if strings.TrimRight(part, ". ") != part || oldFilePattern.MatchString(part) || strings.HasPrefix(part, ".vt-update-") {
			return fmt.Errorf("Недопустимое имя файла: %s", rel)
		}
	}
	seen[key] = true
	return nil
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
	stage, err := stageDir(root)
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(stage)
	var names []string
	for rel, f := range files {
		names = append(names, rel)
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
	return swapIn(root, stage, names)
}

func stageDir(root string) (string, error) {
	stage, err := os.MkdirTemp(filepath.Join(root, "app"), ".vt-update-")
	if err != nil {
		return "", errors.New("Нет доступа на запись в папку Veyra.")
	}
	return stage, nil
}

// installParts (13.4) installs only the files that changed; errNoList when
// the release does not allow it.
func installParts(root string, a packAsset) (int, error) {
	stage, err := stageDir(root)
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(stage)
	names, err := updateParts(root, stage, a)
	if err != nil {
		return 0, err
	}
	setUpdate(func(s *updateState) { s.Phase = "installing" })
	return swapIn(root, stage, names)
}

// swapIn moves the staged files into place, all or none.
func swapIn(root, stage string, names []string) (int, error) {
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
	for _, rel := range names {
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
	if n := pruneScreens(root); n > 0 {
		logEvent("removed %d files of older versions", n)
	}
	tidyCovers()
}

// pruneScreens (17.1) removes what older versions left in Together's own two
// folders: an update only adds and replaces. Veyra reads every file beside its
// screens at every start (12 MB on one PC, most of them gamepads of version 12),
// and a compiled screen without its source would be a trap for later versions.
// The list of the package says what belongs there; without a sound one nothing goes.
func pruneScreens(root string) (gone int) {
	raw, err := os.ReadFile(filepath.Join(root, "app", "package-manifest.json"))
	if err != nil {
		return 0
	}
	var list struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}
	if json.Unmarshal(raw, &list) != nil {
		return 0
	}
	known := map[string]bool{}
	for _, f := range list.Files {
		known[strings.ToLower(path.Clean(strings.ReplaceAll(f.Path, "\\", "/")))] = true
	}
	if !known["qml/veyra/together/shell.qml"] || !known["qml/veyra/main.qml"] {
		return 0
	}
	app := filepath.Join(root, "app")
	for _, dir := range []string{"Veyra/together", "Veyra/pads", "Together/art"} { // 18.0: and the pictures and fonts of 17
		top := filepath.Join(app, "qml", filepath.FromSlash(dir))
		if st, err := os.Lstat(top); err != nil || !st.IsDir() {
			continue // missing, or a link to somewhere else
		}
		var dirs []string
		filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				dirs = append(dirs, p)
				return nil
			}
			rel, err := filepath.Rel(app, p)
			if err == nil && d.Type().IsRegular() && !known[strings.ToLower(filepath.ToSlash(rel))] && os.Remove(p) == nil {
				gone++
			}
			return nil
		})
		for i := len(dirs) - 1; i >= 0; i-- {
			os.Remove(dirs[i]) // only an empty one goes
		}
	}
	return gone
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
		switch n, err := installParts(root, a); {
		case err == nil:
			logEvent("update %s installed: %d changed files, %d of %d bytes", tag, n, updateStatus().Total, a.Size)
			setUpdate(func(s *updateState) { s.Phase, s.Files = "ready", n })
			return
		case !errors.Is(err, errNoList) && !errors.Is(err, errNoRange):
			fail(err)
			return
		default:
			logEvent("update %s: the full pack (%v)", tag, err)
			setUpdate(func(s *updateState) { s.Got, s.Total, s.Full = 0, a.Size, 0 })
		}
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
