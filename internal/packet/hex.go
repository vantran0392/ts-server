package packet

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// BytesToHexString converts a byte slice to a hex string (e.g. {0xF4, 0x44} → "F444").
// Equivalent to Class5.smethod_3.
func BytesToHexString(data []byte) string {
	return hex.EncodeToString(data)
}

// HexStringToBytes converts a hex string to a byte slice (e.g. "F444" → {0xF4, 0x44}).
// Equivalent to Class5.smethod_4.
func HexStringToBytes(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("packet: hex string has odd length: %d", len(s))
	}
	return hex.DecodeString(s)
}

// HexStringToBytesMust converts a hex string to bytes, panicking on error.
// Used for hardcoded test values and known-good packets.
func HexStringToBytesMust(s string) []byte {
	b, err := HexStringToBytes(s)
	if err != nil {
		panic(err)
	}
	return b
}

// ReadUint16LE reads a little-endian uint16 from the first 2 bytes of data.
// Equivalent to Class5.smethod_9.
func ReadUint16LE(data []byte) uint16 {
	if len(data) < 2 {
		return 0
	}
	return uint16(data[1])<<8 | uint16(data[0])
}

// ReadUint32LE reads a little-endian uint32 from the first 4 bytes of data.
// Equivalent to Class5.smethod_10.
func ReadUint32LE(data []byte) uint32 {
	if len(data) < 4 {
		return 0
	}
	return uint32(data[3])<<24 | uint32(data[2])<<16 | uint32(data[1])<<8 | uint32(data[0])
}

// WriteUint16LE converts an int to a 2-byte little-endian hex string.
// Equivalent to Class5.smethod_11.
// Example: 36 → "0024" (0x0024) → swap bytes → "2400"
func WriteUint16LE(v int) string {
	// Convert to 4 hex chars, then swap the two byte pairs
	s := fmt.Sprintf("%04X", v)
	return s[2:] + s[:2]
}

// WriteUint32LE converts an int to a 4-byte little-endian hex string.
// Equivalent to Class5.smethod_12.
// Example: 1 → "00000001" → swap bytes → "01000000"
func WriteUint32LE(v int) string {
	s := fmt.Sprintf("%08X", v)
	return s[6:] + s[4:6] + s[2:4] + s[:2]
}

// StringToHexUTF16 converts a string to hex matching C# Strings.AscW(char).ToString("X2").
// For ASCII (<0x100) outputs 2 chars, for BMP (<0x10000) outputs 4 chars.
func StringToHexUTF16(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if r < 0x100 {
			sb.WriteString(fmt.Sprintf("%02X", int(r)))
		} else {
			sb.WriteString(fmt.Sprintf("%04X", int(r)))
		}
	}
	return sb.String()
}

// HexToInt parses a hex string as an integer, handling 2-byte (uint16) and 4-byte (uint32) length.
// Equivalent to Class5.smethod_14.
func HexToInt(s string) int {
	b, err := HexStringToBytes(s)
	if err != nil {
		return 0
	}
	switch len(b) {
	case 2:
		return int(ReadUint16LE(b))
	case 4:
		return int(ReadUint32LE(b))
	default:
		// Fallback: parse as big-endian hex
		v, _ := strconv.ParseInt(s, 16, 64)
		return int(v)
	}
}

// BuildPlayerAppearanceSelf builds a F444 03 player appearance packet (SELF).
// Format: sex(1) + ghost(1) + god(1) + mapId(2) + ...
// Length base: 33, Constant: "0000000005"
func BuildPlayerAppearanceSelf(id, sex, ghost, god, mapID, mapX, mapY, gocnhin, hair int, color string, equipCount int, equipText string, reborn, job int, name string) string {
	nameHex := StringToHexUTF16(name)
	if len(color) < 16 {
		color = color + strings.Repeat("0", 16-len(color))
	} else if len(color) > 16 {
		color = color[:16]
	}
	// Base bytes: op(1) + id(4) + s/g/g(3) + map(6) + gocnhin(1) + hair(2) + color(8) + count(1) + pad(5) + reborn/job(2) = 33 bytes.
	totalLen := 33 + len(equipText)/2 + len(nameHex)/2
	return "F444" + WriteUint16LE(totalLen) + "03" + WriteUint32LE(id) +
		fmt.Sprintf("%02X%02X%02X", sex, ghost, god) +
		WriteUint16LE(mapID) + WriteUint16LE(mapX) + WriteUint16LE(mapY) +
		fmt.Sprintf("%02X", gocnhin) +
		WriteUint16LE(hair) + color +
		fmt.Sprintf("%02X", equipCount) + equipText + "0000000005" +
		fmt.Sprintf("%02X%02X", reborn, job) +
		nameHex
}

// BuildPlayerAppearanceOther builds a F444 03/04 player appearance packet (for OTHER players).
// Format: sex(1) + thuoctinh(1) + lv(1) + ghost(1) + god(1) + mapId(2) + ...
// Length base: 36, Constant: "000000000006"
func BuildPlayerAppearanceOther(id, sex, thuoctinh, lv, ghost, god, mapID, mapX, mapY, gocnhin, hair int, color string, equipCount int, equipText string, reborn, job int, name, subOp string) string {
	nameHex := StringToHexUTF16(name)
	if len(color) < 16 {
		color = color + strings.Repeat("0", 16-len(color))
	} else if len(color) > 16 {
		color = color[:16]
	}
	// Base bytes: subOp(1) + id(4) + s/t/l/g/g(5) + map(6) + gocnhin(1) + hair(2) + color(8) + count(1) + pad(6) + reborn/job(2) = 36 bytes.
	totalLen := 36 + len(equipText)/2 + len(nameHex)/2
	return "F444" + WriteUint16LE(totalLen) + subOp + WriteUint32LE(id) +
		fmt.Sprintf("%02X%02X%02X%02X%02X", sex, thuoctinh, lv, ghost, god) +
		WriteUint16LE(mapID) + WriteUint16LE(mapX) + WriteUint16LE(mapY) +
		fmt.Sprintf("%02X", gocnhin) +
		WriteUint16LE(hair) + color +
		fmt.Sprintf("%02X", equipCount) + equipText + "000000000006" +
		fmt.Sprintf("%02X%02X", reborn, job) +
		nameHex
}
