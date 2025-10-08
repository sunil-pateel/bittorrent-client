package main

func boolToInt(b bool) uint8 {
	if b {
		return 1
	} else {
		return 0
	}
}

func bitfieldBoolsToBytes(bits []bool) []byte {
	result := make([]byte, (len(bits)+7)/8)
	for i, b := range bits {
		result[i/8] |= boolToInt(b) << (7 - (i % 8))
	}
	return result
}

func bitfieldBytesToBools(bytes []byte, numBits int) []bool {
	var result []bool
	for _, b := range bytes {
		for j := range 8 {
			result = append(result, (b&uint8(1<<(7-j))) != 0)
		}
	}
	return result[:numBits]
}
