// Package checksum provides concurrent and stream-oriented cryptographic digest calculation utilities.
//
// It supports calculating multiple hash digests simultaneously over a single stream
// using concurrent goroutines, direct hashing helpers, extensible algorithm registration,
// and text marshalling support for configuration integration.
package checksum

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding"
	"fmt"
	"hash"
	"slices"
	"strings"
	"sync"

	"emperror.dev/errors"
	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/blake2s"
	"golang.org/x/crypto/sha3"
)

// DigestAlgorithm represents a named cryptographic or structural digest algorithm.
type DigestAlgorithm string

// String returns the string representation of the DigestAlgorithm.
func (d DigestAlgorithm) String() string {
	return string(d)
}

// IsValid reports whether the digest algorithm is registered and available.
func (d DigestAlgorithm) IsValid() bool {
	return HashExists(d)
}

// MarshalText implements encoding.TextMarshaler for DigestAlgorithm.
func (d DigestAlgorithm) MarshalText() ([]byte, error) {
	return []byte(d), nil
}

// UnmarshalText implements encoding.TextUnmarshaler for DigestAlgorithm.
// Matching is case-insensitive for developer ergonomics.
func (d *DigestAlgorithm) UnmarshalText(text []byte) error {
	normalized := DigestAlgorithm(strings.ToLower(strings.TrimSpace(string(text))))
	if !HashExists(normalized) {
		return errors.Wrapf(ErrUnknownAlgorithm, "invalid digest '%s'", string(text))
	}
	*d = normalized
	return nil
}

// Standard supported digest algorithm identifiers.
const (
	DigestMD5        DigestAlgorithm = "md5"
	DigestSHA1       DigestAlgorithm = "sha1"
	DigestSHA224     DigestAlgorithm = "sha224"
	DigestSHA256     DigestAlgorithm = "sha256"
	DigestSHA384     DigestAlgorithm = "sha384"
	DigestSHA512     DigestAlgorithm = "sha512"
	DigestSHA512_224 DigestAlgorithm = "sha512-224"
	DigestSHA512_256 DigestAlgorithm = "sha512-256"
	DigestSHA3_224   DigestAlgorithm = "sha3-224"
	DigestSHA3_256   DigestAlgorithm = "sha3-256"
	DigestSHA3_384   DigestAlgorithm = "sha3-384"
	DigestSHA3_512   DigestAlgorithm = "sha3-512"
	DigestShake128   DigestAlgorithm = "shake128"
	DigestShake256   DigestAlgorithm = "shake256"
	DigestBlake2b160 DigestAlgorithm = "blake2b-160"
	DigestBlake2b256 DigestAlgorithm = "blake2b-256"
	DigestBlake2b384 DigestAlgorithm = "blake2b-384"
	DigestBlake2b512 DigestAlgorithm = "blake2b-512"
	DigestBlake2s256 DigestAlgorithm = "blake2s-256"
	DigestSize       DigestAlgorithm = "size"
)

var (
	// ErrUnknownAlgorithm indicates that a requested digest algorithm is not registered.
	ErrUnknownAlgorithm = errors.New("unknown checksum algorithm")

	// ErrWriterClosed indicates that a write operation was attempted on a closed ChecksumWriter.
	ErrWriterClosed = errors.New("checksum writer is closed")

	// ErrWriterNotClosed indicates that digests were queried before closing the ChecksumWriter.
	// Intentionally kept.
	// noinspection GoUnusedGlobalVariable
	ErrWriterNotClosed = errors.New("checksum writer is not closed yet")

	// ErrChecksumMismatch indicates that a calculated checksum does not match the expected value.
	// Intentionally kept.
	// noinspection GoUnusedGlobalVariable
	ErrChecksumMismatch = errors.New("checksum mismatch")
)

var (
	hashMu   sync.RWMutex
	hashFunc = map[DigestAlgorithm]func() hash.Hash{
		DigestMD5:        md5.New,
		DigestSHA1:       sha1.New,
		DigestSHA224:     sha256.New224,
		DigestSHA256:     sha256.New,
		DigestSHA384:     sha512.New384,
		DigestSHA512:     sha512.New,
		DigestSHA512_224: sha512.New512_224,
		DigestSHA512_256: sha512.New512_256,
		DigestSHA3_224:   sha3.New224,
		DigestSHA3_256:   sha3.New256,
		DigestSHA3_384:   sha3.New384,
		DigestSHA3_512:   sha3.New512,
		DigestShake128: func() hash.Hash {
			return sha3.NewShake128()
		},
		DigestShake256: func() hash.Hash {
			return sha3.NewShake256()
		},
		DigestBlake2b160: func() hash.Hash {
			h, err := blake2b.New(20, nil)
			if err != nil {
				panic(err)
			}
			return h
		},
		DigestBlake2b256: func() hash.Hash {
			h, err := blake2b.New256(nil)
			if err != nil {
				panic(err)
			}
			return h
		},
		DigestBlake2b384: func() hash.Hash {
			h, err := blake2b.New384(nil)
			if err != nil {
				panic(err)
			}
			return h
		},
		DigestBlake2b512: func() hash.Hash {
			h, err := blake2b.New512(nil)
			if err != nil {
				panic(err)
			}
			return h
		},
		DigestBlake2s256: func() hash.Hash {
			h, err := blake2s.New256(nil)
			if err != nil {
				panic(err)
			}
			return h
		},
		DigestSize: NewSizeHash,
	}

	// DigestNames contains the list of all registered digest algorithm names.
	// Note: Use AvailableAlgorithms() for a sorted copy.
	DigestNames = getDigestNames()
)

func getDigestNames() []DigestAlgorithm {
	hashMu.RLock()
	defer hashMu.RUnlock()
	names := make([]DigestAlgorithm, 0, len(hashFunc))
	for k := range hashFunc {
		names = append(names, k)
	}
	slices.Sort(names)
	return names
}

// AvailableAlgorithms returns a sorted list of all currently registered DigestAlgorithms.
func AvailableAlgorithms() []DigestAlgorithm {
	return getDigestNames()
}

// RegisterAlgorithm registers or overrides a hash factory for the specified DigestAlgorithm.
// Registration is thread-safe.
func RegisterAlgorithm(alg DigestAlgorithm, factory func() hash.Hash) {
	if factory == nil {
		panic("checksum: factory cannot be nil")
	}
	hashMu.Lock()
	defer hashMu.Unlock()
	hashFunc[alg] = factory
	DigestNames = make([]DigestAlgorithm, 0, len(hashFunc))
	for k := range hashFunc {
		DigestNames = append(DigestNames, k)
	}
	slices.Sort(DigestNames)
}

// HashExists reports whether a hash algorithm with the given identifier is registered.
func HashExists(csType DigestAlgorithm) bool {
	hashMu.RLock()
	defer hashMu.RUnlock()
	_, ok := hashFunc[csType]
	return ok
}

// GetHash returns a new initialized hash.Hash instance for the given DigestAlgorithm.
// Returns ErrUnknownAlgorithm if the algorithm is not registered.
func GetHash(csType DigestAlgorithm) (hash.Hash, error) {
	hashMu.RLock()
	f, ok := hashFunc[csType]
	hashMu.RUnlock()
	if !ok {
		return nil, errors.Wrapf(ErrUnknownAlgorithm, "unknown checksum '%s'", csType)
	}
	return f(), nil
}

// Ensure interfaces are satisfied.
var (
	_ fmt.Stringer             = DigestAlgorithm("")
	_ encoding.TextMarshaler   = DigestAlgorithm("")
	_ encoding.TextUnmarshaler = (*DigestAlgorithm)(nil)
)
