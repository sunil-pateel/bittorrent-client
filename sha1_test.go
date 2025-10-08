package main

import (
	"fmt"
	"testing"
)

func TestSha1Hash(t *testing.T) {
	hash := HashByteArray([]byte("hello"))
	value := fmt.Sprintf("%x", hash)
	if value != "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d" {
		t.FailNow()
	}
}
