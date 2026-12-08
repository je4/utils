package checksum

import (
	"crypto/subtle"
	"encoding/hex"
	"io"
	"strings"

	"emperror.dev/errors"
)

// Copy reads from src until EOF and writes concurrently to all dst writers while
// computing the requested checksum digests in parallel.
// Returns a map of digest hex strings keyed by DigestAlgorithm.
func Copy(checksums []DigestAlgorithm, src io.Reader, dst ...io.Writer) (map[DigestAlgorithm]string, error) {
	cw, err := NewChecksumWriter(checksums, dst...)
	if err != nil {
		return nil, errors.Wrap(err, "cannot create ChecksumWriter")
	}
	if _, err := io.Copy(cw, src); err != nil {
		_ = cw.Close()
		return nil, errors.Wrap(err, "cannot copy stream to checksum writer")
	}
	if err := cw.Close(); err != nil {
		return nil, errors.Wrap(err, "error closing checksum writer")
	}
	return cw.GetChecksums()
}

// Checksum reads the entire stream from src and computes the hex digest for the given algorithm.
func Checksum(src io.Reader, checksum DigestAlgorithm) (string, error) {
	sink, err := GetHash(checksum)
	if err != nil {
		return "", errors.Wrapf(err, "invalid checksum type '%s'", checksum)
	}
	if _, err := io.Copy(sink, src); err != nil {
		return "", errors.Wrapf(err, "cannot compute checksum '%s'", checksum)
	}
	return hex.EncodeToString(sink.Sum(nil)), nil
}

// ChecksumBytes computes the hex digest for the given data slice and algorithm directly.
func ChecksumBytes(data []byte, checksum DigestAlgorithm) (string, error) {
	sink, err := GetHash(checksum)
	if err != nil {
		return "", errors.Wrapf(err, "invalid checksum type '%s'", checksum)
	}
	if _, err := sink.Write(data); err != nil {
		return "", errors.Wrapf(err, "cannot write to checksum '%s'", checksum)
	}
	return hex.EncodeToString(sink.Sum(nil)), nil
}

// ChecksumString computes the hex digest for the given string content and algorithm directly.
func ChecksumString(s string, checksum DigestAlgorithm) (string, error) {
	return ChecksumBytes([]byte(s), checksum)
}

// Verify computes the checksum of src and compares it with the expected hex digest
// using constant-time comparison to prevent timing attacks.
func Verify(src io.Reader, checksum DigestAlgorithm, expected string) (bool, error) {
	actual, err := Checksum(src, checksum)
	if err != nil {
		return false, err
	}
	expected = strings.TrimSpace(strings.ToLower(expected))
	actual = strings.ToLower(actual)
	match := subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) == 1
	return match, nil
}

// VerifyBytes computes the checksum of data and compares it with the expected hex digest
// using constant-time comparison.
func VerifyBytes(data []byte, checksum DigestAlgorithm, expected string) (bool, error) {
	actual, err := ChecksumBytes(data, checksum)
	if err != nil {
		return false, err
	}
	expected = strings.TrimSpace(strings.ToLower(expected))
	actual = strings.ToLower(actual)
	match := subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) == 1
	return match, nil
}
