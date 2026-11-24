// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package slots

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCorpusParity(t *testing.T) {
	corpus, err := filepath.Glob("../../testdata/corpus/*.json")
	if err != nil || len(corpus) == 0 {
		t.Fatalf("no corpus files: %v", err)
	}
	t.Logf("cases: %d", len(corpus))
	for _, path := range corpus {
		path := path
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			in, now, err := ReadScenario(raw)
			if err != nil {
				t.Fatal(err)
			}
			got, err := GetSlots(in, now)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			expected := filepath.Join("../../testdata/expected",
				strings.TrimSuffix(filepath.Base(path), ".json")+".out")
			want, err := os.ReadFile(expected)
			if err != nil {
				t.Fatal(err)
			}
			if string(encoded)+"\n" != string(want) {
				t.Fatalf("output mismatch\n got: %s\nwant: %s", encoded, want)
			}
		})
	}
}

func TestInvalidTimeZone(t *testing.T) {
	in := Input{
		TimeZone:    "Not/AZone",
		Frequency:   30,
		EventLength: 30,
		DateRanges:  []Range{{Start: time.Unix(0, 0), End: time.Unix(3600, 0)}},
	}
	if _, err := GetSlots(in, time.Unix(0, 0)); err == nil {
		t.Fatal("expected error for invalid time zone")
	}
}
