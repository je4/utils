package checksum

import (
	"encoding/hex"
	"fmt"
	"io"
	"sync"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/concurrentWriter"
)

// WriterRunnerChecksum implements concurrentWriter.WriterRunner to compute a cryptographic
// checksum asynchronously over an io.Pipe byte stream.
type WriterRunnerChecksum struct {
	mu     sync.Mutex
	alg    DigestAlgorithm
	digest string
	errors []error
}

// NewWriterRunnerChecksum creates a new WriterRunnerChecksum for the given digest algorithm.
// Returns ErrUnknownAlgorithm if the algorithm is not registered in the package.
func NewWriterRunnerChecksum(alg DigestAlgorithm) (*WriterRunnerChecksum, error) {
	if !HashExists(alg) {
		return nil, errors.Wrapf(ErrUnknownAlgorithm, "unknown hash algorithm '%s'", alg)
	}
	return &WriterRunnerChecksum{
		alg: alg,
	}, nil
}

// setError records an error encountered during asynchronous stream processing.
func (w *WriterRunnerChecksum) setError(err error) {
	if err == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.errors = append(w.errors, err)
}

// Do reads the entire stream from reader into the hash sink and computes the final digest.
// It signals completion by sending true to the done channel once the stream is fully read or on error.
func (w *WriterRunnerChecksum) Do(reader io.Reader, done chan bool) {
	defer func() {
		done <- true
	}()

	sink, err := GetHash(w.alg)
	if err != nil {
		w.setError(errors.Wrapf(err, "invalid hash function '%s'", w.alg))
		_, _ = io.Copy(io.Discard, reader)
		return
	}

	if _, err := io.Copy(sink, reader); err != nil {
		w.setError(errors.Wrapf(err, "cannot compute checksum '%s'", w.alg))
		return
	}

	w.mu.Lock()
	w.digest = hex.EncodeToString(sink.Sum(nil))
	w.mu.Unlock()
}

// GetName returns an identifier string for this runner.
func (w *WriterRunnerChecksum) GetName() string {
	return fmt.Sprintf("WriterRunnerChecksum_%s", w.alg)
}

// GetAlgorithm returns the DigestAlgorithm configured for this runner.
func (w *WriterRunnerChecksum) GetAlgorithm() DigestAlgorithm {
	return w.alg
}

// GetDigest returns the computed hexadecimal digest string and any accumulated errors.
func (w *WriterRunnerChecksum) GetDigest() (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.digest, errors.Combine(w.errors...)
}

var (
	_ concurrentWriter.WriterRunner = (*WriterRunnerChecksum)(nil)
)
