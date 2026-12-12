// Package report is the conversions.log writer (quick task 261212-ido):
// the «сообщить о неверной конвертации» consent surface. One press of the
// report_combo hotkey appends one JSONL line — the before/after pair of
// the last correction attempt with its context (appid, ladder level,
// direction, wall-clock instant, latency) — to
// $XDG_STATE_HOME/goswitch/conversions.log (the ~/.local/state fallback).
//
// The file is the ONLY surface that carries correction text: the daemon
// journal stays text-free (D-20 discipline untouched); the explicit
// keypress is the user's consent (SPEC §4.1 revision 2026-12-12). The
// package holds no internal imports — pure stdlib — so session and the
// daemon wiring depend on it without a cycle.
package report

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Filesystem permissions of the consent surface (the configDirPerm
// precedent — named constants, never literals): the directory is private
// to the user, and the file — which carries the before/after text — is
// private by default.
const (
	reportDirPerm  = 0o700
	reportFilePerm = 0o600
)

// Direction string values of a Record (the correct.Detect mapping lives in
// the session layer — this package imports nothing internal).
const (
	// DirEnRu marks a Latin→Cyrillic attempt (ENtoRU).
	DirEnRu = "en2ru"
	// DirRuEn marks a Cyrillic→Latin attempt (RUtoEN).
	DirRuEn = "ru2en"
)

// Record is one conversions.log line: the last correction attempt the
// user chose to report. The JSON tags are the file contract; omitempty
// drops every field an outcome does not carry — a skipped attempt without
// text carries no before/after at all (an empty-buffer refusal carries
// neither), so the file never invents absent content. TS is the wall
// clock of the attempt; Before/After are immutable string copies taken at
// capture time.
type Record struct {
	TS        time.Time `json:"ts"`
	Outcome   string    `json:"outcome"` // "done" or "skipped"
	Reason    string    `json:"reason,omitempty"`
	Level     int       `json:"level,omitempty"`
	Dir       string    `json:"dir,omitempty"`
	App       string    `json:"app,omitempty"`
	LatencyMS int64     `json:"latency_ms,omitempty"`
	Before    string    `json:"before,omitempty"`
	After     string    `json:"after,omitempty"`
}

// ResolvePath resolves the conversions.log location: XDG_STATE_HOME when
// set, the XDG default fallback (~/.local/state) under the user's home
// otherwise. An unresolvable environment (no XDG and no home) returns ""
// — the writer's disabled mode, never a panic.
func ResolvePath() string {
	if v := os.Getenv("XDG_STATE_HOME"); v != "" {
		return filepath.Join(v, "goswitch", "conversions.log")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}

	return filepath.Join(home, ".local", "state", "goswitch", "conversions.log")
}

// Writer appends JSONL records to one conversions.log path. The zero
// value is not usable — build with New. Safe for concurrent use: the
// directory creation runs once (sync.Once), every Report opens its own
// append handle and closes it, so parallel appends serialize at the file
// layer (O_APPEND single writes).
type Writer struct {
	path string
	once sync.Once
}

// New builds a Writer for path (ResolvePath's product in the daemon
// wiring; "" is the disabled mode — every Report warns and writes
// nothing).
func New(path string) *Writer {
	return &Writer{path: path}
}

// Report appends one line for rec. Errors are LOUD but never fatal: any
// failure on any step warns («conversion report write failed») and
// discards the record — a broken surface must not wedge the correction
// path (the keypress never waits on I/O semantics live one layer up).
// The directory creation is lazy (the first Report) and attempted once.
func (w *Writer) Report(rec Record) {
	if w.path == "" {
		slog.Warn("conversion report disabled")

		return
	}
	w.once.Do(func() {
		if err := os.MkdirAll(filepath.Dir(w.path), reportDirPerm); err != nil {
			slog.Warn("conversion report write failed", "error", err)
		}
	})
	data, err := json.Marshal(rec)
	if err != nil {
		slog.Warn("conversion report write failed", "error", err)

		return
	}
	data = append(data, '\n')
	f, err := os.OpenFile(w.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, reportFilePerm)
	if err != nil {
		slog.Warn("conversion report write failed", "error", err)

		return
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close() // best-effort; the write failure is the loud one
		slog.Warn("conversion report write failed", "error", err)

		return
	}
	if err := f.Close(); err != nil {
		slog.Warn("conversion report write failed", "error", err)
	}
}
