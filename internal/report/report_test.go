package report_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Djarvur/goswitch/internal/report"
)

// syncBuffer is a mutex-guarded log sink: the writer's WARN paths log from
// the test goroutine, the guard keeps the shape honest regardless (the
// session corpus idiom).
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

// Write appends under the guard. bytes.Buffer.Write is documented to
// always return a nil error, so there is nothing to propagate.
func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	n, _ := b.buf.Write(p)

	return n, nil
}

// String snapshots the buffer under the guard.
func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.String()
}

// captureLogs redirects the process default logger into a guarded buffer.
func captureLogs(t *testing.T) *syncBuffer {
	t.Helper()
	buf := &syncBuffer{}
	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, nil)))

	return buf
}

// doneRecord returns the corpus's performed-attempt record: the full
// field set the conversions.log line carries for a completed correction
// (quick 261212-ido). TS is a fixed wall-clock instant — the JSON round
// trip must preserve it. A function, not a package var — the strict lint
// forbids mutable globals (the DefaultTerminals precedent).
func doneRecord() report.Record {
	return report.Record{
		TS:        time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC),
		Outcome:   "done",
		Level:     1,
		Dir:       report.DirEnRu,
		App:       "org.test.App",
		LatencyMS: 12,
		Before:    "ghbdtn",
		After:     "привет",
	}
}

// skippedRecord returns the corpus's refused-attempt record: only the
// outcome and the reason slug (plus ts) — the omitempty discipline drops
// the absent fields (empty-buffer refusals carry no text at all).
func skippedRecord() report.Record {
	return report.Record{
		TS:      time.Date(2026, 12, 12, 10, 0, 1, 0, time.UTC),
		Outcome: "skipped",
		Reason:  "empty-buffer",
	}
}

// TestResolvePath pins the state-home resolution (quick 261212-ido):
// XDG_STATE_HOME wins when set, the ~/.local/state fallback follows the
// XDG default, and an unresolvable environment (both empty) returns "" —
// the writer's disabled mode, never a panic.
func TestResolvePath(t *testing.T) {
	t.Run("XDG_STATE_HOME wins", func(t *testing.T) {
		xdg := filepath.Join(t.TempDir(), "state")
		t.Setenv("XDG_STATE_HOME", xdg)
		t.Setenv("HOME", filepath.Join(t.TempDir(), "home"))

		want := filepath.Join(xdg, "goswitch", "conversions.log")
		if got := report.ResolvePath(); got != want {
			t.Errorf("ResolvePath() = %q, want %q", got, want)
		}
	})

	t.Run("HOME fallback", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", "")
		home := filepath.Join(t.TempDir(), "home")
		t.Setenv("HOME", home)

		want := filepath.Join(home, ".local", "state", "goswitch", "conversions.log")
		if got := report.ResolvePath(); got != want {
			t.Errorf("ResolvePath() = %q, want %q", got, want)
		}
	})

	t.Run("unresolvable environment", func(t *testing.T) {
		t.Setenv("XDG_STATE_HOME", "")
		t.Setenv("HOME", "")

		if got := report.ResolvePath(); got != "" {
			t.Errorf("ResolvePath() = %q, want \"\" — no XDG and no home is the disabled mode", got)
		}
	})
}

// TestWriter_CreatesAppendsAndOmitEmpty pins the JSONL writer: the first
// Report lazily creates the directory (0700) and the file (0600 — the
// consent surface is private by default), one line is exactly one JSON
// object plus \n whose fields round-trip, the omitempty shape drops the
// fields an outcome does not carry, and the second Report APPENDS
// (O_APPEND) with the order preserved.
func TestWriter_CreatesAppendsAndOmitEmpty(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "goswitch", "conversions.log")

	w := report.New(path)
	w.Report(doneRecord())

	dirInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatalf("stat dir: %v", err)
	}
	if got := dirInfo.Mode().Perm(); got != 0o700 {
		t.Errorf("dir perms = %o, want 700", got)
	}
	fileInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat file: %v", err)
	}
	if got := fileInfo.Mode().Perm(); got != 0o600 {
		t.Errorf("file perms = %o, want 600 (the consent surface is private by default)", got)
	}

	lines := readLines(t, path)
	if len(lines) != 1 {
		t.Fatalf("lines after the first Report = %d, want 1", len(lines))
	}
	assertLineShape(t, lines[0], doneRecord())

	// The second record APPENDS — two lines, order preserved.
	w.Report(skippedRecord())
	lines = readLines(t, path)
	if len(lines) != 2 {
		t.Fatalf("lines after the second Report = %d, want 2 (O_APPEND, never a rewrite)", len(lines))
	}
	assertLineShape(t, lines[0], doneRecord())
	assertLineShape(t, lines[1], skippedRecord())

	// The skipped line's omitempty shape: ts/outcome/reason only — no
	// before/after/level/dir/app/latency_ms keys at all.
	for _, absent := range []string{`"before"`, `"after"`, `"level"`, `"dir"`, `"app"`, `"latency_ms"`} {
		if strings.Contains(lines[1], absent) {
			t.Errorf("skipped line %q carries %s — the omitempty discipline leaks an absent field", lines[1], absent)
		}
	}
}

