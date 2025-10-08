package main

import (
	"reflect"
	"testing"
)

func TestBitfieldBoolsToBytes(t *testing.T) {
	input := []bool{true, false, true, false, false, false, false, false, false, false, false, false, false, false, true}
	bytes := bitfieldBoolsToBytes(input)
	expected := []byte{0b10100000, 0b00000010}
	t.Log(bytes, expected)
	if !reflect.DeepEqual(bytes, expected) {
		t.FailNow()
	}
}

func TestBitfieldBytesToBools(t *testing.T) {
	input := []byte{0b10100000, 0b00000010}
	expected := []bool{true, false, true, false, false, false, false, false, false, false, false, false, false, false, true}
	bools := bitfieldBytesToBools(input, 15)
	t.Log(bools, expected)
	if !reflect.DeepEqual(bools, expected) {
		t.FailNow()
	}
}
