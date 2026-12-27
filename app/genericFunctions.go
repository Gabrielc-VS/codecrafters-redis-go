package main

import (
	"crypto/rand"
	"encoding/hex"
)

func generateRandomHex(length int) string {
	bytes := make([]byte, length/2)
	rand.Read(bytes) //can return error but never does
	return hex.EncodeToString(bytes)
}

func stringToAnyArray(stringArray []string) []any {
	output := make([]any, len(stringArray))
	for i, value := range stringArray {
		output[i] = value
	}

	return output
}
