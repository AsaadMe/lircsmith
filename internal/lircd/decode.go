package lircd

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type pulsePair struct {
	pulse int
	space int
}

// DecodeBurst decodes a slice of mode2 lines ("pulse N", "space N") into a hex
// button code using the remote's SPACE_ENC timing parameters.
func DecodeBurst(r Remote, lines []string) (string, error) {
	bits, err := r.attrInt("bits")
	if err != nil || bits <= 0 || bits > 64 {
		return "", fmt.Errorf("remote %q has unsupported bits count", r.Name)
	}

	_, oneSpace, err := r.attrPair("one")
	if err != nil {
		return "", fmt.Errorf("remote %q missing 'one' timing", r.Name)
	}
	_, zeroSpace, err := r.attrPair("zero")
	if err != nil {
		return "", fmt.Errorf("remote %q missing 'zero' timing", r.Name)
	}

	pairs := parsePulsePairs(lines)
	if len(pairs) < bits {
		return "", fmt.Errorf("too few pulses (%d) for %d-bit remote", len(pairs), bits)
	}

	// Skip optional header pulse/space if present at index 0.
	start := 0
	if hdrPulse, hdrSpace, err := r.attrPair("header"); err == nil && len(pairs) > bits {
		if near(pairs[0].pulse, hdrPulse) && near(pairs[0].space, hdrSpace) {
			start = 1
		}
	}

	// If pre_data_bits is configured, skip those leading bits.
	if preBits, err := r.attrInt("pre_data_bits"); err == nil && preBits > 0 {
		start += preBits
	}

	if len(pairs)-start < bits {
		return "", fmt.Errorf("not enough data pulses (%d) for %d bits", len(pairs)-start, bits)
	}

	mid := (oneSpace + zeroSpace) / 2
	var val uint64
	for i := 0; i < bits; i++ {
		sp := pairs[start+i].space
		val <<= 1
		if (oneSpace > zeroSpace && sp >= mid) || (oneSpace < zeroSpace && sp <= mid) {
			val |= 1
		}
	}

	hexDigits := (bits + 3) / 4
	return fmt.Sprintf("0x%0*X", hexDigits, val), nil
}

func parsePulsePairs(lines []string) []pulsePair {
	var pairs []pulsePair
	curPulse := -1
	for _, raw := range lines {
		fields := strings.Fields(raw)
		if len(fields) < 2 {
			continue
		}
		dur, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		switch fields[0] {
		case "pulse":
			curPulse = dur
		case "space":
			if curPulse >= 0 {
				pairs = append(pairs, pulsePair{pulse: curPulse, space: dur})
				curPulse = -1
			}
		}
	}
	return pairs
}

func near(actual, expected int) bool {
	if expected <= 0 {
		return false
	}
	diff := math.Abs(float64(actual - expected))
	return diff <= float64(expected)*0.45
}

func (r Remote) attrValue(key string) (string, bool) {
	for _, a := range r.Attributes {
		if strings.EqualFold(a.Key, key) {
			return a.Value, true
		}
	}
	return "", false
}

func (r Remote) attrInt(key string) (int, error) {
	v, ok := r.attrValue(key)
	if !ok {
		return 0, fmt.Errorf("missing %s", key)
	}
	fields := strings.Fields(v)
	return strconv.Atoi(fields[0])
}

func (r Remote) attrPair(key string) (int, int, error) {
	v, ok := r.attrValue(key)
	if !ok {
		return 0, 0, fmt.Errorf("missing %s", key)
	}
	fields := strings.Fields(v)
	if len(fields) < 2 {
		return 0, 0, fmt.Errorf("invalid pair for %s", key)
	}
	a, err1 := strconv.Atoi(fields[0])
	b, err2 := strconv.Atoi(fields[1])
	if err1 != nil || err2 != nil {
		return 0, 0, fmt.Errorf("invalid numbers for %s", key)
	}
	return a, b, nil
}
