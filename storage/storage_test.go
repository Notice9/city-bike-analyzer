package storage

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Notice9/city-bike-analyzer/analyzer"
)

func fixedTime() time.Time {
	return time.Date(2026, 12, 31, 10, 0, 0, 0, time.FixedZone("EET", 2*3600))
}

func TestMarshalDecodeRoundTrip(t *testing.T) {
	ds, err := NewDataset("Вінниця", []int{10, 0, 10, 25, 30}, fixedTime(), true, 0)
	if err != nil {
		t.Fatalf("NewDataset error: %v", err)
	}
	raw, err := MarshalDataset(ds)
	if err != nil {
		t.Fatalf("MarshalDataset error: %v", err)
	}
	got, err := DecodeDataset(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("DecodeDataset error: %v", err)
	}
	if got.Seed == nil || *got.Seed != 0 {
		t.Fatalf("expected seed 0, got %v", got.Seed)
	}
	if !reflect.DeepEqual(got.Values, ds.Values) {
		t.Fatalf("values mismatch: want %v, got %v", ds.Values, got.Values)
	}
	if !got.CollectedAt.Equal(ds.CollectedAt) {
		t.Fatalf("time mismatch: want %v, got %v", ds.CollectedAt, got.CollectedAt)
	}

	dsNoSeed, err := NewDataset("Київ", []int{1, 2, 3, 4, 5}, fixedTime(), false, 0)
	if err != nil {
		t.Fatalf("NewDataset no seed error: %v", err)
	}
	rawNoSeed, err := MarshalDataset(dsNoSeed)
	if err != nil {
		t.Fatalf("MarshalDataset no seed error: %v", err)
	}
	if bytes.Contains(rawNoSeed, []byte(`"seed"`)) {
		t.Fatalf("seed should be omitted when absent")
	}
	gotNoSeed, err := DecodeDataset(bytes.NewReader(rawNoSeed))
	if err != nil {
		t.Fatalf("DecodeDataset no seed error: %v", err)
	}
	if gotNoSeed.Seed != nil {
		t.Fatalf("expected nil seed, got %v", *gotNoSeed.Seed)
	}
}

func TestMarshalAverageReport(t *testing.T) {
	raw, err := MarshalAverageReport("Вінниця", 1.4, analyzer.AverageComparison{
		BelowAverage: 3,
		EqualAverage: 0,
		AboveAverage: 2,
	})
	if err != nil {
		t.Fatalf("MarshalAverageReport error: %v", err)
	}
	var got AverageReport
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if got.City != "Вінниця" || got.Average != 1.4 || got.BelowAverage != 3 || got.EqualAverage != 0 || got.AboveAverage != 2 {
		t.Fatalf("unexpected report: %+v", got)
	}
}

func TestDecodeDatasetCountBoundaries(t *testing.T) {
	makeJSON := func(n int) string {
		vals := make([]string, n)
		for i := range vals {
			vals[i] = "5"
		}
		return `{"schema_version":1,"variant":12,"subject":"Вінниця","unit":"велосипеди","source":"generator","collected_at":"2026-12-31T10:00:00+02:00","values":[` + strings.Join(vals, ",") + `]}`
	}

	for _, ok := range []int{5, 100} {
		if _, err := DecodeDataset(strings.NewReader(makeJSON(ok))); err != nil {
			t.Fatalf("expected count %d to be accepted, got error: %v", ok, err)
		}
	}
	for _, bad := range []int{4, 101} {
		if _, err := DecodeDataset(strings.NewReader(makeJSON(bad))); err == nil {
			t.Fatalf("expected count %d to be rejected", bad)
		}
	}
}

func TestDecodeDatasetRejections(t *testing.T) {
	validBase := `{"schema_version":1,"variant":12,"subject":"Вінниця","unit":"велосипеди","source":"generator","collected_at":"2026-12-31T10:00:00+02:00","count":5,"values":[1,2,3,4,5]}`
	cases := []struct {
		name string
		body string
	}{
		{name: "empty", body: "   \n"},
		{name: "broken json", body: "{bad"},
		{name: "unknown field", body: strings.Replace(validBase, `"count":5,`, `"count":5,"extra":1,`, 1)},
		{name: "second document", body: validBase + ` {}`},
		{name: "wrong schema", body: strings.Replace(validBase, `"schema_version":1`, `"schema_version":2`, 1)},
		{name: "wrong variant", body: strings.Replace(validBase, `"variant":12`, `"variant":13`, 1)},
		{name: "wrong source", body: strings.Replace(validBase, `"generator"`, `"manual"`, 1)},
		{name: "bad time", body: strings.Replace(validBase, `"2026-12-31T10:00:00+02:00"`, `"2026-12-31 10:00:00"`, 1)},
		{name: "count mismatch", body: strings.Replace(validBase, `"count":5`, `"count":6`, 1)},
		{name: "value out of range", body: strings.Replace(validBase, `[1,2,3,4,5]`, `[1,2,3,4,81]`, 1)},
		{name: "null value", body: strings.Replace(validBase, `[1,2,3,4,5]`, `[1,null,3,4,5]`, 1)},
		{name: "exceeds limit", body: strings.Repeat(" ", MaxFileSize+1) + validBase},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeDataset(strings.NewReader(tc.body)); err == nil {
				t.Fatalf("expected error for case %q", tc.name)
			}
		})
	}
}

func TestFileSafety(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "exists.json")
	original := []byte("original-content")
	if err := os.WriteFile(existing, original, 0o644); err != nil {
		t.Fatalf("setup write error: %v", err)
	}
	if err := WriteFileExclusive(existing, []byte("new-content")); err == nil {
		t.Fatalf("expected overwrite to fail")
	}
	got, err := os.ReadFile(existing)
	if err != nil {
		t.Fatalf("read back error: %v", err)
	}
	if !bytes.Equal(got, original) {
		t.Fatalf("existing file was modified: %q", string(got))
	}

	missingParent := filepath.Join(dir, "no-such-dir", "out.json")
	if err := WriteFileExclusive(missingParent, []byte("{}")); err == nil {
		t.Fatalf("expected missing parent directory error")
	}

	if _, err := ReadDatasetFile(dir); err == nil {
		t.Fatalf("expected error when reading directory")
	}
	if _, err := ReadDatasetFile(filepath.Join(dir, "absent.json")); err == nil {
		t.Fatalf("expected error when reading missing file")
	}
}
