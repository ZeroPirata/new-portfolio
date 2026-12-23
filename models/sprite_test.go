package models

import (
	"math/bits"
	"strings"
	"testing"
)

func TestSpritePath(t *testing.T) {
	if got, want := spritePath("8000000000000001", ""), "M0 0h1v1h-1zM7 7h1v1h-1z"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, bad := range []string{"", "zz", "FF"} {
		if !strings.HasPrefix(spritePath(bad, "Some project"), "M") {
			t.Errorf("sprite %q: no fallback icon", bad)
		}
	}
}

func TestSpriteFromNameIsSymmetric(t *testing.T) {
	for _, row := range spriteFromName("Some project") {
		if row != bits.Reverse8(row) {
			t.Errorf("row %08b is not symmetric", row)
		}
	}
}
