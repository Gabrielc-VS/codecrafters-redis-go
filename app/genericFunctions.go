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

type Queue[T any] struct {
	items []T
}

func (q *Queue[T]) Enqueue(item T) {
	q.items = append(q.items, item)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}

	item := q.items[0]
	q.items = q.items[1:]

	return item, true
}

func (q *Queue[T]) isEmpty() bool {
	return len(q.items) == 0
}
