// The numbers of flags and variables, read as the command line has always read them.

package main

import (
	"math"
	"strconv"
	"strings"
)

// parseInt reads an optional '-' and decimal digits; no '+', no spaces.
func parseInt(s string) (int, bool) {
	if strings.HasPrefix(s, "+") {
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	return int(n), err == nil
}

// parseFloat reads a number as C's strtod does, all of s and no leading space; ok only for a finite one.
func parseFloat(s string) (float64, bool) {
	// Go also allows underscores, and asks a hexadecimal number for its exponent.
	if strings.Contains(s, "_") {
		return 0, false
	}
	digits := strings.TrimLeft(s, "+-")
	if len(digits) > 1 && (digits[:2] == "0x" || digits[:2] == "0X") && !strings.ContainsAny(digits, "pP") {
		s += "p0"
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil && !math.IsInf(n, 0) && !math.IsNaN(n)
}
