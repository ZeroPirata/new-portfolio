package models

import (
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"strings"
)

// spritePath turns an 8x8 one-bit sprite into an SVG path. The sprite is 16 hex
// digits, one byte per row, most significant bit on the left. Without a valid
// one, a symmetric figure is made from the name, so every project has an icon.
func spritePath(sprite, name string) string {
	rows, err := hex.DecodeString(sprite)
	if err != nil || len(rows) != 8 {
		rows = spriteFromName(name)
	}
	var path strings.Builder
	for y, row := range rows {
		for x := range 8 {
			if row&(0x80>>x) != 0 {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x, y)
			}
		}
	}
	return path.String()
}

func spriteFromName(name string) []byte {
	h := fnv.New32a()
	h.Write([]byte(name))
	bits := h.Sum32()
	rows := make([]byte, 8)
	for y := range rows {
		half := byte(bits>>(4*y)) & 0xF
		for x := range 4 {
			if half&(1<<x) != 0 {
				rows[y] |= 1<<x<<4 | 0x08>>x
			}
		}
	}
	return rows
}
