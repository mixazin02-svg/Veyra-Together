// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.4: «Отчёт о проблеме» for the Qt screens. Until now its button was only
// in the old web panel, which no screen opens any more.

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

type reportJob struct {
	mu   sync.Mutex
	Busy bool   `json:"busy"`
	File string `json:"file"` // the name only
	Err  string `json:"error"`
	path string
}

var reports reportJob

// command: "report" writes one and shows it in Explorer, "report-show" shows
// it again, "report-state" only answers.
func (r *reportJob) command(op string) []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch op {
	case "report":
		if r.Busy {
			break
		}
		r.Busy, r.File, r.Err = true, "", ""
		go func() {
			defer guard("report")
			path, err := writeReport(sessionJSON())
			r.mu.Lock()
			defer r.mu.Unlock()
			r.Busy = false
			if err != nil {
				r.Err = err.Error()
				return
			}
			r.path, r.File = path, filepath.Base(path)
			go reveal(path)
		}()
	case "report-show":
		if r.path != "" {
			path := r.path
			go reveal(path)
		}
	}
	out, _ := json.Marshal(map[string]any{"busy": r.Busy, "file": r.File, "error": r.Err})
	return out
}

// sessionJSON is what the screens show now, without anything that opens a room.
func sessionJSON() []byte {
	guest.mu.Lock()
	g := guest.st
	guest.mu.Unlock()
	hostNative.mu.Lock()
	o := hostNative.st
	hostNative.mu.Unlock()
	checks.mu.Lock()
	c := checks.st
	checks.mu.Unlock()
	g.Room, g.Reply, g.Check = "", "", ""
	o.Code, o.Invite, o.Check = "", "", ""
	data, err := json.Marshal(map[string]any{"guest": g, "owner": o, "check": c, "view": readView()})
	if err != nil {
		return []byte("{}")
	}
	return data
}

// writeReport writes one ZIP with what helps to understand a failure:
// versions, the event log, crash notes, Veyra logs and the session's state.
func writeReport(session []byte) (string, error) {
	// Belt and braces: the caller leaves secrets out, this masks them too.
	session = secretKeys.ReplaceAll(session, []byte(`"$1":"…"`))
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	add := func(name string, data []byte) {
		if f, e := z.Create(name); e == nil {
			f.Write(data)
		}
	}
	var pretty bytes.Buffer
	if json.Indent(&pretty, session, "", "  ") == nil {
		session = pretty.Bytes()
	}
	status, armed, active := "", false, false
	if b := current; b != nil {
		b.Lock()
		status, armed, active = b.status(), b.armed, b.active
		b.Unlock()
	}
	info := fmt.Sprintf("Veyra Together %s\nВремя: %s\nСистема: %s/%s, %s, ЦП: %d\nGo: %s\nXbox V2: %s, управление передано: %v, ввод идёт: %v\nВстреча: %s\nЭкран: %s\n",
		togetherVersion, time.Now().Format(time.RFC3339), runtime.GOOS, runtime.GOARCH, osVersion(), runtime.NumCPU(), runtime.Version(), status, armed, active, meetNow(), screens.line())
	add("report.txt", []byte(info))
	add("session.json", session)
	add("events.txt", []byte(strings.Join(eventLines(), "\n")+"\n"))
	add("bell/state.json", bellCommand([]byte(`{"op":"bell"}`))) // 14.2 (bell.go)
	if data, e := json.MarshalIndent(stats.snapshot(), "", "  "); e == nil {
		add("input-stats.json", data)
	}
	// crash notes and VTPlay dumps, newest first
	if dir, e := togetherDir(); e == nil {
		if data, e := readTail(filepath.Join(dir, bellLogName), 1<<20); e == nil {
			add("bell/log.txt", data)
		}
		files, _ := filepath.Glob(filepath.Join(dir, "crash-*"))
		sort.Sort(sort.Reverse(sort.StringSlice(files)))
		for i, f := range files {
			if i >= 6 {
				break
			}
			if data, e := readTail(f, 8<<20); e == nil {
				add("crash/"+filepath.Base(f), data)
			}
		}
	}
	if exe, e := os.Executable(); e == nil {
		logs, _ := filepath.Glob(filepath.Join(filepath.Dir(exe), "..", "logs", "*.log"))
		for _, f := range logs {
			if data, e := readTail(f, 1<<20); e == nil {
				add("veyra-logs/"+filepath.Base(f), data)
			}
		}
	}
	if z.Close() != nil {
		return "", errors.New("Не удалось собрать отчёт.")
	}
	path := filepath.Join(reportDir(), "VeyraTogether-report-"+time.Now().Format("20060102-150405")+".zip")
	if e := os.WriteFile(path, buf.Bytes(), 0600); e != nil {
		return "", fmt.Errorf("Не удалось сохранить отчёт: %w", e)
	}
	logEvent("report saved: %s", filepath.Base(path))
	return path, nil
}
