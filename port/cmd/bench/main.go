// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

// Command bench measures the in-process cost of computing slots for every
// scenario in a corpus. The loop is timed, so process start-up is excluded.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/pietroschiona/unofficial-calcom-slots-go/port/slots"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: bench <corpus-dir|scenario.json> <repeat>")
		os.Exit(2)
	}
	var repeat int
	if _, err := fmt.Sscanf(os.Args[2], "%d", &repeat); err != nil || repeat < 1 {
		fmt.Fprintln(os.Stderr, "repeat must be a positive integer")
		os.Exit(2)
	}

	files := []string{os.Args[1]}
	if info, err := os.Stat(os.Args[1]); err == nil && info.IsDir() {
		files, err = filepath.Glob(filepath.Join(os.Args[1], "*.json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		sort.Strings(files)
		if len(files) == 0 {
			fmt.Fprintln(os.Stderr, "no corpus files")
			os.Exit(2)
		}
	}

	type job struct {
		in  slots.Input
		now time.Time
	}
	var jobs []job
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		in, now, err := slots.ReadScenario(raw)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			os.Exit(2)
		}
		jobs = append(jobs, job{in: in, now: now})
	}

	checksum := 0
	start := time.Now()
	for round := 0; round < repeat; round++ {
		for _, j := range jobs {
			out, err := slots.GetSlots(j.in, j.now)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			checksum += len(out)
		}
	}
	elapsed := time.Since(start)

	payload := map[string]any{
		"impl":     "go-unofficial-calcom-slots",
		"requests": len(jobs),
		"repeat":   repeat,
		"loop_ns":  elapsed.Nanoseconds(),
		"checksum": checksum,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
