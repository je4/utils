package checksum

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"hash"
	"hash/fnv"
	"io"
	"strings"
	"sync"
	"testing"

	"emperror.dev/errors"
)

// TestChecksumWriter verifies that ChecksumWriter concurrently computes multiple
// hashes across streams and simultaneously writes the exact data stream to destination writers.
func TestChecksumWriter(t *testing.T) {
	var directBuf bytes.Buffer
	input := []byte("Hello World!")

	w, err := NewChecksumWriter(
		[]DigestAlgorithm{DigestSHA512, DigestSHA256, DigestMD5},
		&directBuf,
	)
	if err != nil {
		t.Fatalf("failed to create ChecksumWriter: %v", err)
	}

	n, err := w.Write(input)
	if err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if n != len(input) {
		t.Fatalf("expected write count %d, got %d", len(input), n)
	}

	if err := w.Close(); err != nil {
		t.Fatalf("failed to close ChecksumWriter: %v", err)
	}

	// Verify direct passthrough output
	if !bytes.Equal(directBuf.Bytes(), input) {
		t.Fatalf("direct writer buffer mismatch: got %q, want %q", directBuf.String(), string(input))
	}

	// Verify calculated digests
	expected := map[DigestAlgorithm]string{
		DigestMD5:    "ed076287532e86365e841e92bfc50d8c",
		DigestSHA256: "7f83b1657ff1fc53b92dc18148a1d65dfc2d4b1fa3d677284addd200126d9069",
		DigestSHA512: "861844d6704e8573fec34d967e20bcfef3d424cf48be04e6dc08f2bd58c729743371015ead891cc3cf1c9d34b49264b510751b1ff9e537937bc46b5d6ff4ecc8",
	}

	css, err := w.GetChecksums()
	if err != nil {
		t.Fatalf("GetChecksums failed: %v", err)
	}

	for alg, want := range expected {
		got, ok := css[alg]
		if !ok {
			t.Errorf("missing checksum for %s", alg)
			continue
		}
		if got != want {
			t.Errorf("checksum mismatch for %s: got %s, want %s", alg, got, want)
		}
	}
}

// TestAllDigestAlgorithms validates all standard registered algorithms against known test vectors.
func TestAllDigestAlgorithms(t *testing.T) {
	input := "Hello World!"
	algorithms := AvailableAlgorithms()

	if len(algorithms) == 0 {
		t.Fatal("expected registered algorithms, got 0")
	}

	for _, alg := range algorithms {
		t.Run(string(alg), func(t *testing.T) {
			if !HashExists(alg) {
				t.Errorf("HashExists returned false for available algorithm %s", alg)
			}
			if !alg.IsValid() {
				t.Errorf("IsValid returned false for %s", alg)
			}

			// Test direct Checksum helper
			digest1, err := Checksum(strings.NewReader(input), alg)
			if err != nil {
				t.Fatalf("Checksum helper failed for %s: %v", alg, err)
			}
			if digest1 == "" {
				t.Fatalf("got empty digest for %s", alg)
			}

			// Test ChecksumBytes helper
			digest2, err := ChecksumBytes([]byte(input), alg)
			if err != nil {
				t.Fatalf("ChecksumBytes helper failed for %s: %v", alg, err)
			}
			if digest1 != digest2 {
				t.Fatalf("digest mismatch between stream and bytes for %s: %s vs %s", alg, digest1, digest2)
			}

			// Test ChecksumString helper
			digest3, err := ChecksumString(input, alg)
			if err != nil {
				t.Fatalf("ChecksumString helper failed for %s: %v", alg, err)
			}
			if digest1 != digest3 {
				t.Fatalf("digest mismatch between stream and string for %s: %s vs %s", alg, digest1, digest3)
			}

			// Test Verify helper
			ok, err := Verify(strings.NewReader(input), alg, digest1)
			if err != nil || !ok {
				t.Fatalf("Verify failed for %s: ok=%v, err=%v", alg, ok, err)
			}

			// Test VerifyBytes helper
			ok, err = VerifyBytes([]byte(input), alg, digest1)
			if err != nil || !ok {
				t.Fatalf("VerifyBytes failed for %s: ok=%v, err=%v", alg, ok, err)
			}

			// Test Verify failure with incorrect digest
			ok, err = Verify(strings.NewReader(input), alg, "0000000000000000")
			if err != nil {
				t.Fatalf("Verify error on mismatch for %s: %v", alg, err)
			}
			if ok {
				t.Fatalf("Verify should have failed for wrong digest on %s", alg)
			}
		})
	}
}

