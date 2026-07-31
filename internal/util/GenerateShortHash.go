package util

import (
	"crypto/sha256"
	"encoding/hex"
)

func GenerateShortHash(input string, length int) string {
	hasher := sha256.New()
	hasher.Write([]byte(input))
	hashBytes := hasher.Sum(nil)

	// 16진수 문자열로 변환 (예: "a3f5b2...")
	hashString := hex.EncodeToString(hashBytes)

	// 원하는 길이만큼 자름 (보통 5~8자리만 써도 충분함)
	if length > len(hashString) {
		length = len(hashString)
	}
	return hashString[:length]
}
