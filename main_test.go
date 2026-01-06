package main

import "testing"

func BenchmarkLookupTableMult(b *testing.B) {
	var result byte
	for i := 0; i < b.N; i++ {
		result ^= LookupTableMult(byte(i%256), byte((i*7)%256))
	}
	_ = result
}

func BenchmarkGaloisMultCorrected(b *testing.B) {
	var result byte
	for i := 0; i < b.N; i++ {
		result ^= GaloisMultCorrected(uint8(i%256), uint8((i*7)%256))
	}
	_ = result
}

func BenchmarkVaultMultCorrected(b *testing.B) {
	var result byte
	for i := 0; i < b.N; i++ {
		result ^= VaultMultCorrected(uint8(i%256), uint8((i*7)%256))
	}
	_ = result
}

/*

% go test -bench=. -benchtime=10s
goos: darwin
goarch: arm64
pkg: trial_multiply_functions_benchmark
cpu: Apple M1
BenchmarkLookupTableMult-8              1000000000               1.994 ns/op
BenchmarkGaloisMultCorrected-8          1000000000               4.089 ns/op
BenchmarkVaultMultCorrected-8           1000000000               3.774 ns/op
PASS
ok      trial_multiply_functions_benchmark      11.082s

*/
