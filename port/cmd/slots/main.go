// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

// Command slots renders one scenario file to a single JSON line.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/pietroschiona/unofficial-calcom-slots-go/port/slots"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: slots <scenario.json>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	in, now, err := slots.ReadScenario(raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	out, err := slots.GetSlots(in, now)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	encoded, err := json.Marshal(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Stdout.Write(append(encoded, '\n'))
}
