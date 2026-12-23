package grep

import (
	"io"
	"os"
	"testing"
)

func benchFile(b *testing.B, args []string) {
	b.Helper()
	path := os.Getenv("SPOKE_BENCH_FILE")
	if path == "" {
		b.Skip("set SPOKE_BENCH_FILE")
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Main(append(args, path), nil, io.Discard, io.Discard, "grep")
	}
}

func BenchmarkCountLiteral(b *testing.B) { benchFile(b, []string{"-c", "class"}) }
func BenchmarkCountAbsent(b *testing.B)  { benchFile(b, []string{"-c", "zzqq"}) }
func BenchmarkCountRegex(b *testing.B)   { benchFile(b, []string{"-cE", "^the.*dog$"}) }