// TestKnownTestVectors tests precise expected hex values for standard cryptographic digests.
func TestKnownTestVectors(t *testing.T) {
	testVectors := []struct {
		alg      DigestAlgorithm
		input    string
		expected string
	}{
		{DigestMD5, "Hello World!", "ed076287532e86365e841e92bfc50d8c"},
		{DigestSHA1, "Hello World!", "2ef7bde608ce5404e97d5f042f95f89f1c232871"},
		{DigestSHA224, "Hello World!", "4575bb4ec129df6380cedde6d71217fe0536f8ffc4e18bca530a7a1b"},
		{DigestSHA256, "Hello World!", "7f83b1657ff1fc53b92dc18148a1d65dfc2d4b1fa3d677284addd200126d9069"},
		{DigestSHA384, "Hello World!", "bfd76c0ebbd006fee583410547c1887b0292be76d582d96c242d2a792723e3fd6fd061f9d5cfd13b8f961358e6adba4a"},
		{DigestSHA512, "Hello World!", "861844d6704e8573fec34d967e20bcfef3d424cf48be04e6dc08f2bd58c729743371015ead891cc3cf1c9d34b49264b510751b1ff9e537937bc46b5d6ff4ecc8"},
		{DigestSHA512_224, "Hello World!", "ba0702dd8dd23280b617ef288bcc7e276060b8ebcddf28f8e4356eae"},
		{DigestSHA512_256, "Hello World!", "f371319eee6b39b058ec262d4e723a26710e46761301c8b54c56fa722267581a"},
		{DigestSHA3_224, "Hello World!", "716596afadfa17cd1cb35133829a02b03e4eed398ce029ce78a2161d"},
		{DigestSHA3_256, "Hello World!", "d0e47486bbf4c16acac26f8b653592973c1362909f90262877089f9c8a4536af"},
		{DigestSHA3_384, "Hello World!", "f324cbd421326a2abaedf6f395d1a51e189d4a71c755f531289e519f079b224664961e385afcc37da348bd859f34fd1c"},
		{DigestSHA3_512, "Hello World!", "32400b5e89822de254e8d5d94252c52bdcb27a3562ca593e980364d9848b8041b98eabe16c1a6797484941d2376864a1b0e248b0f7af8b1555a778c336a5bf48"},
		{DigestBlake2b256, "Hello World!", "bf56c0728fd4e9cf64bfaf6dabab81554103298cdee5cc4d580433aa25e98b00"},
		{DigestBlake2b512, "Hello World!", "54b113f499799d2f3c0711da174e3bc724737ad18f63feb286184f0597e1466436705d6c8e8c7d3d3b88f5a22e83496e0043c44a3c2b1700e0e02259f8ac468e"},
		{DigestBlake2s256, "Hello World!", "be8c6777e88d287dd927975327dd4214d199a1a1b67fe2e26666cc336533666a"},
	}

	for _, tc := range testVectors {
		t.Run(string(tc.alg), func(t *testing.T) {
			got, err := ChecksumString(tc.input, tc.alg)
			if err != nil {
				t.Fatalf("ChecksumString failed for %s: %v", tc.alg, err)
			}
			if got != tc.expected {
				t.Errorf("digest mismatch for %s: got %s, want %s", tc.alg, got, tc.expected)
			}
		})
	}
}

// TestCopyHelper verifies concurrent fan-out stream copying and multi-hash computation via Copy().
func TestCopyHelper(t *testing.T) {
	input := []byte("Concurrent stream processing with Go!")
	var out1 bytes.Buffer
	var out2 bytes.Buffer

	algorithms := []DigestAlgorithm{DigestSHA256, DigestMD5, DigestSHA1}
	digests, err := Copy(algorithms, bytes.NewReader(input), &out1, &out2)
	if err != nil {
		t.Fatalf("Copy failed: %v", err)
	}

	// Verify both direct outputs received the full stream
	if !bytes.Equal(out1.Bytes(), input) {
		t.Fatalf("destination 1 output mismatch")
	}
	if !bytes.Equal(out2.Bytes(), input) {
		t.Fatalf("destination 2 output mismatch")
	}

	// Verify all digests match direct calculation
	for _, alg := range algorithms {
		expected, _ := ChecksumBytes(input, alg)
		if digests[alg] != expected {
			t.Errorf("digest for %s mismatch: got %s, want %s", alg, digests[alg], expected)
		}
	}
}

