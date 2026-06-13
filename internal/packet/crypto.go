package packet

// XOREncode applies XOR encryption with key 0xAD.
// XOR is symmetric, so encode and decode are the same operation.
func XOREncode(data []byte) []byte {
	result := make([]byte, len(data))
	for i, b := range data {
		result[i] = b ^ 0xAD
	}
	return result
}

// XORDecode applies XOR decryption with key 0xAD.
// XOR is symmetric, so this is identical to XOREncode.
func XORDecode(data []byte) []byte {
	return XOREncode(data)
}
