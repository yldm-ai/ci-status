package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestHexColorRefusesColorsWithoutChannels(t *testing.T) {
	for in, want := range map[string]core.Color{
		"#1F6FEB":      core.RGB(0x1F6FEB),
		"nonsense":     gMuted,
		"currentColor": gMuted,
	} {
		if got := hexColor(in); got != want {
			t.Errorf("hexColor(%q) = %#x, want %#x", in, uint64(got), uint64(want))
		}
	}
}
