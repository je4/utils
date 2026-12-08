package concurrentWriter

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// mockRunner is a test helper implementing WriterRunner.
// It captures all streamed bytes into a buffer and can optionally simulate a panic.
type mockRunner struct {
	name   string
	buf    bytes.Buffer
	panics bool
}

// Do reads all incoming data into the internal buffer or panics if configured to do so.
// It ensures completion is signaled on the done channel in all non-panicking cases.
func (m *mockRunner) Do(reader io.Reader, done chan bool) {
	defer func() {
		done <- true
	}()
	if m.panics {
		panic("intentional panic in runner")
	}
	_, _ = io.Copy(&m.buf, reader)
}

// GetName returns the configured identifier name of the mock runner.
func (m *mockRunner) GetName() string {
	return m.name
}

// TestConcurrentWriter_Basic validates the fundamental multiplexing behavior of ConcurrentWriter:
// 1. Data written via Write is broadcast identically to multiple asynchronous runners and direct io.Writers.
// 2. The returned byte count from Write matches the input length.
// 3. Close gracefully flushes data, closes pipe writers, waits for all runners, and returns nil error.
// 4. Repeated calls to Close return an error indicating the writer is already closed.
func TestConcurrentWriter_Basic(t *testing.T) {
	runner1 := &mockRunner{name: "runner1"}
	runner2 := &mockRunner{name: "runner2"}
	var directBuf bytes.Buffer

	cw := NewConcurrentWriter([]WriterRunner{runner1, runner2}, &directBuf)

	testData := []byte("Hello, Concurrent World!")
	n, err := cw.Write(testData)
	if err != nil {
		t.Fatalf("unexpected write error: %v", err)
	}
	if n != len(testData) {
		t.Fatalf("expected written bytes %d, got %d", len(testData), n)
	}

	if err := cw.Close(); err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}

	// Verify all asynchronous runners and direct buffers received the exact same data
	if runner1.buf.String() != string(testData) {
		t.Errorf("runner1 buffer mismatch: expected '%s', got '%s'", string(testData), runner1.buf.String())
	}
	if runner2.buf.String() != string(testData) {
		t.Errorf("runner2 buffer mismatch: expected '%s', got '%s'", string(testData), runner2.buf.String())
	}
	if directBuf.String() != string(testData) {
		t.Errorf("directBuf mismatch: expected '%s', got '%s'", string(testData), directBuf.String())
	}

	// Verify that calling Close a second time returns an error
	if err := cw.Close(); err == nil {
		t.Error("expected error on closing already closed writer, got nil")
	}
}

// TestConcurrentWriter_DuplicateRunnerNames verifies that registering multiple runners with
// identical names works seamlessly without pipe collisions, data loss, or deadlocks.
func TestConcurrentWriter_DuplicateRunnerNames(t *testing.T) {
	runner1 := &mockRunner{name: "same_name"}
	runner2 := &mockRunner{name: "same_name"}

	cw := NewConcurrentWriter([]WriterRunner{runner1, runner2})

	testData := []byte("Testing duplicate names")
	if _, err := cw.Write(testData); err != nil {
		t.Fatalf("write error: %v", err)
	}
	if err := cw.Close(); err != nil {
		t.Fatalf("close error: %v", err)
	}

	if runner1.buf.String() != string(testData) {
		t.Errorf("runner1 buffer mismatch: got '%s'", runner1.buf.String())
	}
	if runner2.buf.String() != string(testData) {
		t.Errorf("runner2 buffer mismatch: got '%s'", runner2.buf.String())
	}
}

// TestConcurrentWriter_PanicRecovery ensures that if a runner panics during execution:
// 1. The panic is intercepted by the recovery handler without crashing the application.
// 2. The panic is converted into an error and reported by Close().
// 3. Close() finishes without hanging or deadlocking.
func TestConcurrentWriter_PanicRecovery(t *testing.T) {
	normalRunner := &mockRunner{name: "normal"}
	panicRunner := &mockRunner{name: "panicky", panics: true}

	cw := NewConcurrentWriter([]WriterRunner{normalRunner, panicRunner})

	_, _ = cw.Write([]byte("Data before panic"))
	err := cw.Close()

	if err == nil {
		t.Fatal("expected error due to panic, got nil")
	}
	if !strings.Contains(err.Error(), "panicked") {
		t.Errorf("expected error message to contain 'panicked', got: %v", err)
	}
}

// TestGenericCopyRunner validates the GenericCopyRunner component:
// 1. Checks getter methods (GetName, GetError).
// 2. Confirms streaming data from ConcurrentWriter into a destination buffer via io.Copy.
func TestGenericCopyRunner(t *testing.T) {
	var dest bytes.Buffer
	runner := NewGenericCopyRunner(&dest, "test_copy")

	if runner.GetName() != "test_copy" {
		t.Errorf("expected name 'test_copy', got '%s'", runner.GetName())
	}

	cw := NewConcurrentWriter([]WriterRunner{runner})
	data := []byte("Generic copy content")
	if _, err := cw.Write(data); err != nil {
		t.Fatalf("write error: %v", err)
	}
	if err := cw.Close(); err != nil {
		t.Fatalf("close error: %v", err)
	}

	if dest.String() != string(data) {
		t.Errorf("expected '%s', got '%s'", string(data), dest.String())
	}
	if runner.GetError() != nil {
		t.Errorf("unexpected runner error: %v", runner.GetError())
	}
}
