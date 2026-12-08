# ConcurrentWriter (`pkg/concurrentWriter`)

`concurrentWriter` is a Go package that provides a high-throughput, concurrent fan-out stream dispatcher. It allows an incoming stream written to an `io.Writer` to be duplicated and processed in parallel across multiple background consumers (`WriterRunner` instances) via asynchronous pipes, as well as passed directly to synchronous `io.Writer` sinks.

---

## Table of Contents

- [Overview](#overview)
- [Architecture & Data Flow](#architecture--data-flow)
- [Lifecycle & Sequence](#lifecycle--sequence)
- [Error Handling & Panic Resilience](#error-handling--panic-resilience)
- [API Reference](#api-reference)
  - [`ConcurrentWriter`](#concurrentwriter)
  - [`WriterRunner`](#writerrunner)
  - [`GenericCopyRunner`](#genericcopyrunner)
- [Usage Examples](#usage-examples)
  - [Example 1: Streaming Checksum Calculation](#example-1-streaming-checksum-calculation)
  - [Example 2: Custom `WriterRunner`](#example-2-custom-writerrunner)
  - [Example 3: Generic Copy Runner](#example-3-generic-copy-runner)
- [Testing & Verification](#testing--verification)
- [Concurrency & Best Practices](#concurrency--best-practices)

---

## Overview

In stream-heavy applications (e.g., file ingestion, archiving, encrypted data pipelines), you frequently need to perform multiple operations simultaneously on the exact same data stream — for example:
- Calculating multiple cryptographic hashes (MD5, SHA-256, SHA-512) simultaneously.
- Encrypting or compressing data.
- Writing to a primary target file or network socket.
- Updating metrics or logging progress.

Instead of writing to temporary files or reading the stream multiple times, `ConcurrentWriter` fans out incoming byte slices concurrently using Go's `io.Pipe()` and `io.MultiWriter`.

---

## Architecture & Data Flow

```mermaid
flowchart TD
    subgraph Caller Application
        Input[Input Stream / Producer] -->|Write p| CW[ConcurrentWriter]
    end

    subgraph Multiplexing
        CW --> MW[io.MultiWriter]
    end

    subgraph Direct Synchronous Sinks
        MW -->|Direct Write| DW1[Direct Writer 1 e.g. stdout]
        MW -->|Direct Write| DW2[Direct Writer 2 e.g. Target File]
    end

    subgraph Asynchronous Runner Pipes
        MW -->|Pipe Write| PW1[PipeWriter 1]
        MW -->|Pipe Write| PW2[PipeWriter 2]
        MW -->|Pipe Write| PWN[PipeWriter N]
        
        PW1 -.->|io.Pipe| PR1[PipeReader 1]
        PW2 -.->|io.Pipe| PR2[PipeReader 2]
        PWN -.->|io.Pipe| PRN[PipeReader N]
    end

    subgraph Background Goroutines
        PR1 --> R1[WriterRunner 1 e.g. SHA-256]
        PR2 --> R2[WriterRunner 2 e.g. MD5]
        PRN --> RN[WriterRunner N e.g. Custom Analyzer]
    end
```

### Key Components

1. **`ConcurrentWriter`**: The central coordinator implementing `io.WriteCloser`.
2. **Direct Writers (`io.Writer`)**: Synchronous outputs attached directly to the `io.MultiWriter`. They incur minimal overhead with zero intermediate goroutines or pipes.
3. **`WriterRunner`**: An asynchronous consumer interface. For each runner, `ConcurrentWriter` constructs an `io.Pipe` pair (`*io.PipeReader`, `*io.PipeWriter`) and executes the runner in a dedicated goroutine.

---

## Lifecycle & Sequence

The following sequence illustrates the lifecycle from initialization to streaming and closing:

```mermaid
sequenceDiagram
    autonumber
    actor Producer as Producer / Caller
    participant CW as ConcurrentWriter
    participant MW as io.MultiWriter
    participant DW as Direct io.Writer(s)
    participant Pipe as io.Pipe(s)
    participant Goroutine as Runner Goroutines

    Producer->>CW: NewConcurrentWriter(runners, writers...)
    activate CW
    loop For each WriterRunner
        CW->>Pipe: io.Pipe()
        CW->>Goroutine: go runner.Do(pr, done)
    end
    CW->>MW: io.MultiWriter(writers..., pipeWriters...)
    CW-->>Producer: *ConcurrentWriter instance
    deactivate CW

    loop Streaming Data
        Producer->>CW: Write(chunk)
        activate CW
        CW->>MW: Write(chunk)
        activate MW
        MW->>DW: Write(chunk)
        MW->>Pipe: Write(chunk)
        deactivate MW
        Pipe-->>Goroutine: Reads chunk from PipeReader
        CW-->>Producer: (n, err)
        deactivate CW
    end

    Producer->>CW: Close()
    activate CW
    CW->>Pipe: Close all PipeWriters
    Note over Pipe,Goroutine: Readers receive io.EOF
    Goroutine->>Goroutine: runner.Do() completes
    Goroutine->>CW: done <- true
    CW->>CW: Wait for all runners (<-done)
    CW-->>Producer: Combined errors (or nil)
    deactivate CW
```

---

## Error Handling & Panic Resilience

`ConcurrentWriter` guarantees that runner errors or panics do not freeze or deadlock the application.

```mermaid
flowchart TD
    Start[Runner Goroutine Started] --> Execute[r.Do pr, doneCh]
    
    Execute -->|Normal Stream End / EOF| FinishOk[Defer Handler]
    Execute -->|Runner Encounters Error| RecordErr[Runner records error / returns] --> FinishOk
    Execute -->|Runner Panics| PanicCatch[recover caught in defer]
    
    PanicCatch --> BuildErr[Create error: runner panicked]
    PanicCatch --> SetErr[c.setError err]
    PanicCatch --> PipeErr[pr.CloseWithError err]
    PanicCatch --> NonBlockDone[doneCh <- false]
    
    FinishOk --> ClosePR[pr.Close]
    FinishOk --> UnblockClose[done <- true unblocks Close]
    NonBlockDone --> UnblockClose
    
    UnblockClose --> CWClose[ConcurrentWriter.Close collects all errors]
```

### Guarantees

- **Panic Safety**: If a runner panics, the defer block recovers, records the panic as an error, terminates the pipe reader with `pr.CloseWithError(...)`, and signals the `done` channel.
- **No Deadlock on Close**: All `PipeWriter` ends are closed first upon calling `Close()`, guaranteeing that all readers receive `io.EOF`.
- **Thread-Safe Error Aggregation**: Internal errors are gathered behind a `sync.Mutex` and combined via `emperror.dev/errors.Combine`.

---

## API Reference

### `ConcurrentWriter`

```go
type ConcurrentWriter struct { /* unexported fields */ }
```

#### Functions & Methods

- `func NewConcurrentWriter(runners []WriterRunner, writers ...io.Writer) *ConcurrentWriter`  
  Creates and starts a new `ConcurrentWriter` multiplexing across the provided runners and direct writers.

- `func (c *ConcurrentWriter) Write(p []byte) (n int, err error)`  
  Implements `io.Writer`. Writes bytes to all direct writers and runner pipes simultaneously.

- `func (c *ConcurrentWriter) Close() error`  
  Implements `io.Closer`. Closes all pipe writers, waits for all runner goroutines to finish, and returns combined errors. Direct writers are *not* closed.

- `func (c *ConcurrentWriter) GetRunners() []WriterRunner`  
  Returns the slice of registered `WriterRunner` instances.

---

### `WriterRunner`

```go
type WriterRunner interface {
    Do(reader io.Reader, done chan bool)
    GetName() string
}
```

- **`Do(reader io.Reader, done chan bool)`**: Called inside a dedicated background goroutine. The implementation must read from `reader` until `io.EOF` and send a signal (`done <- true`) when finished.
- **`GetName() string`**: Returns a unique or descriptive name for identification and error diagnostics.

---

### `GenericCopyRunner`

A standard helper implementing `WriterRunner` that streams bytes from the pipe into an underlying `io.Writer`.

```go
func NewGenericCopyRunner(writer io.Writer, name string) *GenericCopyRunner
func (w *GenericCopyRunner) Do(reader io.Reader, done chan bool)
func (w *GenericCopyRunner) GetError() error
func (w *GenericCopyRunner) GetName() string
```

---

## Usage Examples

### Example 1: Streaming Checksum Calculation

Multiplex an input stream to compute SHA-256 and MD5 hashes simultaneously while writing directly to a destination file:

```go
package main

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"

	"github.com/je4/utils/v2/pkg/concurrentWriter"
)

type HashRunner struct {
	name   string
	hasher io.Writer
	sumFn  func() []byte
	digest string
	err    error
}

func NewSHA256Runner() *HashRunner {
	h := sha256.New()
	return &HashRunner{
		name:   "sha256",
		hasher: h,
		sumFn:  func() []byte { return h.Sum(nil) },
	}
}

func (h *HashRunner) Do(reader io.Reader, done chan bool) {
	defer func() { done <- true }()
	if _, err := io.Copy(h.hasher, reader); err != nil {
		h.err = err
		return
	}
	h.digest = hex.EncodeToString(h.sumFn())
}

func (h *HashRunner) GetName() string { return h.name }

func main() {
	shaRunner := NewSHA256Runner()
	destFile, _ := os.Create("output.dat")
	defer destFile.Close()

	// Direct writer: destFile, Background runner: shaRunner
	cw := concurrentWriter.NewConcurrentWriter(
		[]concurrentWriter.WriterRunner{shaRunner},
		destFile,
	)

	// Stream data through ConcurrentWriter
	cw.Write([]byte("Stream content to process concurrently"))
	cw.Close()

	fmt.Printf("SHA256 Digest: %s\n", shaRunner.digest)
}
```

---

### Example 2: Custom `WriterRunner`

Implementing a custom line counting runner:

```go
package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/je4/utils/v2/pkg/concurrentWriter"
)

type LineCountRunner struct {
	Count int
}

func (l *LineCountRunner) Do(reader io.Reader, done chan bool) {
	defer func() { done <- true }()
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		l.Count++
	}
}

func (l *LineCountRunner) GetName() string {
	return "LineCountRunner"
}

func main() {
	counter := &LineCountRunner{}
	cw := concurrentWriter.NewConcurrentWriter([]concurrentWriter.WriterRunner{counter})

	input := "Line 1\nLine 2\nLine 3\n"
	io.Copy(cw, strings.NewReader(input))
	cw.Close()

	fmt.Printf("Total lines processed: %d\n", counter.Count) // Outputs: 3
}
```

---

### Example 3: Generic Copy Runner

Using `GenericCopyRunner` to duplicate output to multiple buffers or writers:

```go
package main

import (
	"bytes"
	"fmt"

	"github.com/je4/utils/v2/pkg/concurrentWriter"
)

func main() {
	var buf1, buf2 bytes.Buffer

	r1 := concurrentWriter.NewGenericCopyRunner(&buf1, "buffer-1")
	r2 := concurrentWriter.NewGenericCopyRunner(&buf2, "buffer-2")

	cw := concurrentWriter.NewConcurrentWriter([]concurrentWriter.WriterRunner{r1, r2})
	cw.Write([]byte("Hello to all buffers!"))
	_ = cw.Close()

	fmt.Println("Buf 1:", buf1.String())
	fmt.Println("Buf 2:", buf2.String())
}
```

---

## Testing & Verification

The package includes a comprehensive test suite in `concurrentWriter_test.go` covering edge cases, failure scenarios, and core streaming functionality:

- **`TestConcurrentWriter_Basic`**: Validates end-to-end fan-out across multiple concurrent runners and direct `io.Writer` targets, confirming total byte counts, exact payload matching, clean termination, and rejection of multiple `Close()` calls.
- **`TestConcurrentWriter_DuplicateRunnerNames`**: Verifies that runners sharing identical names operate independently without pipe clashes or map key collisions.
- **`TestConcurrentWriter_PanicRecovery`**: Ensures panics originating inside runner goroutines are safely intercepted, converted into errors, and returned by `Close()` without deadlocking the process.
- **`TestGenericCopyRunner`**: Tests the generic stream copier implementation, verifying byte integrity and error reporting.

To execute the test suite:

```bash
go test -v ./pkg/concurrentWriter/...
```

---

## Concurrency & Best Practices

1. **Backpressure**:
   - `io.Pipe` is synchronous and unbuffered in Go. A write to an `io.PipeWriter` blocks until the corresponding `io.PipeReader` reads the data.
   - All runners should process data in streaming fashion (e.g., using `io.Copy`, `bufio.Scanner`, or fixed-size read buffers) to avoid holding up the writer.
2. **Always Signal `done` in Runner**:
   - Every `WriterRunner.Do` method should include `defer func() { done <- true }()` at the very beginning to prevent `Close()` from blocking.
3. **Closing Lifecycle**:
   - Always call `Close()` on `ConcurrentWriter` when writing is finished. This flushes EOF to all pipes and waits for background goroutines to cleanly finish their work.
