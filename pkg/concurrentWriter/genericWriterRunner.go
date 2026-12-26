package concurrentWriter

import (
	"io"

	"emperror.dev/errors"
)

// GenericCopyRunner is a standard WriterRunner implementation that streams data from the input reader
// directly into a destination io.Writer using io.Copy.
type GenericCopyRunner struct {
	writer io.Writer
	name   string
	err    error
}

// NewGenericCopyRunner constructs a new GenericCopyRunner with the specified target writer and descriptive name.
func NewGenericCopyRunner(writer io.Writer, name string) *GenericCopyRunner {
	return &GenericCopyRunner{
		writer: writer,
		name:   name,
	}
}

// Do reads all bytes from the provided reader and copies them to the destination writer.
// Once io.EOF or an error occurs, it records any copy error and signals completion on the done channel.
func (w *GenericCopyRunner) Do(reader io.Reader, done chan bool) {
	// Always signal completion so ConcurrentWriter does not block on Close()
	defer func() {
		done <- true
	}()

	if _, err := io.Copy(w.writer, reader); err != nil {
		w.err = errors.Wrapf(err, "%s cannot copy", w.name)
	}
}

// GetError returns any error encountered during the copy operation in Do.
func (w *GenericCopyRunner) GetError() error {
	return w.err
}

// GetName returns the identifier name assigned to this runner.
func (w *GenericCopyRunner) GetName() string {
	return w.name
}

var (
	_ WriterRunner = (*GenericCopyRunner)(nil)
)
