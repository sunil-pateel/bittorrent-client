package main

import (
	"bytes"
	"crypto/sha1"
)

func HashByteArray(infoValue []byte) []byte {
	hashValue := sha1.New()
	var buffer *bytes.Buffer = bytes.NewBuffer(infoValue)
	buffer.WriteTo(hashValue)
	return hashValue.Sum(nil)
}
