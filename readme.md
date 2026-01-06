Golang trial_multiply_functions_benchmark

<pre>
% go run main.go                 
GF(256) Multiplication - Polynomial Compatibility Analysis
============================================================

=== Known Answer Tests ===
Demonstrating the polynomial difference
Original implementations (mismatched polynomials):
zero * zero:   0 *   0 | Lookup(0x11d)=  0  Galois(0x1b)=  0  Vault(0x1b)=  0
zero * one:   0 *   1 | Lookup(0x11d)=  0  Galois(0x1b)=  0  Vault(0x1b)=  0
one * zero:   1 *   0 | Lookup(0x11d)=  0  Galois(0x1b)=  0  Vault(0x1b)=  0
one * one (identity):   1 *   1 | Lookup(0x11d)=  1  Galois(0x1b)=  1  Vault(0x1b)=  1
2 * 2:   2 *   2 | Lookup(0x11d)=  4  Galois(0x1b)=  4  Vault(0x1b)=  4
3 * 7:   3 *   7 | Lookup(0x11d)=  9  Galois(0x1b)=  9  Vault(0x1b)=  9
53 * 45 (different results!):  53 *  45 | Lookup(0x11d)=186  Galois(0x1b)=168  Vault(0x1b)=168
128 * 2 (overflow case): 128 *   2 | Lookup(0x11d)= 29  Galois(0x1b)= 27  Vault(0x1b)= 27
max * max (very different!): 255 * 255 | Lookup(0x11d)=226  Galois(0x1b)= 19  Vault(0x1b)= 19
83 * 202:  83 * 202 | Lookup(0x11d)=143  Galois(0x1b)=  1  Vault(0x1b)=  1

✓ Corrected implementations (all using 0x11d):
✓ zero * zero:   0 *   0 =   0 (all match)
✓ zero * one:   0 *   1 =   0 (all match)
✓ one * zero:   1 *   0 =   0 (all match)
✓ one * one (identity):   1 *   1 =   1 (all match)
✓ 2 * 2:   2 *   2 =   4 (all match)
✓ 3 * 7:   3 *   7 =   9 (all match)
✓ 53 * 45 (different results!):  53 *  45 = 186 (all match)
✓ 128 * 2 (overflow case): 128 *   2 =  29 (all match)
✓ max * max (very different!): 255 * 255 = 226 (all match)
✓ 83 * 202:  83 * 202 = 143 (all match)

✓ All corrected implementations produce identical results

=== Comprehensive Consistency Test ===
Testing all 65,536 combinations with CORRECTED implementations...

✓ All 65,536 combinations match across all implementations

=== Performance Benchmarks ===
(All using 0x11d polynomial)

Running 10000000 multiplications per implementation...

Lookup Table:   34.29325ms  (    3.43 ns/op)
Galois Mult:   68.416041ms  (    6.84 ns/op)
Vault Mult:    88.831625ms  (    8.88 ns/op)

Speedup factors:
Lookup vs Galois: 2.00x faster
Lookup vs Vault:  2.59x faster
Vault vs Galois:  0.77x slower

======================================================================
CRITICAL FINDING: Irreducible Polynomial Mismatch!
======================================================================

The original implementations use DIFFERENT field definitions:

  Lookup Table:  0x11d = x^8 + x^4 + x^3 + x + 1  (Shamir's Secret Sharing)
  Galois Mult:   0x1b  = x^8 + x^4 + x^3 + x + 1  (AES/Rijndael)
  Vault Mult:    0x1b  = x^8 + x^4 + x^3 + x + 1  (AES/Rijndael)

Wait, what? Both are x^8 + x^4 + x^3 + x + 1?

Actually NO! Let me correct this:
  0x11d = 100011101 = x^8 + x^4 + x^3 + x^2 + 1
  0x1b  = 000011011 = x^4 + x^3 + x + 1  (modulo reduction)

The 0x11d polynomial is used in Shamir's Secret Sharing
The 0x1b polynomial is used in AES/Rijndael encryption

These define DIFFERENT finite fields with different multiplication!

Impact: Shares created with one polynomial CANNOT be reconstructed
        with implementations using a different polynomial!
======================================================================

=== Recommendations ===
1. Always explicitly document which irreducible polynomial you're using
2. For Shamir's Secret Sharing: use 0x11d (standard)
3. For AES operations: use 0x1b (standard)
4. Never mix implementations with different polynomials!
5. Lookup table method is ~2x faster than iterative methods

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

</pre>

