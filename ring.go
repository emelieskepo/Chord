package main

import (
	"crypto/sha1"
	"math/big"
)

const m = 160 // Keysize in bits, from the paper's notation

var two = big.NewInt(2)
var hashMod = new(big.Int).Exp(two, big.NewInt(m), nil)

// hashString returns the SHA-1 hash of the input as a big integer.
func hashString(input string) *big.Int {
	hasher := sha1.New()
	hasher.Write([]byte(input))
	return new(big.Int).SetBytes(hasher.Sum(nil))
}

// jump returns the identifier that finger table entry fingerEntry
// (1-indexed) should point at: (id + 2^(fingerEntry-1)) mod 2^m.
func jump(id *big.Int, fingerEntry int) *big.Int {
	fingerEntryMinus1 := big.NewInt(int64(fingerEntry) - 1)
	jump := new(big.Int).Exp(two, fingerEntryMinus1, nil)
	sum := new(big.Int).Add(id, jump)

	return new(big.Int).Mod(sum, hashMod)
}

// between reports whether value lies on the ring between start and end.
// If inclusive is true it tests (start, end], otherwise (start, end).
func between(value, start, end *big.Int, inclusive bool) bool {
	if end.Cmp(start) > 0 {
		return (start.Cmp(value) < 0 && value.Cmp(end) < 0) ||
			(inclusive && value.Cmp(end) == 0)
	} else {
		return start.Cmp(value) < 0 ||
			value.Cmp(end) < 0 ||
			(inclusive && value.Cmp(end) == 0)
	}
}
