# Shared Trogon Go toolchain

Trogon maintains this fork of [Go 1.27.5](https://github.com/golang/go/tree/go1.27.5) at upstream commit `f5502b774a978526436e7e00b1ddcdd37467d183`. Its default branch is `trogon`. The binary reports `go1.27.5-trogon13`. See [LICENSE](../LICENSE) for the Go license.

## One checkout for Studio and Harbor

Set `TROGON_LIVE_SDK=1` for `harbor` or `dev-build` to exercise the sibling engine. Unset it to follow the game's SDK selection. See [measuring the Harbor walk](HARBOR_BENCHMARK.md) for repeatable runs, compiler comparisons and frame reports.

The SIMD compiler, optional scheduler behavior and profiler heap block measurements share one checkout on the `trogon` branch. The `trogon13` suffix distinguishes this revision's binaries in the Go cache. Run `./forks/trogon-go/trogon/go env GOROOT` to verify that it points to the fork root.

## Use the fork with the go command

On this machine, `~/.local/bin/go` selects the wrapper in this checkout for commands inside TrogonEngine, including `go -C`. Outside the workspace it runs `/usr/local/bin/go`. The system installation stays unchanged. In an existing shell, run `rehash` in zsh or `hash -r` in bash if needed. If your IDE uses an absolute Go path, point it to `forks/trogon-go/trogon/go` using the full path.

From the TrogonEngine root, run `./forks/trogon-go/trogon/verify-local` to check the compiler and package sources. For initial setup, run `./forks/trogon-go/trogon/install-go`. The installer preserves existing commands. The generated selector stores absolute paths. To disable it, rename only the file whose second line is `# Trogon workspace Go selector`.

Run `./forks/trogon-go/trogon/local-modules` to configure the development `go.work` files. The current Studio uses the SDK's `trogon/audio/drivers` package and the local GPU and platform forks. Older SDKs such as the one pinned by Harbor Studio still resolve `github.com/trogonengine/audio` to `forks/audio`. Harbor's main program uses GPU and platform. Run `./forks/trogon-go/trogon/verify-local` to check the selected packages and paths. The lint and authoring tools keep their own dependencies. The `gogpu` checkout provides the platform module when building that checkout.

The `go.mod` files retain distribution versions. Use `GOWORK=off` for a single command to check published dependencies. This also disables the SDK selected by Harbor's workspace. Studio builds honor an explicit `TROGON_GO` path first.

## Build the development tree

Run this command from the root containing `forks/`, `harbor/` and `trogon/`.

```sh
./forks/trogon-go/trogon/dev-build
```

The command creates a new directory under `output/trogon-go/` with Studio, Harbor, the MCP bridge and `toolchain.txt`. The last line shows how to launch Studio with `TROGON_GO` pointing to the fork so development processes use the same compiler. The build uses local sources and preserves previous packages.

To build one program while another agent edits the rest of the workspace, set `TROGON_TARGET` to `studio`, `harbor` or `mcp-bridge`. The default, `all`, builds all three. For example, `TROGON_TARGET=studio ./forks/trogon-go/trogon/dev-build` skips Harbor and bridge code that Studio does not import.

Harbor packages include the scene in `assets/harbor.stage.json`. For native builds, the script runs `harbor -check-stage` to validate it without opening a window. Keep the `assets` directory next to the executable when moving a package.

The [development workspace](dev.work) includes both local modules. When `harbor/go.work` exists, the script builds the game separately to respect its selected SDK. Studio and the MCP bridge keep using the local engine. Without that file, all three programs share one `go build` invocation. Both paths use the same fork, options and `agentapi,trogonruntime` tags.

Build a standalone game with those tags to query the runtime through MCP. The `trogonruntime` tag adds two counters per goroutine to track allocation counts and bytes requested from the heap. Measure the difference between two calls to `runtime.TrogonAllocations()` on the same goroutine. Rebuild without the tag to measure production cost.

The tag also enables `runtime.TrogonSweepIdle`. The frame limiter uses part of the spare frame time to sweep pending pages. The routine checks its deadline between blocks and limits each call to 32 blocks or 250 µs. Go's garbage collector controls marking and starts collection cycles.

In MCP system and frame reports, read `go_runtime`. Object reports include this field under `game_process` or `studio_process`. Use `sort=allocated` to sort systems or objects by total allocated bytes. For objects, collect a sample with `sample_ticks` first. System totals include allocations by handlers on the same goroutine.

Studio records CPU profiles with `-train-pgo DIRECTORY` and applies a selected profile with `-game-pgo FILE`. During Play, `-preview-functions DIRECTORY` allows individual functions in `trogon/examples/livego` to be replaced. Each function runs in a separate Go process. The game retains state and the host validates the first result before switching to the new function. See `trogon/editor/docs/live-go.md` in the engine repository.

## Reduce rebuild time

The `dev-build` script enables `-trogonlinkcache` to cache executables in the local Go cache. When building another package, Go copies valid results to the new directory. A Studio edit rebuilds only executables that depend on it. Editing a copy leaves the cache and earlier packages intact.

For a test build without DWARF debug information, run the following command.

```sh
TROGON_FAST=1 TROGON_TARGET=studio ./forks/trogon-go/trogon/dev-build
```

Fast mode uses `-ldflags=-w` and retains Go symbols and stack traces. Return to the default `TROGON_FAST=0` for variable inspection and breakpoints in Delve. Both modes share compiled packages and cache separate executables. The launch command printed in fast mode passes these options to Play. Its `-trogonlinkcache` flag requires the fork.

In other projects, add `-trogonlinkcache` to `go build`. It reuses Go's build and link IDs. Executable caching requires the `gc` compiler, cgo disabled, no shared Go libraries and no custom `-toolexec`. If you specify `-ldflags`, the only supported argument for this cache is `-w` alone. Use `-a` to force a rebuild.

On Linux, Go tries to clone executables of at least 1 MiB before caching them. The temporary file and cache must share a filesystem that supports copy-on-write. Go falls back to a regular copy if cloning fails. With executable caching enabled on Linux, `dev-build` uses the package directory for temporary files unless you set `TMPDIR` or `GOTMPDIR`.

Cache usage grows with the number and size of distinct executables until Go performs its normal cleanup. To skip executable caching for one build, run `TROGON_LINKCACHE=0 ./forks/trogon-go/trogon/dev-build`. Each run still creates an independent package under `output/`.

The [bench-build script](bench-build) requires Python 3. It measures a full build, three unchanged rebuilds and one isolated edit. With `--compare`, it alternates the two modes over six distinct edits. The first mode starts with an empty cache. The second reuses the first mode's packages. Compare the median edit times. The script uses a temporary cache, checks binaries outside the timed interval and simulates edits with `-overlay`, preserving the sources and previous `output/` packages.

```sh
TROGON_TARGET=studio ./forks/trogon-go/trogon/bench-build --compare
```

## Optional Linux tools

The native tools build enables `trogon_rayquery` in Studio and Harbor. The launch command printed by the script sets `GOFLAGS` and both helper paths for that invocation so Play can compile the game in another directory with the same tags. If you already use `GOFLAGS`, combine the options into a single `-tags` list. The project and device must enable hardware ray queries. Distribution builds use their own tags.

Run `TROGON_NATIVE_TOOLS=1 ./forks/trogon-go/trogon/dev-build` to include the Vulkan mesh preview and the GStreamer decoder. This requires a C compiler, pkg-config, Vulkan headers and the GStreamer App and Video development packages. Go executables still use `CGO_ENABLED=0`. Keep `trogon-meshshader` and `trogon-gstreamer` next to Studio and the game. The target machine also needs the required libraries and media plugins.

See [ARM64 verification](ARM64.md) for vector, compiler and runtime tests on ARM64 hardware or under QEMU.

## Build Studio with the pinned profiler revision

Run the following command from the workspace root containing `forks/`.

```sh
./forks/trogon-go/trogon/studio
```

The [Studio launcher](studio) builds Studio, the player, the MCP bridge and calibration tools under `output/trogon-go/studio/`. Its first argument can select another output directory. It uses the same Go as Harbor. The profiler calls [TrogonBlockFor](../src/runtime/trogon_heap.go) to identify allocation blocks among live references in one snapshot. Each block can include rounding overhead and metadata. Block IDs are valid only within that snapshot.

The launcher exports the [engine revision with profiler support](https://github.com/TrogonEngine/trogon/commit/f33f862147ab3bc86bf8d068814a9f35f5c53b1c) to a temporary directory and runs the engine's own build script. Its temporary module selects the local GPU, audio and platform backends. Studio integration, the player, tests and calibration all come from that revision. The development tree and system Go installation stay intact.

To set up a new workspace, run these commands in the directory that will contain the repositories.

```sh
git clone --branch native-20270101 https://github.com/TrogonEngine/trogon-go.git forks/trogon-go
git clone https://github.com/TrogonEngine/trogon.git trogon
for backend in gpu audio platform; do
    git clone --branch native-20270101 "https://github.com/TrogonEngine/$backend.git" "forks/$backend"
done
git -C trogon fetch origin f33f862147ab3bc86bf8d068814a9f35f5c53b1c
./forks/trogon-go/trogon/build.bash
./forks/trogon-go/trogon/studio
```

To build the working engine tree with the same extensions, run `./trogon/tools/forks/go/studio.sh` from the workspace root on a revision that includes the script.

## Run Harbor

On Linux amd64, run these commands from the directory containing `forks/`, `harbor/` and `trogon/`.

```sh
./forks/trogon-go/trogon/go version
./forks/trogon-go/trogon/harbor -check-stage
./forks/trogon-go/trogon/harbor
```

The launcher respects the SDK specified in `harbor/go.work` when present. Otherwise the [fork workspace](harbor.work) selects the local engine. The walk uses Vulkan, 1920 × 1080, TAA, high quality, a 72 FPS cap and adaptive quality disabled. You can pass additional options to Harbor. The cap sets an upper limit on FPS. Individual frames can take longer.

The `trogon/go` wrapper uses the compiler from this checkout, forces `CGO_ENABLED=0` on every target and enables `GOEXPERIMENT=simd` when the variable is unset. Studio passes its selected Go executable to those scripts through `TROGON_GO`. These choices apply only to that invocation. If the workspace selector is installed, invoke `/usr/local/bin/go` directly for the system compiler. To isolate fork features, use these commands.

```sh
TROGON_VEC=0 ./forks/trogon-go/trogon/harbor
GOEXPERIMENT='' TROGON_VEC=0 ./forks/trogon-go/trogon/harbor
./forks/trogon-go/trogon/go -C trogon test ./core/vec ./physics/cloth
```

## Native calls and mobile launchers

### Trogon Native

The active SDK builds use [runtime/native](../src/runtime/native/call.go) from this fork. Keep the matching GPU, platform and audio checkouts in the workspace. Run `./forks/trogon-go/trogon/verify-native` to check desktop, Steam, audio and headless dependencies. [Migration and benchmark notes](NATIVE.md) cover the independent ABI implementation, supported builds and hardware limits. Both GoFFI module paths are excluded from active workspace graphs. [verify-native](verify-native) checks module graphs and selected packages separately.

### Standalone Linux native calls

Import [runtime/native](../src/runtime/native/library_unix.go) from a cgo-disabled Linux/amd64 or Linux/arm64 program with glibc. This selects the fork's pthread startup, stack-bound queries, environment hooks and callback bridge. The package uses the runtime's existing foreign-call stack switch and scheduler accounting. It uses neither the cgo tool nor the runtime/cgo package. It needs the system dynamic loader and glibc at run time.

[The standalone Vulkan example](nativeentry/testdata/vulkan.go) opens `libvulkan.so.1`, resolves `vkGetInstanceProcAddr` and queries `vkEnumerateInstanceVersion`. Run it from the workspace root with a Vulkan 1.1 or later loader.

```sh
F=$PWD/forks/trogon-go/trogon
GOWORK=off GOPROXY=off CC=/no/cc "$F/go" -C "$F/../src" run "$F/nativeentry/testdata/vulkan.go"
GOWORK=off "$F/go" -C "$F/../src" test -bench=. -benchmem runtime/native
```

`BindInt32` and `BindInt32Arg` bind signed 32-bit results with zero or one signed 32-bit argument. Verify each symbol's signature against the library header. Bound calls reject use after close, and closing during an active call returns `native.ErrBusy`. Raw pointers returned by `Lookup` and `ProcAddress` are borrowed. Stop all workers and finish using those addresses before closing the library. `CallUint32Out` supplies a temporary native output word, valid only for that call.

### Vulkan integration

Trogon Native handles loader calls, prepared signatures, callbacks and batches by default. On Linux amd64 and arm64 with glibc, `TROGON_NATIVE_CALLS=1` adds `-tags=trogonnative` to `dev-build`, `harbor` and `bench-harbor build`. This selects the [specialized adapter](../src/runtime/trogon_native_linux.go) for immediate `vkCmdDraw` and `vkCmdDrawIndexed` calls. Held commands still use batch replay.

Use `TROGON_NATIVE_CALLS=single` for individual Vulkan calls in render and compute passes. Set `TROGON_NATIVE_CALLS=2` to additionally enable generated argument frames with a matching GPU checkout. See the [Harbor comparison](HARBOR_BENCHMARK.md#individual-native-calls). The driver always runs with full runtime transitions or inside an entered native scope. [Immediate calls and native draw scopes](NATIVE.md#immediate-calls-and-native-draw-scopes) documents the separate Safe, Fast and Direct contracts, GC constraints, measurements and reproduction steps.

Run the following from the workspace root. The Vulkan tests need a working Vulkan driver. Benchmark timings cover command recording and exclude queue execution.

```sh
F=./forks/trogon-go/trogon
TROGON_LIVE_SDK=1 TROGON_NATIVE_CALLS=1 "$F/dev-build"
WGPU_REQUIRE=vulkan "$F/go" -C trogon test -tags=trogonnative -run '^Test(Trogon|CmdList)' \
    github.com/trogonengine/gpu/internal/hal/vulkan/vk
WGPU_REQUIRE=vulkan "$F/go" -C trogon test -tags=trogonnative -run '^$' \
    -bench '^BenchmarkTrogonNativeDraw(Indexed)?$' -benchtime=12000x -benchmem -count=10 \
    github.com/trogonengine/gpu/internal/hal/vulkan/vk
"$F/go" -C trogon test -run '^$' -bench '^BenchmarkDrawBatch$' -benchtime=512x \
    github.com/trogonengine/gpu/internal/hal/vulkan/vk
"$F/verify-mobile"
```

[verify-mobile](verify-mobile) builds the Android ARM64 shared library and both iOS ARM64 archives. It audits the selected packages for cgo files and `runtime/cgo`, inspects the exported symbols and constructors, and tests invalid configurations. Run it on Linux with GNU readelf and ar. Set `TROGON_AR` to select a different archiver. No mobile SDK is needed for these checks.

Studio uses the game's resolved platform module. Use the matching local checkout or a version with the cgo-free launchers. Studio rejects older launchers that could enable cgo. The fork supplies the startup code and native entry points. The mobile SDK uses Trogon Native for native thread setup, callbacks and calls into system libraries.

### Android shared library

Set `ANDROID_HOME` for the packaging tools. Studio and the example use the internal ARM64 linker by default. No NDK or C compiler is required. Prebuilt `LIBMAIN` libraries must report an Android ARM64 c-shared build with cgo disabled.

From the workspace root, build and inspect the example without any SDK, then optionally package it with the Android SDK. The script uses the existing debug signing configuration.

```sh
F=$PWD/forks/trogon-go/trogon
"$F/verify-shared" --android-only
(
  export TROGON_GO="$F/go" GOWORK="$PWD/trogon/go.work"
  export ASSETS="$PWD/forks/platform/examples/android/assets"
  cd trogon
  sh ../forks/platform/examples/android/build-apk.sh github.com/trogonengine/platform/examples/android trogon.apk
)
```

The `trogonshared` build tag allows `CGO_ENABLED=0 -buildmode=c-shared` on Android and Linux ARM64. The final program must import [runtime/trogonshared](../src/runtime/trogonshared/shared.go) and supply thread and callback hooks. Both Android and the Linux test use `runtime/native`. The [constructor hook](../src/runtime/trogonshared/startup_arm64.s) starts Go on a detached pthread. The entry waits for registration outside Go, then the runtime waits for the remaining initializers. A failed thread start or failed native wait, including a 30-second futex timeout, aborts the process. The library stays mapped after close so live Go threads remain valid. The Linux test requires glibc with space for initial-exec TLS. Android uses the existing API 29+ thread slot.

The Android link packs relative relocations by default. The linker uses the [Android RELR tags](https://android.googlesource.com/platform/bionic/%2B/HEAD/android-changes-for-ndk-developers.md) for API 29 compatibility. Pass `-ldflags="-linkmode=internal -trogonrelr=false"` to retain ordinary RELA entries. Linux ARM64 shared libraries retain RELA by default. The verification script explicitly tests both formats on Linux and needs an ARM64 glibc loader with standard RELR support. Desktop programs keep their existing link paths.

[verify-shared](verify-shared) checks the example's dependencies, ELF constructor and relocation, export, alignment and rejected configurations. It also [decodes the packed table](nativeentry/testdata/relr.go) and checks every destination and in-place addend against an unpacked build. Without `--android-only`, it also builds a [separate native host](nativeentry/testdata/shared.c) with Clang and LLD, loads the Linux ARM64 library and calls into it during initialization. Use GNU readelf and ARM64 glibc. Set `TROGON_ARM64_LIBC` if libc.so.6 is outside the usual sysroot locations.

```sh
QEMU_LD_PREFIX=/path/to/arm64/sysroot TROGON_QEMU=qemu-aarch64-static \
  ./forks/trogon-go/trogon/verify-shared
```

The Linux probe and Android package checks passed. Android startup on Bionic, the first Vulkan frame, activity recreation and input still need ARM64 device testing.

### iOS archive

The iOS script builds a Go archive with `CGO_ENABLED=0 -tags=trogonios,trogon_build_release -buildmode=c-archive`. The linker requires [runtime/trogonios](../src/runtime/trogonios/entry.go) and an explicit `-trogonios=iphoneos` or `-trogonios=iphonesimulator`. It writes the Mach-O platform and deployment target (`-trogoniosmin`, default 15.0). The constructor starts Go on a detached pthread. The Objective-C main calls `TrogonMain` on the original thread. It waits for registration and the runtime initialization barrier before dispatching to UIKit.

Use macOS and Xcode to index the archive, link the Objective-C launcher with Apple frameworks, sign the bundle and run it. The Linux verification covers archive structure and symbol retention. Simulator and device startup still need testing.

### Calling into an initialized Go executable

The separate `trogonentry` experiment exports one Linux ELF symbol, `int32_t TrogonEntry(void *context, size_t length)`, on amd64 and arm64. Import [runtime/trogonentry](../src/runtime/trogonentry/entry.go) and register one handler from main. Calls before registration return −1. A recovered handler panic returns −2. The handler may be called concurrently and must finish using the caller's memory before returning. The standalone example imports `runtime/native` for foreign thread attachment and `crosscall2`. The package does not replace the native library startup code needed on Android and iOS.

[verify-entry](verify-entry) builds the Go executable with `CGO_ENABLED=0` and the module proxy disabled, rejects cgo and nonstandard dependencies, checks the dynamic symbol, then compiles a separate [native test library](nativeentry/testdata/probe.c). The test calls into Go directly and from eight pthreads. It checks registration, pointer and length delivery, signed status returns, panic containment, stack growth, GC, nested native calls and thread affinity. Run on Linux with glibc, Clang, LLD and readelf. Set `CLANG` or `LLD` to select specific binaries. For cross-execution use an ARM64 glibc sysroot as in [ARM64 verification](ARM64.md).

```sh
./forks/trogon-go/trogon/verify-entry amd64
QEMU_LD_PREFIX=/path/to/arm64/sysroot TROGON_QEMU=qemu-aarch64-static \
  ./forks/trogon-go/trogon/verify-entry arm64
```

## Reuse draw order

Use `TROGON_ORDER=1` with `dev-build`, `harbor` or `bench-harbor build` to enable the fork's grouped index sort. The default is off. The selected engine must include `render/draw_order_trogon.go`. The launchers check the SDK before building. Studio and Harbor can select different SDKs.

From the workspace root, test the implementation and the renderer integration separately.

```sh
fork="$PWD/forks/trogon-go"
GOWORK=off "$fork/trogon/go" -C "$fork/src" test -short -tags=trogonorder slices
"$fork/trogon/go" -C trogon test -tags=trogonorder -run '^Test(DrawGroupTransitions|VariantGroupingMatchesStableSort)$' ./render
TROGON_ORDER=1 TROGON_LIVE_SDK=1 "$fork/trogon/dev-build"
```

Ordinary Go commands can select `-tags=trogonorder`. The [group order cache](FAST_PATHS.md#grouped-index-order) keeps one set of keys, membership and packet indices per renderer. It is independent of `TROGON_INDICES` and `TROGON_AFFINE`.

## Sort graphics resource indices

At the end of a render pass, the backend sorts indices of active buffers and textures. Run these commands to measure the fork's index sorting optimization.

```sh
TROGON_INDICES=1 ./forks/trogon-go/trogon/harbor
TROGON_INDICES=1 ./forks/trogon-go/trogon/dev-build
./forks/trogon-go/trogon/go -C src test -tags=trogonindices slices
```

Both launchers accept `TROGON_INDICES=0` (default) and `1`. Enabling it applies the `trogonindices` tag to the entire build. You can combine it with `TROGON_RUNTIME=1` in Harbor.

With this tag, `slices.Sort` tries to represent 32 to 1024 distinct indices in the range 0 to 1023 with a local 128-byte mask. The fast path supports `uint32` and types with that underlying type. It writes to the slice only after validating every index. Duplicates, out-of-range values, other slice lengths and other types use Go's usual sort. The option leaves `SortFunc` and `SortStableFunc` unchanged.

## Compiler changes

* Set `TROGON_AFFINE=1` with `dev-build`, `harbor`, `bench-harbor` or the fork's Go wrapper to compile the renderer's [three-row transforms and squared axis lengths](FAST_PATHS.md#three-row-transforms) with packed AMD64 arithmetic. The option defaults to off. For example, run `TROGON_AFFINE=1 ./forks/trogon-go/trogon/go -C trogon test -short ./render` from the workspace root. An explicit matching `-gcflags` setting takes precedence over the wrapper default. For other packages, pass `-gcflags='your/package=-d=trogonaffine=1'` to the fork's Go command. Use level 2 for diagnostics outside benchmarking.
* Try `TROGON_MATRIX=1 ./forks/trogon-go/trogon/harbor` to enable `-d=trogonmatrix=1` in `github.com/go-gl/mathgl/mgl32`. The same option works with `dev-build`. The AMD64 backend recognizes fully unrolled four-row matrix products and converts them into SIMD operations by column. The pass defaults to off because the isolated multiplication speedup has yet to improve Harbor frame times under load. See [developing and verifying fast paths](FAST_PATHS.md).
* The AMD64 backend combines a scalar load and a broadcast to all SIMD lanes. It preserves the access width and fuses operations only when the compiler can safely move the load. The rules exclude masked operations.
* When broadcasting a `float32` or `float64` already in an XMM register, the instruction reads only the low lane. Late lowering removes the copy that zeroed the other lanes.
* The `harbor` and `dev-build` launchers enable `-d=trogonlanes=1` in `physics/cloth`. On 64-bit machines, the compiler decomposes local array copies of two to four floats and reuses computed components when reading constant indices. The default search stops at a possible write or a control flow join. Set `TROGON_LANES=2` to [reuse component values across branches](FAST_PATHS.md#vector-components-across-branches). Set `TROGON_LANES=0` for the baseline with the same inlining budget.
* On amd64, `-d=trogonabs=1` keeps `float32(math.Abs(float64(x)))` in XMM registers when `x` is already a `float32`. Adding zero preserves the conversions' handling of signaling NaNs. `ANDPS` clears the sign. Set `TROGON_RENDER_FAST=1` in `harbor` or `dev-build` to enable this rule and `trogonlanes` in `render`. They improved the shadow box intersection test. Measurements during the CPU-saturated walk were inconclusive, so the rules remain off by default in `render`. With `TROGON_LANES=0`, only the absolute value rule applies there. In the `harbor` launcher, `TROGON_VEC=0` disables both package-specific overrides.
* The experimental `-d=trogonvec=1` option raises the normal inlining budget from 80 to 120 for functions that accept or return vectors of two to four floats or 3×3 and 4×4 matrices by value. The compiler defaults to off. The Harbor launcher enables it only for `github.com/trogonengine/trogon/physics/cloth`. Use `TROGON_VEC=0` to disable it in that launcher.

* With `-pgo=profile.pprof` and `-d=trogonvec=2`, the compiler keeps the normal budget on cold paths and caps the inlining budget for hot vector and matrix code at four times the normal value.
* `-d=trogonauto=1` optimizes loops over local arrays of 2 to 16 elements with up to four additions, subtractions or multiplications per element. On amd64 and arm64, the pass processes groups of four `float32` or two `float64` values and emits scalar operations for the remainder. A 3×3 `float32` matrix uses two groups and one scalar operation per step. A three-component vector uses three scalar operations without a loop. On amd64, stack copies of those array arguments and results use the same widths. Slices, shifted indices and loops with additional effects retain the normal path.
* On amd64, `-d=trogonauto=1` also loads `float32` and `float64` bits directly into integer registers when the only use of the load is to extract those bits. This reduces work in pose and collider comparisons and preserves signed zero and NaN bits.
* The pass broadcasts a constant or register weight once for all groups. The expression `float32(a[i]*u) + float32(b[i]*v)` retains both explicit roundings. By default the backend decides whether to fuse multiplication and addition when there is no intermediate conversion.
* The `core/vec` library uses explicit SIMD for operations such as `TransformDirections`, which applies a 3×3 matrix to multiple vectors. To compare the automatic pass independently of the engine, run `./trogon/bench-vectors --compiler-only` from the fork root. [Continuous integration](../.github/workflows/trogon-go.yml) builds the fork, tests the compiler and runtime, and keeps native Linux amd64 and arm64 measurements for 14 days.

To restrict experiments to Trogon packages, pass `-gcflags='github.com/trogonengine/...=-d=trogonauto=1,trogonvec=1'` to `go build`. The Harbor launcher accepts `TROGON_AUTO=1` and `TROGON_RUNTIME=1` independently.

## Control simulation rounding

In a velocity update such as `v - g*dt`, rounding the product can change the instant a character hits the ground. Use `-d=trogonnofma=1` to prevent implicit fusion and round the product before addition or subtraction. Explicit calls to `math.FMA` retain a single rounding. This option also lets `trogonauto` vectorize expressions such as `a[i]*u + b[i]*v`.

To enable the option for Studio and Harbor packages under `github.com/trogonengine/...`, run these commands from the workspace root.

```sh
TROGON_NOFMA=1 ./forks/trogon-go/trogon/dev-build
TROGON_NOFMA=1 TROGON_AUTO=1 ./forks/trogon-go/trogon/harbor
```

Both launchers leave this option off by default. Use the command printed by `dev-build` to give Play the same engine options. To cover game logic in another module, add a flag such as `-gcflags='mygame/...=-d=trogonnofma=1'` to the build. The option affects only the selected packages and controls one source of variation across CPUs. Keep verifying replays on each target architecture.

## Test the experimental scheduler

To use direct handoff in Harbor, run this command from the root containing `forks/`.

```sh
TROGON_LOCKED=1 ./forks/trogon-go/trogon/harbor
```

With `TROGON_LOCKED=2`, adaptive mode keeps the last idle Go processor available when other work competes for it. The launcher passes the selected mode through `GODEBUG` only to the game. Compare the same fork-built executable with `GODEBUG=trogonlocked=0` and `GODEBUG=trogonlocked=1`. The runtime reads the option at startup. It defaults to off.

For goroutines pinned with `runtime.LockOSThread` and waiting on a channel, a select statement or `time.Sleep`, the runtime can hand an idle Go processor directly to the parked thread. The thread records when it enters and leaves the wait. The normal path applies while the thread is in transition, when all processors are busy or when the runtime is stopping the world. This feature leaves CPU affinity, process priority, `Gosched` scheduling and Linux timer resolution unchanged.

The message passing tests exercise nested locks, timers, garbage collection and changes to `GOMAXPROCS`. Measure the round trip between two threads from the fork root.

```sh
./trogon/go -C src test -count=1 -run '^TestTrogon(Heap|Locked)$' runtime
GODEBUG=trogonlocked=0 ./trogon/go -C src test -cpu=4 -run '^$' -bench '^BenchmarkTrogonLocked$' runtime
GODEBUG=trogonlocked=1 ./trogon/go -C src test -cpu=4 -run '^$' -bench '^BenchmarkTrogonLocked$' runtime
```

## Rebuild and test

The compiler lives in `bin/go` inside this checkout. Rebuilding requires another compatible Go installation on `PATH` or in `GOROOT_BOOTSTRAP`. Start a fresh checkout with `./trogon/build.bash`. To change rewrite rules, edit the files under `src/cmd/compile/internal/ssa/_gen`, regenerate the Go files and rebuild the compiler.

```sh
cd forks/trogon-go
GOEXPERIMENT='' ./trogon/go -C src generate cmd/compile/internal/ssa
./trogon/build.bash
./trogon/go -C src test -count=1 -run '^TestTrogon' cmd/compile/internal/test
./trogon/go -C src test -count=1 -tags=trogonruntime -run '^Test(Trogon|Sizeof)' runtime runtime/metrics
./trogon/go -C src test -count=1 -run '^Test$/^codegen$/^simd(_broadcast)?\.go$|^Test$/^simd$/^scalar_broadcast\.go$' cmd/internal/testdir
./trogon/go -C src test -count=1 -run '^TestGeneratedFilesUpToDate$' cmd/compile/internal/ssa
./trogon/go -C src test -count=1 -short simd/archsimd
```

Use a separate `GOCACHE` for each experimental revision when the version strings are identical. The cache can reuse code compiled before your change. Update the identifier in `VERSION` before distributing another build of the fork.

## GC mark assists on render threads

To try the fork's GC policy, launch a program built by this fork with `GODEBUG=trogongc=1`. The runtime reads the setting at startup. The default is `0`. Only `1` enables the policy.

When a goroutine pinned with `runtime.LockOSThread` must assist marking, the runtime normally requests at least 64 KiB of work in advance. With this option enabled and less than 64 KiB of background mark credit available, the minimum drops to 8 KiB. The goroutine still pays its full marking debt. The policy preserves `GOGC`, `GOMEMLIMIT`, write barriers and the sweeping algorithm.

The cumulative `/gc/trogon/short-assists:events` counter in `runtime/metrics` records requests with a reduced minimum. Existing credit may satisfy some of them. Compare `/cpu/classes/gc/mark/assist:cpu-seconds` and `/sched/pauses/total/gc:seconds` as well. Only workloads that take this path can benefit directly. Smaller requests can increase the number of assists.

Run this command from the fork root to check both pinned and unpinned threads.

```sh
./trogon/go test -count=1 -run '^Test(TrogonGC|ReadMetricsConsistency|MemoryLimit|MemoryLimitNoGCPercent)$' runtime
```