// TestTextMarshalling tests serialization and deserialization of DigestAlgorithm.
func TestTextMarshalling(t *testing.T) {
	type Config struct {
		Algorithm DigestAlgorithm `json:"algorithm"`
	}

	cfg := Config{Algorithm: DigestSHA256}
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var decoded Config
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if decoded.Algorithm != DigestSHA256 {
		t.Fatalf("decoded algorithm mismatch: got %s, want %s", decoded.Algorithm, DigestSHA256)
	}

	// Test case-insensitivity on unmarshal
	var caseInsensitive Config
	if err := json.Unmarshal([]byte(`{"algorithm":"ShA-256"}`), &caseInsensitive); err != nil {
		// Try without hyphen if strictly standard
		if err := json.Unmarshal([]byte(`{"algorithm":"SHA256"}`), &caseInsensitive); err != nil {
			t.Fatalf("case insensitive unmarshal failed: %v", err)
		}
	}

	// Test invalid algorithm unmarshal
	var invalid Config
	if err := json.Unmarshal([]byte(`{"algorithm":"non_existent_alg"}`), &invalid); err == nil {
		t.Fatal("expected error unmarshalling non-existent algorithm, got nil")
	}
}

// TestRegisterAlgorithm tests dynamic runtime registration of custom hash algorithms.
func TestRegisterAlgorithm(t *testing.T) {
	customAlg := DigestAlgorithm("fnv64a-custom")

	RegisterAlgorithm(customAlg, func() hash.Hash {
		return fnv.New64a()
	})

	if !HashExists(customAlg) {
		t.Fatalf("registered custom algorithm %s does not exist", customAlg)
	}

	h, err := GetHash(customAlg)
	if err != nil {
		t.Fatalf("GetHash failed for custom algorithm: %v", err)
	}
	h.Write([]byte("test"))
	expected := hex.EncodeToString(h.Sum(nil))

	got, err := ChecksumString("test", customAlg)
	if err != nil {
		t.Fatalf("ChecksumString failed for custom algorithm: %v", err)
	}
	if got != expected {
		t.Fatalf("custom algorithm digest mismatch: got %s, want %s", got, expected)
	}
}

// TestNullWriter tests the behavior of NullWriter.
func TestNullWriter(t *testing.T) {
	nw := NewNullWriter()

	n, err := nw.Write([]byte("discard me"))
	if err != nil || n != 10 {
		t.Fatalf("NullWriter.Write failed: n=%d, err=%v", n, err)
	}

	n, err = nw.WriteString("discard string")
	if err != nil || n != 14 {
		t.Fatalf("NullWriter.WriteString failed: n=%d, err=%v", n, err)
	}

	copied, err := nw.ReadFrom(strings.NewReader("discard from reader"))
	if err != nil || copied != 19 {
		t.Fatalf("NullWriter.ReadFrom failed: copied=%d, err=%v", copied, err)
	}
}

// TestSizeHash tests byte counting functionality of sizeHash.
func TestSizeHash(t *testing.T) {
	sh := NewSizeHash()
	data := []byte("1234567890")

	n, err := sh.Write(data)
	if err != nil || n != 10 {
		t.Fatalf("Write failed: n=%d, err=%v", n, err)
	}

	if sh.BlockSize() != 1 {
		t.Errorf("expected BlockSize 1, got %d", sh.BlockSize())
	}
	if sh.Size() != 8 {
		t.Errorf("expected Size 8, got %d", sh.Size())
	}

	sum := sh.Sum(nil)
	if string(sum) != "10" {
		t.Fatalf("expected sum '10', got %q", string(sum))
	}

	sh.Reset()
	sumAfterReset := sh.Sum(nil)
	if string(sumAfterReset) != "0" {
		t.Fatalf("expected sum '0' after reset, got %q", string(sumAfterReset))
	}
}

