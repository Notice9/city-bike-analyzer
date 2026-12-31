package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLIModesAndPartialFailure(t *testing.T) {
	dir := t.TempDir()
	prevWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer func() { _ = os.Chdir(prevWD) }()

	fixedNow := time.Date(2026, 12, 31, 12, 0, 0, 0, time.FixedZone("EET", 2*3600))
	genCalls := 0
	d := deps{
		generate: func(count int, subject string, hasSeed bool, seed int64) ([]int, error) {
			genCalls++
			return []int{0, 5, 10, 5, 30}, nil
		},
		now: func() time.Time { return fixedNow },
	}

	var out, errBuf bytes.Buffer
	code := run([]string{"analyze", "--count", "5", "--subject", "Вінниця", "--save", "dataset.json", "--report", "online.html"}, &out, &errBuf, d)
	if code != exitOK {
		t.Fatalf("online save+report failed: code=%d stderr=%s", code, errBuf.String())
	}
	if genCalls != 1 {
		t.Fatalf("expected 1 generator call, got %d", genCalls)
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{"analyze", "--mode", "offline", "--report", "offline.html"}, &out, &errBuf, d)
	if code != exitOK {
		t.Fatalf("offline default input failed: code=%d stderr=%s", code, errBuf.String())
	}
	if genCalls != 1 {
		t.Fatalf("offline mode must not call generator, got %d total calls", genCalls)
	}

	badHTML := filepath.Join(dir, "missing-dir", "out.html")
	out.Reset()
	errBuf.Reset()
	code = run([]string{"analyze", "--count", "5", "--subject", "Вінниця", "--save", "saved-ok.json", "--report", badHTML}, &out, &errBuf, d)
	if code != exitDataErr {
		t.Fatalf("expected exit 1 on partial failure, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "saved-ok.json") {
		t.Fatalf("expected stderr to mention created JSON file, got: %s", errBuf.String())
	}
	if _, statErr := os.Stat(filepath.Join(dir, "saved-ok.json")); statErr != nil {
		t.Fatalf("expected saved-ok.json to exist: %v", statErr)
	}
}

func TestCLIUsageRejections(t *testing.T) {
	d := deps{
		generate: func(count int, subject string, hasSeed bool, seed int64) ([]int, error) {
			return []int{1, 2, 3, 4, 5}, nil
		},
		now: time.Now,
	}
	cases := [][]string{
		{"analyze", "--mode", "offline", "--count", "5"},
		{"analyze", "--mode", "offline", "--subject", "Вінниця"},
		{"analyze", "--mode", "offline", "--seed", "42"},
		{"analyze", "--mode", "offline", "--save", "a.json"},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Вінниця", "--input", "a.json"},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Вінниця", "--save", ""},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Вінниця", "--save", "same", "--report", "same"},
		{"analyze", "--mode", "unknown", "--count", "5", "--subject", "Вінниця"},
	}

	for _, args := range cases {
		var out, errBuf bytes.Buffer
		if code := run(args, &out, &errBuf, d); code != exitUsageErr {
			t.Fatalf("args %v: expected exit 2, got %d (stderr=%s)", args, code, errBuf.String())
		}
	}
}
