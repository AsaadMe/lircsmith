package lircd

import "testing"

func TestDecodeBurstSharp(t *testing.T) {
	r := Remote{
		Name: "sharp",
		Attributes: []HeaderAttr{
			{Key: "bits", Value: "15"},
			{Key: "one", Value: "253 1862"},
			{Key: "zero", Value: "253 807"},
		},
	}

	// 0x406E in 15-bit binary: 100 0000 0110 1110
	bits := "100000001101110"
	var lines []string
	for _, b := range bits {
		lines = append(lines, "pulse 250")
		if b == '1' {
			lines = append(lines, "space 1860")
		} else {
			lines = append(lines, "space 810")
		}
	}
	// trailing ptrail pulse
	lines = append(lines, "pulse 250")

	got, err := DecodeBurst(r, lines)
	if err != nil {
		t.Fatalf("DecodeBurst failed: %v", err)
	}
	if got != "0x406E" {
		t.Fatalf("got %q, want 0x406E", got)
	}
}
