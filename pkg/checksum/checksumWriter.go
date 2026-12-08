package checksum

import (
	"io"
	"sync"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/concurrentWriter"
)

// ChecksumWriter wraps concurrentWriter.ConcurrentWriter to calculate multiple cryptographic
// digests concurrently while passing through the byte stream to zero or more target io.Writer instances.
//
// Thread-safety:
// ChecksumWriter is safe for concurrent writes once initialized. Close must be called to ensure
// all background digest calculations finish before reading results via GetChecksums.
type ChecksumWriter struct {
	mu     sync.Mutex
	writer *concurrentWriter.ConcurrentWriter
	closed bool
}

// NewChecksumWriter initializes a new ChecksumWriter configured to compute all specified
// checksum algorithms in parallel background goroutines while simultaneously copying data
// to any provided direct writers.
func NewChecksumWriter(checksums []DigestAlgorithm, writers ...io.Writer) (*ChecksumWriter, error) {
	runners := make([]concurrentWriter.WriterRunner, 0, len(checksums))
	// De-duplicate requested algorithms to avoid redundant computation
	seen := make(map[DigestAlgorithm]struct{}, len(checksums))

	for _, alg := range checksums {
		if _, ok := seen[alg]; ok {
			continue
		}
		seen[alg] = struct{}{}

		runner, err := NewWriterRunnerChecksum(alg)
		if err != nil {
			return nil, errors.Wrapf(err, "cannot create checksum runner for '%s'", alg)
		}
		runners = append(runners, runner)
	}

	writer := concurrentWriter.NewConcurrentWriter(runners, writers...)
	return &ChecksumWriter{
		writer: writer,
	}, nil
}

// Write writes byte slice p to all attached checksum runners and direct writers concurrently.
// It implements the io.Writer interface.
func (c *ChecksumWriter) Write(p []byte) (n int, err error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return 0, ErrWriterClosed
	}
	c.mu.Unlock()
	return c.writer.Write(p)
}

// Close closes the underlying concurrent writer, signals EOF to all background runners,
// waits for all runners to finish computing their digests, and returns any aggregated errors.
// It implements the io.Closer interface.
func (c *ChecksumWriter) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	if err := c.writer.Close(); err != nil {
		return errors.Wrap(err, "cannot close concurrent writer")
	}
	return nil
}

// GetChecksums returns a map of computed digest hex strings keyed by DigestAlgorithm.
// For accurate results, Close() should be called prior to calling GetChecksums().
func (c *ChecksumWriter) GetChecksums() (map[DigestAlgorithm]string, error) {
	runners := c.writer.GetRunners()
	result := make(map[DigestAlgorithm]string, len(runners))

	for _, runner := range runners {
		r, ok := runner.(*WriterRunnerChecksum)
		if !ok {
			continue
		}
		digest, err := r.GetDigest()
		if err != nil {
			return nil, errors.Wrapf(err, "cannot get digest from '%s'", r.GetAlgorithm())
		}
		result[r.GetAlgorithm()] = digest
	}
	return result, nil
}

var (
	_ io.WriteCloser = (*ChecksumWriter)(nil)
)