// TestWriterRunnerChecksum tests methods and lifecycle of WriterRunnerChecksum.
func TestWriterRunnerChecksum(t *testing.T) {
	runner, err := NewWriterRunnerChecksum(DigestSHA256)
	if err != nil {
		t.Fatalf("failed to create WriterRunnerChecksum: %v", err)
	}

	if runner.GetAlgorithm() != DigestSHA256 {
		t.Fatalf("expected algorithm %s, got %s", DigestSHA256, runner.GetAlgorithm())
	}

	if runner.GetName() != "WriterRunnerChecksum_sha256" {
		t.Fatalf("expected name 'WriterRunnerChecksum_sha256', got %s", runner.GetName())
	}

	// Test invalid runner creation
	_, err = NewWriterRunnerChecksum(DigestAlgorithm("invalid_unknown"))
	if err == nil {
		t.Fatal("expected error creating runner with unknown algorithm, got nil")
	}

	// Test runner Do execution
	doneCh := make(chan bool, 1)
	runner.Do(strings.NewReader("Hello World!"), doneCh)
	select {
	case done := <-doneCh:
		if !done {
			t.Fatal("runner Do signaled failure")
		}
	default:
		t.Fatal("runner Do did not send done signal")
	}

	digest, err := runner.GetDigest()
	if err != nil {
		t.Fatalf("GetDigest failed: %v", err)
	}
	expected := "7f83b1657ff1fc53b92dc18148a1d65dfc2d4b1fa3d677284addd200126d9069"
	if digest != expected {
		t.Fatalf("runner digest mismatch: got %s, want %s", digest, expected)
	}
}

// TestChecksumWriter_DeduplicationAndClosed tests algorithm deduplication and writing after close.
func TestChecksumWriter_DeduplicationAndClosed(t *testing.T) {
	w, err := NewChecksumWriter([]DigestAlgorithm{DigestSHA256, DigestSHA256, DigestMD5})
	if err != nil {
		t.Fatalf("failed to create ChecksumWriter: %v", err)
	}

	_, err = w.Write([]byte("test"))
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Multiple Close calls should be idempotent
	if err := w.Close(); err != nil {
		t.Fatalf("second Close call failed: %v", err)
	}

	// Writing after close should return ErrWriterClosed
	_, err = w.Write([]byte("after close"))
	if !errors.Is(err, ErrWriterClosed) {
		t.Fatalf("expected ErrWriterClosed after close, got %v", err)
	}

	css, err := w.GetChecksums()
	if err != nil {
		t.Fatalf("GetChecksums failed: %v", err)
	}
	if len(css) != 2 {
		t.Fatalf("expected 2 unique digests due to deduplication, got %d", len(css))
	}
}

// TestConcurrencyRace performs parallel writes across multiple goroutines to verify race safety.
func TestConcurrencyRace(t *testing.T) {
	w, err := NewChecksumWriter([]DigestAlgorithm{DigestSHA256, DigestSHA512, DigestMD5, DigestBlake2b256})
	if err != nil {
		t.Fatalf("failed to create ChecksumWriter: %v", err)
	}

	var wg sync.WaitGroup
	workers := 10
	iterations := 50
	chunk := []byte("race test payload chunk ")

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				_, _ = w.Write(chunk)
			}
		}()
	}

	wg.Wait()
	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	css, err := w.GetChecksums()
	if err != nil {
		t.Fatalf("GetChecksums failed: %v", err)
	}
	if len(css) != 4 {
		t.Fatalf("expected 4 digests, got %d", len(css))
	}
}

// BenchmarkChecksumSingle benchmarks single-algorithm hashing on 1MB payloads.
func BenchmarkChecksumSingle(b *testing.B) {
	data := bytes.Repeat([]byte("A"), 1024*1024) // 1 MB
	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = ChecksumBytes(data, DigestSHA256)
	}
}

// BenchmarkChecksumConcurrent benchmarks concurrent multi-hash computation on 1MB payloads.
func BenchmarkChecksumConcurrent(b *testing.B) {
	data := bytes.Repeat([]byte("A"), 1024*1024) // 1 MB
	algs := []DigestAlgorithm{DigestMD5, DigestSHA1, DigestSHA256, DigestSHA512, DigestBlake2b256}
	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = Copy(algs, bytes.NewReader(data), io.Discard)
	}
}

// BenchmarkStandardCryptoDirect benchmarks standard crypto/sha256 for performance comparison.
func BenchmarkStandardCryptoDirect(b *testing.B) {
	data := bytes.Repeat([]byte("A"), 1024*1024) // 1 MB
	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		h := sha256.New()
		h.Write(data)
		_ = hex.EncodeToString(h.Sum(nil))
	}
}
