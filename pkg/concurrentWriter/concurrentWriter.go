// Package concurrentWriter provides a concurrent fan-out stream dispatcher.
//
// It allows incoming byte streams written via an io.Writer interface to be duplicated
// and processed simultaneously by multiple asynchronous consumers (WriterRunner instances)
// via io.Pipe, as well as written synchronously to zero or more direct io.Writer targets.
package concurrentWriter

import (
	"io"
	"sync"

	"emperror.dev/errors"
)

// WriterRunner represents an asynchronous stream processor that reads data from an io.Pipe.
//
// Implementations of WriterRunner are executed concurrently in dedicated goroutines by ConcurrentWriter.
// The runner must read from the provided reader until io.EOF (or an error) is encountered, and must
// signal completion on the done channel once execution finishes.
type WriterRunner interface {
	// Do executes the runner's processing logic on the provided reader.
	// When finished (either successfully or upon error), the runner must send a boolean signal
	// to the done channel (e.g. done <- true) to notify ConcurrentWriter that processing is complete.
	Do(reader io.Reader, done chan bool)

	// GetName returns an identifier for the runner, primarily used for logging and error reporting.
	GetName() string
}

// runnerPipe encapsulates an active WriterRunner along with its dedicated pipe and completion channel.
type runnerPipe struct {
	runner WriterRunner
	reader *io.PipeReader
	writer *io.PipeWriter
	done   chan bool
}

// ConcurrentWriter distributes incoming byte streams concurrently across multiple WriterRunner instances
// and direct io.Writer destinations using an underlying io.MultiWriter.
//
// Thread-safety:
// ConcurrentWriter protects its internal state (error collection and open status) with a mutex.
// Multiple calls to Write or concurrent calls to Close/setError are safe from data races.
type ConcurrentWriter struct {
	mu      sync.Mutex
	errors  []error
	multi   io.Writer
	pipes   []runnerPipe
	open    bool
	runners []WriterRunner
}

// NewConcurrentWriter initializes and starts a new ConcurrentWriter.
//
// It creates an io.Pipe for each provided WriterRunner, launches background goroutines to execute
// each runner's Do method, and sets up an io.MultiWriter combining all pipe writers with any additional
// direct io.Writer destinations.
func NewConcurrentWriter(runners []WriterRunner, writers ...io.Writer) *ConcurrentWriter {
	c := &ConcurrentWriter{
		open:    true,
		runners: runners,
		pipes:   make([]runnerPipe, 0, len(runners)),
	}
	c.start(writers...)
	return c
}

// start sets up the pipes, background worker goroutines for each runner, and initializes the io.MultiWriter.
func (c *ConcurrentWriter) start(writers ...io.Writer) {
	pipeWriters := make([]io.Writer, 0, len(c.runners)+len(writers))
	// Direct writers receive writes synchronously without extra pipe/goroutine overhead
	pipeWriters = append(pipeWriters, writers...)

	for _, runner := range c.runners {
		pr, pw := io.Pipe()
		done := make(chan bool, 1)

		rp := runnerPipe{
			runner: runner,
			reader: pr,
			writer: pw,
			done:   done,
		}
		c.pipes = append(c.pipes, rp)
		pipeWriters = append(pipeWriters, pw)

		go func(r WriterRunner, pr *io.PipeReader, doneCh chan bool) {
			defer func() {
				// Recover from potential panics in runner implementations to prevent deadlocks on Close()
				if rec := recover(); rec != nil {
					err := errors.Errorf("runner '%s' panicked: %v", r.GetName(), rec)
					c.setError(err)
					_ = pr.CloseWithError(err)
					select {
					case doneCh <- false:
					default:
					}
				}
				_ = pr.Close()
			}()
			r.Do(pr, doneCh)
		}(runner, pr, done)
	}

	c.multi = io.MultiWriter(pipeWriters...)
}

// setError appends an error to the internal error collection in a thread-safe manner.
func (c *ConcurrentWriter) setError(err error) {
	if err == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.errors = append(c.errors, err)
}

// Write writes the byte slice p to all attached direct writers and runner pipes simultaneously.
// Implements the io.Writer interface.
func (c *ConcurrentWriter) Write(p []byte) (n int, err error) {
	return c.multi.Write(p)
}

// Close closes all pipe writers to signal EOF to the running readers, waits for all runner goroutines
// to complete, and returns any aggregated errors.
//
// Note: Close does not close direct writers passed via NewConcurrentWriter.
// Calling Close on an already-closed ConcurrentWriter returns an error.
// Implements the io.Closer interface.
func (c *ConcurrentWriter) Close() error {
	c.mu.Lock()
	if !c.open {
		c.mu.Unlock()
		return errors.New("writer already closed")
	}
	c.open = false
	c.mu.Unlock()

	// 1. Close all pipe writers so readers receive io.EOF and terminate naturally
	for _, rp := range c.pipes {
		if err := rp.writer.Close(); err != nil {
			c.setError(errors.Wrapf(err, "error closing pipe for '%s'", rp.runner.GetName()))
		}
	}

	// 2. Wait for all runners to signal completion
	for _, rp := range c.pipes {
		<-rp.done
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	return errors.Combine(c.errors...)
}

// GetRunners returns the slice of WriterRunner instances managed by this ConcurrentWriter.
func (c *ConcurrentWriter) GetRunners() []WriterRunner {
	return c.runners
}

var (
	_ io.WriteCloser = (*ConcurrentWriter)(nil)
)
