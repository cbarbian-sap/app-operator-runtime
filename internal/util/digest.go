package util

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func Sha256hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func CalculateDigest(values ...any) string {
	// note: this Must() is ok because the input values are expected to be JSON values
	return Sha256hex(Must(json.Marshal(values)))
}
