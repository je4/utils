package checksum

import "io"

// NullWriter is an io.Writer that discards all bytes written to it, similar to io.Discard.
type NullWriter struct{}

// NewNullWriter creates and returns a new NullWriter.
func NewNullWriter() *NullWriter {
	return &NullWriter{}
}

// Write discards the provided byte slice and reports that all bytes were written successfully.
func (w *NullWriter) Write(b []byte) (int, error) {
	return len(b), nil
}

// WriteString discards the provided string and reports that all bytes were written successfully.
func (w *NullWriter) WriteString(s string) (int, error) {
	return len(s), nil
}

// ReadFrom reads from r until EOF or error and discards the data.
func (w *NullWriter) ReadFrom(r io.Reader) (int64, error) {
	return io.Copy(io.Discard, r)
}

var (
	_ io.Writer       = (*NullWriter)(nil)
	_ io.StringWriter = (*NullWriter)(nil)
	_ io.ReaderFrom   = (*NullWriter)(nil)
)
