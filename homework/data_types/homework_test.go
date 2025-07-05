package main

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
)

const (
	BYTE_SIZE = 8
)

type Uint interface {
	~uint16 | ~uint32 | ~uint64
}

func ToLittleEndian[T Uint](number T) T {
	size := unsafe.Sizeof(number)
	var result T
	// fmt.Println("number: ", strconv.FormatUint(uint64(number), 16))
	for i := 0; i < int(size); i++ {
		// fmt.Println("i: ", i, "size-1-i: ", size-1-uintptr(i),
		// 	"value: ", strconv.FormatUint(uint64(number>>(8*(size-1-uintptr(i)))), 16),
		// 	"shift to: ", BYTE_SIZE*uintptr(i))
		result |= ((number >> (BYTE_SIZE * (size - 1 - uintptr(i)))) & 0xFF) << (BYTE_SIZE * uintptr(i))
		// fmt.Println("current result: ", strconv.FormatUint(uint64(result), 16))
	}
	return result
}

func TestConversionUint16(t *testing.T) {
	tests := map[string]struct {
		number uint16
		result uint16
	}{
		"test case #1": {number: 0x0000, result: 0x0000},
		"test case #2": {number: 0xFFFF, result: 0xFFFF},
		"test case #3": {number: 0x00FF, result: 0xFF00},
		"test case #4": {number: 0xFF00, result: 0x00FF},
		"test case #5": {number: 0x0102, result: 0x0201},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			result := ToLittleEndian(test.number)
			assert.Equal(t, test.result, result)
		})
	}
}

func TestConversionUint32(t *testing.T) {
	tests := map[string]struct {
		number uint32
		result uint32
	}{
		"test case #1": {number: 0x00000000, result: 0x00000000},
		"test case #2": {number: 0xFFFFFFFF, result: 0xFFFFFFFF},
		"test case #3": {number: 0x00FF00FF, result: 0xFF00FF00},
		"test case #4": {number: 0x0000FFFF, result: 0xFFFF0000},
		"test case #5": {number: 0x01020304, result: 0x04030201},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			result := ToLittleEndian(test.number)
			assert.Equal(t, test.result, result)
		})
	}
}

func TestConversionUint64(t *testing.T) {
	tests := map[string]struct {
		number uint64
		result uint64
	}{
		"test case #1": {number: 0x0000000000000000, result: 0x0000000000000000},
		"test case #2": {number: 0xFFFFFFFFFFFFFFFF, result: 0xFFFFFFFFFFFFFFFF},
		"test case #3": {number: 0x00FF00FF00000000, result: 0x00000000FF00FF00},
		"test case #4": {number: 0x0000FFFFFFFF0000, result: 0x0000FFFFFFFF0000},
		"test case #5": {number: 0x0102030405060708, result: 0x0807060504030201},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			result := ToLittleEndian(test.number)
			assert.Equal(t, test.result, result)
		})
	}
}
