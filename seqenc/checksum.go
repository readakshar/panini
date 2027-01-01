package seqenc

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// Sha256Bytes is the FIPS 180-4 SHA-256 of bytes.
func Sha256Bytes(bytes []byte) [32]byte { return sha256.Sum256(bytes) }

// VerifySha256 checks bytes against 64 lowercase hex digits.
func VerifySha256(bytes []byte, expected string) error {
	if len(expected) != 64 {
		return errors.New("seqenc: SHA-256 must be 64 lowercase hex digits")
	}
	hash := Sha256Bytes(bytes)
	if hex.EncodeToString(hash[:]) != expected {
		return errors.New("seqenc: SHA-256 mismatch")
	}
	return nil
}