// TestWriter_FailureWarnsNoPanic pins the failure discipline: an
// uncreatable path (under a regular file — MkdirAll is impossible) warns
// loudly, never panics, and a subsequent call with a valid path is alive.
func TestWriter_FailureWarnsNoPanic(t *testing.T) {
	buf := captureLogs(t)
	base := t.TempDir()
	blocker := filepath.Join(base, "blocker")
	if err := os.WriteFile(blocker, []byte("a regular file\n"), 0o600); err != nil {
		t.Fatalf("write blocker file: %v", err)
	}
	w := report.New(filepath.Join(blocker, "sub", "conversions.log"))

	noPanic(t, func() { w.Report(doneRecord()) })
	if !strings.Contains(buf.String(), `"msg":"conversion report write failed"`) {
		t.Errorf("WARN record missing after the failed write; log:\n%s", buf.String())
	}

	// A subsequent call with a valid path is alive — the writer never
	// wedges the surface.
	ok := report.New(filepath.Join(base, "ok", "conversions.log"))
	noPanic(t, func() { ok.Report(doneRecord()) })
	lines := readLines(t, filepath.Join(base, "ok", "conversions.log"))
	if len(lines) != 1 {
		t.Fatalf("lines in the valid writer's file = %d, want 1", len(lines))
	}
}

// TestWriter_EmptyPathDisabled pins the disabled mode: an empty path (the
// unresolvable-environment ResolvePath result) warns «conversion report
// disabled», writes nothing and never panics.
func TestWriter_EmptyPathDisabled(t *testing.T) {
	buf := captureLogs(t)

	w := report.New("")
	noPanic(t, func() { w.Report(doneRecord()) })

	logged := buf.String()
	if !strings.Contains(logged, `"msg":"conversion report disabled"`) {
		t.Errorf("disabled WARN missing; log:\n%s", logged)
	}
	if strings.Contains(logged, `"msg":"conversion report write failed"`) {
		t.Errorf("write-failed WARN after a disabled-path call; log:\n%s", logged)
	}
}

// readLines reads the file and splits it into non-empty lines — the JSONL
// shape check (one object per line, \n-terminated).
func readLines(t *testing.T, path string) []string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	raw := string(data)
	if !strings.HasSuffix(raw, "\n") {
		t.Fatalf("file %q does not end with \\n — the JSONL shape is one object plus newline", raw)
	}
	raw = strings.TrimSuffix(raw, "\n")

	return strings.Split(raw, "\n")
}

// assertLineShape unmarshals one JSONL line back into a Record and
// compares the carried fields — the round-trip contract.
func assertLineShape(t *testing.T, line string, want report.Record) {
	t.Helper()

	var got report.Record
	if err := json.Unmarshal([]byte(line), &got); err != nil {
		t.Fatalf("unmarshal line %q: %v", line, err)
	}
	if !got.TS.Equal(want.TS) {
		t.Errorf("line ts = %v, want %v", got.TS, want.TS)
	}
	if got.Outcome != want.Outcome || got.Reason != want.Reason ||
		got.Level != want.Level || got.Dir != want.Dir || got.App != want.App ||
		got.LatencyMS != want.LatencyMS || got.Before != want.Before || got.After != want.After {
		t.Errorf("line fields = %+v, want %+v", got, want)
	}
}

// noPanic runs fn and fails the test if it panics — the loud-no-panic
// discipline of the writer's failure paths.
func noPanic(t *testing.T, fn func()) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Report panicked: %v", r)
		}
	}()
	fn()
}
