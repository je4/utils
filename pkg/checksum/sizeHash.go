package checksum

import (
	"hash"
	"strconv"
)

// sizeHash implements hash.Hash to track total byte count of a stream.
type sizeHash struct {
	size uint64
}

// NewSizeHash creates a new hash.Hash instance that counts the number of bytes written.
func NewSizeHash() hash.Hash {
	return &sizeHash{}
}

// Write increments the byte counter by the length of p.
func (s *sizeHash) Write(p []byte) (n int, err error) {
	n = len(p)
	s.size += uint64(n)
	return n, nil
}

// Sum appends the decimal string representation of the total byte count to b and returns the result.
func (s *sizeHash) Sum(b []byte) []byte {
	sizeStr := strconv.FormatInt(int64(s.size), 10)
	return append(b, []byte(sizeStr)...)
}

// Reset resets the byte counter to zero.
func (s *sizeHash) Reset() {
	s.size = 0
}

// Size returns the size in bytes (8 bytes for uint64 counter).
func (s *sizeHash) Size() int {
	return 8
}

// BlockSize returns the hash block size in bytes.
func (s *sizeHash) BlockSize() int {
	return 1
}

var (
	_ hash.Hash = (*sizeHash)(nil)
)
