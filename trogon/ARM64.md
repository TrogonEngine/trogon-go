# Verify Trogon Go on ARM64

The [verify-arm64 script](verify-arm64) uses the compiler built in this fork and the `trogon/` module in the same workspace. Run it from the root containing `forks/` and `trogon/`.

```bash
./forks/trogon-go/trogon/verify-arm64
```

On Linux ARM64, the script runs the binaries directly. On Linux amd64, it looks for `qemu-aarch64` or `qemu-aarch64-static` on `PATH`. Set `TROGON_QEMU` to use another path. The script runs without kernel binary format registration and removes the test executables when it finishes.

## Benchmark on Linux ARM64

Build the fork on the ARM64 machine, then run the tests and benchmarks together.

```bash
./forks/trogon-go/trogon/verify-arm64 --bench "$HOME/trogon-bench"
```

The `--bench` option requires native Linux ARM64. The script stops before collecting measurements if you select an emulator or run on amd64. Avoid other heavy workloads during the run.

Each run creates a `linux-arm64.XXXXXXXX` directory in the specified destination or the current directory. The `environment.txt` file records the system, CPU, Go version and build options. Check for `completed=` on the last line before using the data. An interrupted run leaves partial results and previous runs intact.

| Files | Comparison |
| --- | --- |
| `vec-0.txt` and `vec-1.txt` | `core/vec` with `GOEXPERIMENT=''` and `GOEXPERIMENT=simd`. On ARM64, `TransformDirections/dispatch` processes four vectors at a time with NEON. |
| `auto-0.txt` and `auto-1.txt` | `BenchmarkTrogonAuto` with `-d=trogonauto=0` and `1`. `Sub9F32` and `Sub9` measure 3×3 matrices with one trailing scalar element. `Add3` measures a short three-component loop. |

The script builds the binaries once. Each case takes five 250 ms samples with `-cpu=1`, alternating the order of the variants between rounds. Compare the medians of `ns/op`, `B/op` and `allocs/op` for each case within one directory. The files follow the standard Go benchmark format.

The [fork workflow](../.github/workflows/trogon-go.yml) runs `./trogon/bench-vectors --compiler-only` on Linux amd64 and arm64 machines. This option measures only `auto-0` and `auto-1` and runs without the engine. `Scale16` measures scalar broadcasts. `Blend4` measures blending with separately rounded products. Each artifact records the environment and includes the architecture and commit SHA in its name.

Use [bench-vectors](bench-vectors) on its own for a local Linux amd64 run. It writes results to `linux-amd64.XXXXXXXX` and skips the ARM64 checks.

## Run QEMU temporarily on Fedora

To use just the ARM64 user-mode emulator, download the RPM, verify its signature and extract the executable. These commands use a temporary directory and leave system packages unchanged.

```bash
(
  set -euo pipefail
  tmp=$(mktemp -d)
  trap 'rm -rf -- "$tmp"' EXIT
  dnf --repo=fedora --repo=updates download --destdir="$tmp" qemu-user-static-aarch64
  rpmkeys --checksig -v "$tmp"/qemu-user-static-aarch64-*.rpm
  rpm2cpio "$tmp"/qemu-user-static-aarch64-*.rpm |
    (cd "$tmp" && cpio -id --no-absolute-filenames './usr/bin/qemu-aarch64-static')
  TROGON_QEMU="$tmp/usr/bin/qemu-aarch64-static" ./forks/trogon-go/trogon/verify-arm64
)
```

## Test coverage

- **Vectors and matrices**. Two Linux ARM64 binaries run the short `core/vec` tests, one with `GOEXPERIMENT=''` and one with `GOEXPERIMENT=simd`. They check scalar parity, in-place operations, partial batches and allocations. Tests that invoke the compiler to inspect ARM64 instructions run on the build host.
- **Automatic vectorization**. The script extracts the program from [TestTrogonAuto](../src/cmd/compile/internal/test/trogonauto_test.go), builds it and runs it with `-d=trogonauto=0` and `1`. The optimized version should contain three `VFADD`, thirteen `VFSUB`, sixteen `VFMUL` and five `VDUP` instructions. With the pass disabled, all four counts should be zero.
- **Rounding**. With `-d=trogonnofma=1`, the [numerical test](../src/cmd/compile/internal/test/testdata/trogon/round.go) checks gravity, array blending and `math.FMA` with automatic vectorization on and off.
- **Runtime**. With the `trogonruntime` tag, the tests cover sizes, heap block identity, allocation counts, incremental sweeping and metric consistency. The script starts one process per `trogonlocked` mode (0, 1 and 2) and runs `SchedMetrics` separately.

## Reference result

The `go1.27.5-trogon6` fork passed these checks with Fedora 45's QEMU 11.1.4 on Linux amd64. Emulation checks functional correctness. Use physical ARM64 hardware to measure NEON latency or throughput.
