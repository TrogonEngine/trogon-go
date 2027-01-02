# Trogon Native

Studio, Harbor and the active SDK use the shared Trogon Go fork. The GPU, platform, audio and Steam modules import [runtime/native](../src/runtime/native/call.go) and its [type descriptors](../src/runtime/native/types/types.go). Production builds use `CGO_ENABLED=0`. A native driver or library still runs in the process and uses its platform calling convention.

## Building and checking

Run from the engine workspace with matching local checkouts. The [launcher](go) selects the shared toolchain. Stock Go lacks this package. Use [local-modules](local-modules) to configure new workspaces. Standalone CI uses the [pinned toolchain action](action.yml). Projects need the same fork and matching backend versions. Run [verify-standalone](verify-standalone) from the shared checkout to detect stale pins with GOWORK disabled.

```sh
F=./forks/trogon-go/trogon
"$F/verify-native"
"$F/verify-standalone"
"$F/go" -C forks/trogon-go/src test runtime/native/...
"$F/go" -C trogon test ./internal/arch ./network/steam/...
"$F/verify-entry" amd64
"$F/verify-entry" arm64
"$F/verify-mobile"
"$F/verify-shared"
"$F/dev-build"
```

The ARM64 execution checks need a native host or QEMU and a glibc sysroot. See [the verification instructions](README.md#native-calls-and-mobile-launchers). Clang and LLD compile separate C test fixtures. The Android preview script also checks ABI layout against the NDK. The production Go binaries do not invoke those compilers.

## Independent implementation

The shared fork now provides its own native implementation. The former GoFFI-derived classifiers, callback code, thread hooks, replay routines and call assembly have been replaced. Production builds use the Go compiler, assembler and linker with cgo disabled. They need neither an external FFI module nor a host C compiler. Go's existing foreign-call scheduler protocol still has names such as `runtime.cgocall`, `_cgo_init` and `go:cgo_import_dynamic`. These are runtime hooks and linker directives. The audit checks for actual cgo source files, the `runtime/cgo` package and external providers.

* [Signature planning](../src/runtime/native/signature.go) validates natural C layouts, classifies scalar and aggregate arguments, and assigns integer registers, floating registers, stack offsets and hidden return pointers. Each call may spill up to 1,024 argument bytes. Unsupported types fail preparation. Descriptors and prepared interfaces must stay immutable.
* [Outbound calls](../src/runtime/native/transfer.go) use a small stack frame for fixed signatures returning void with up to ten consecutive 32-bit or 64-bit integer words, including pointers. ARM64 uses eight integer argument registers. The adapter copies the last two words to the native stack where the ABI provides eight-byte slots. Apple ARM64 keeps the general adapter for stack arguments. On amd64 the adapter copies trailing scalar words to the native stack after six System V registers or four Win64 registers. The Windows stack includes four home slots. The assembly reads every argument before entering the target. It returns the thread error through the normal runtime transition, so it never needs the frame address after a callback. Other signatures use pooled frames outside the goroutine stack. For fixed integer-register inputs and a single 32-bit or 64-bit integer result, the adapter copies the result from that frame directly into the destination after Go resumes. All paths preserve scheduler transitions, callbacks and thread-local error capture.
* [Unix callbacks](../src/runtime/native/receive.go) invert the same transfer plan. Static assembly slots supply an identity and save the incoming registers before entering the Go runtime. Windows uses the system callback support in Go's syscall package.
* [Unix startup](../src/runtime/native/startup.go) binds the fork's pthread provider. The amd64 and arm64 assembly uses the host's signal mask, stack and TLS conventions. The Android app targets API 29 or newer. Windows uses Go's native Windows startup.

### Validation after the rewrite

The [module and package audit](verify-native) passed 13 workspace graph checks and 52 build selections. The local builds preserve Harbor's SDK pin. Exclusions in main modules remove obsolete transitive requirements in older Canvas, UI, SDK and other published manifests. The pinned Studio launcher applies the same exclusions only in its extracted tree. `go mod graph` in the checked workspaces contains neither GoFFI module. A textual search will still find explicit exclusions, checks, historical results and the unused standalone GoFFI repository. Keep the local workspace replacements active until the matching backend revisions are published.

[verify-entry](verify-entry) and [verify-modes](verify-modes) passed on Linux amd64 and on Linux arm64 under QEMU. Separately compiled C oracles check mixed and homogeneous aggregates, by-value copies, hidden return pointers, register exhaustion, variadic floating-point spills, eight-argument replay, callbacks with stack arguments, all 2,000 Unix slots, native threads, stack growth and GC. The regression suite ran 48 million handle calls under GC pressure. Both architectures also passed the complete position-independent native suite at `-gcflags=all=-d=checkptr=2` with GOGC=10. Five shuffled repetitions at each of GOMAXPROCS 1 and 4 on each architecture exercised an additional 9.6 million handle calls.

Prepared compact void calls, bound scalar calls, scope entries and replay use typed input frames. Their assembly trampolines finish reading the frames before the first foreign call, so callbacks can relocate the Go stack. Static entry addresses are resolved once. Tests measure zero allocations per warmed call for these paths with strict pointer instrumentation. Loader requests and general outbound frames still use heap storage because native code can access them after callbacks.

Studio, Harbor and Harbor Studio built for Linux, Windows and macOS on amd64 and arm64. The Android shared library, iOS archives and Linux arm64 shared-library tests passed. These builds and software Vulkan readbacks do not establish execution on mobile devices, macOS, Windows, BSD, physical ARM64, a hardware GPU, a live Steam client or audio devices.

### Wider calls and scalar results

The ten-word case covers vkCmdPipelineBarrier. The scalar path includes vkGetEventStatus and vkGetFenceStatus. The independent fixture checks the two trailing ARM64 slots, negative results, an untouched adjacent word, full-width returns, an ignored result and errno after a callback. See `output/trogon-go/multiple.2GKH5YPL/README.md` for the per-operation timings and controls.

### Eight-word void calls

For vkCmdBindDescriptorSets the two trailing words on Linux amd64 are a 32-bit dynamic offset count and a pointer. With the compact adapter the median CPU recording time fell from 86.30 to 44.50 ns on an RTX 3070 Ti and from 97.24 to 51.76 ns on Mesa Lavapipe. CmdDraw moved from 47.53 to 47.31 ns and from 38.03 to 38.60 ns respectively. These are individual commands with zero Go allocations. Ten alternating process pairs provided 20 measurements of 600,000 calls per version and driver. They measure CPU recording only. The saved results are in `output/trogon-go/wordspill.zMHNJW5L/`.

### Fixed void signatures on 1 January 2027

On a Linux amd64 RTX 3070 Ti with driver 620.85.02 the median time for a prepared CmdDraw fell from 57.09 to 47.61 ns and CmdDrawIndexed from 57.64 to 48.50 ns. Each command crossed the runtime boundary separately. The specialized paths stayed near 36 ns. Ten alternating process pairs provided 20 measurements per version of 240,000 recordings each. A shorter series under concurrent builds was noisy even in the unchanged raw C control. Mesa Lavapipe measured 51.78 to 43.81 ns and 54.00 to 46.12 ns for the prepared calls. The measured wrappers allocated zero Go objects per call.

Harbor already used the specialized immediate adapter. Two ten-second walks per version on the same scene averaged 67.34 and 67.31 FPS with a 72 FPS cap. Mean sampled peak RSS was 5,451 and 5,496 MiB. Two full rebuilds per version averaged 18.11 and 17.76 seconds. These runs do not establish a frame rate, memory or build time benefit. See `output/trogon-go/immediate.PhkVcW3Z/README.md` for the recordings, controls, hardware limitations and verification logs.

### Earlier recording measurements

Linux amd64 Core i7-12700, CPU 8, one Go processor, Mesa Lavapipe with one software worker. Medians of 20 samples of 12,000 recordings. All rows reported zero Go allocations. The C loop lives in a separate fixture library loaded by a cgo-disabled test. The first two rows use `BenchmarkTrogonNativeDraw` and its indexed equivalent. The last three use `BenchmarkTrogonScope`. The scope methods keep the loop in native code and execute each driver call immediately. The benchmarks exclude GPU execution and public encoder validation.

| Method | Draw ns | DrawIndexed ns |
| --- | ---: | ---: |
| Prepared signature | 46.76 | 46.79 |
| Specialized immediate adapter | 25.64 | 26.42 |
| Native scope for one draw | 50.42 | 49.73 |
| Up to 64 draws per native entry | 4.19 | 4.69 |
| Raw C loop | 3.41 | 3.85 |

A separate one-million-call arithmetic test measured a raw C median of 1.49 ns, verified runtime leaf 1.64 ns, borrowed Direct handle 2.24 ns, Fast 8.91 ns and Safe 22.62 ns. The leaf restriction prevents applying these figures to arbitrary Vulkan drivers. Raw samples, build metadata and limitations are in `output/trogon-go/independent.xy2qXcFm/`. The earlier measurements below document prior revisions, including the isolated cgo control.

## Calling and ownership

* Prepare a fixed or variadic signature once. Pass the address of each argument's storage to `native.Call`, including a pointer slot for a pointer argument. Keep descriptors immutable. Use the API's documented result to decide when errno matters.
* On Unix, `Open` owns a closeable reference. Stop workers and release borrowed procedure addresses before closing. The SDK's `LoadLibrary` caches a process-lifetime reference per name on Unix. Windows uses the system loader and releases a handle with `FreeLibrary`.
* The Unix callback table has 2,000 entries per process. Reuse them. Keep Go data alive through each call and pin any memory a native library retains. Batch records carry up to eight integer or pointer words. The caller owns referenced memory through replay.
* [package-native](package-native) checks binary metadata and packages the Go license. Preserve notices in older distributions built before the independent rewrite.

## Historical Vulkan recordings on 1 January 2027

Linux amd64, Intel Core i7-12700, Mesa Lavapipe, one software worker, one Go processor, pinned to CPU 8. Each entry is the median of 18 samples of 12,000 recordings using cached Vulkan procedure addresses. Each mixed test used all six method orders three times after warmup. Every measured path reported zero Go allocations per operation.

| Build and path | Draw ns | DrawIndexed ns |
| --- | ---: | ---: |
| Original mixed control, GoFFI | 71.82 | 74.24 |
| Original mixed control, cgo | 24.64 | 24.79 |
| Original mixed control, direct adapter | 25.14 | 24.83 |
| Migrated mixed control, Native prepared | 72.07 | 75.86 |
| Migrated mixed control, cgo | 24.57 | 25.84 |
| Migrated mixed control, direct adapter | 25.69 | 26.09 |
| Migrated cgo-free, Native prepared | 71.33 | 74.14 |
| Migrated cgo-free, direct adapter | 24.85 | 25.13 |

The last two rows are a separate run of the ordinary benchmark. The cgo controls use isolated test overlays and the fork's underlying Go binary with cgo enabled. The migrated control needs internal linking on this Linux host. External linking of that mixed test failed on dynamic loader relocations. Neither control ships. Pixel readback matched for direct, prepared, indexed and batched draws, including the cgo overlay.

Set `TROGON_NATIVE_CALLS=1` for the specialized immediate-draw adapter on Linux amd64 or arm64. The general prepared path remains the default. The direct adapter reduced the measured per-call time by about 65–66% compared with prepared dispatch. These measurements cover CPU command recording only. They do not estimate frame rate, GPU execution, build time or total application memory.

## Validation limits

The Linux amd64 and emulated Linux arm64 fixtures verified all callback slots, mixed registers, variadic stack values, indirect results, batch order, errno, nested calls, GC and callbacks from pthreads. Desktop Studio and Harbor cross-built for Linux, macOS and Windows on amd64 and arm64. Browser headless built for js/wasm. FreeBSD and NetBSD amd64 and arm64 linked the standalone loader example.

The signed Android arm64 test APK passed signature and 16 KiB alignment checks. The iOS device and simulator archives passed constructor and export checks. An additional Mach-O smoke link allowed unresolved Apple framework symbols. Xcode final linking, signing and execution remain unverified. No physical GPU, Android or iOS device, live Steam client or audio hardware was exercised. The original DMA-BUF test attempted export on an import-only Lavapipe device and received −2 from `vkAllocateMemory`. The Linux test now queries the buffer capabilities before allocation. On this driver DMA-BUF reports 0x4 (import) and opaque FD reports 0x6 (import and export). The real opaque FD export passed. The DMA-BUF round trip requires a driver advertising both bits and remains unverified here. The generated properties wrapper also runs against a native callback with a signed descriptor, a negative error and a write after GC. The test keeps opaque FDs out of [vkGetMemoryFdPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryFdPropertiesKHR.html).

## Historical isolated cgo and raw C comparison

The same Linux amd64 Lavapipe fixture recorded 12,000 draws per sample, 20 samples per method. The measurement order rotated and reversed. A C loop called the same cached Vulkan function pointer for each draw, with one cgo entry for the entire loop. Disassembly confirmed both indirect calls inside the loops. The test submitted the work outside the timer and checked matching pixels separately. All five measurements used the same isolated test binary, explicit loops and zero reported Go allocations per draw.

| Median CPU ns per recording | Draw | DrawIndexed |
| --- | ---: | ---: |
| C loop | 3.52 | 4.00 |
| Trogon Native replay of prebuilt records | 6.08 | 7.33 |
| cgo per draw | 23.71 | 24.10 |
| Trogon Native direct per draw | 24.72 | 24.93 |
| Trogon Native prepared signature per draw | 69.44 | 70.93 |

The median paired difference between immediate direct dispatch and raw C was 21.03 ns for Draw and 20.88 ns for DrawIndexed. The direct adapter retains the Go runtime's system-stack switch, scheduler and callback bookkeeping. The difference includes the wrapper and the different loop implementations. It is not an isolated timing of the stack switch.

Prebuilt replay excludes building the record array. A separate cgo-free run of BenchmarkDrawBatch included command list construction per draw and flushing a reused list. At 256 draws per flush, held Draw took 11.94 ns per draw versus 26.88 ns immediate, using the median of 12 runs of 512 groups. This benchmark uses the ordinary Go loop and includes the cost of recording each draw into the list. The list itself was allocated before timing.

The local experiment is saved under `output/trogon-go/cgo.si2HcNgW/`. Run `raw/compare.py` from the engine root with the sibling `after/` fixtures present. The summary, individual samples, correctness result, loop disassembly and command list measurements are in raw/summary.csv, raw/rounds.log, raw/correctness.log, raw/loops.asm and raw/cmdlist.log.

## Immediate calls and native draw scopes

Linux glibc amd64 and arm64 support the following opt-in builds. The mobile and other desktop paths keep their existing behavior. Production builds still use `CGO_ENABLED=0`. The C source in [modes.c](nativeentry/testdata/modes.c) is an independent test fixture.

| `TROGON_NATIVE_CALLS` | Build tags added | Vulkan render passes |
| --- | --- | --- |
| 0 or unset | None | Prepared calls and existing held passes |
| 1 | `trogonnative` | Specialized immediate calls, held passes still eligible for replay |
| single | `trogonnative,trogonimmediate` | Individual render and compute calls using prepared signatures and dedicated draws |
| 2 | `trogonnative,trogonimmediate,trogonwords` | Immediate calls with generated argument frames and core's separate transit path for resource barriers |

The launchers `dev-build`, `harbor` and `bench-harbor build` apply these flags. With the Go wrapper alone, pass the tags explicitly. Modes `single` and `2` change render pass planning. They can cost more when replay was profitable. Both issue compute commands individually, including storage barriers. All tagged configurations keep the full scheduler and callback transition on ordinary Vulkan calls.

### Generated Vulkan calls

With a matching GPU checkout, `trogonwords` specializes 42 fixed signatures in the generated Vulkan bindings. The generator writes the arguments directly into a [RegisterCall](../src/runtime/native/scope_linux.go) for up to six words, an [EightCall](../src/runtime/native/eight_linux.go) for seven to eight and a [VoidCall](../src/runtime/native/words_linux.go) for nine to ten. Each command still crosses the runtime individually on the calling thread. No driver code runs on the goroutine stack. Typed pointer arguments keep their existing heap escape and lifetime guards. Never use these unchecked frames for floating-point arguments, variadic calls or unknown signatures.

The generator checks the complete argument shape against the Vulkan registry. Signatures returning VkResult keep the signed status and missing-entry handling. Queue submission, command buffer setup and synchronization use the same scheduler-aware transition as immediate draws. The runtime entry's internal name is `runtime.cgocall`. It switches to the system stack without a cgo-generated adapter or a dependency on `runtime/cgo`.

To isolate the change, compare the same immediate build with and without `trogonwords`. The default build and mode 1 keep their previous dispatch. Use [bench-native](HARBOR_BENCHMARK.md#individual-native-calls) to compare the two builds on the same workload. The optional [scalar result adapter](SCALAR.md) is a separate experiment.

On Linux amd64 with an RTX 3070 Ti, median CPU time fell by 6.0–35.6% across eight individual commands. Each variant had 20 samples of 300,000 calls per operation. The generated `Commands.CmdDraw` went from 88.59 to 72.51 ns. The separate specialized `CmdList.Draw` path was outside this comparison. The reset, begin and end sequence on an empty command buffer went from 1,157.5 to 987.95 ns per cycle, using 12 samples of 20,000 cycles and three individual calls per cycle. These driver measurements do not predict FPS.

### Single calls

[Handle4 and Handle5](../src/runtime/native/handle_linux.go) call fixed void functions. Handle4 takes a native handle and four uint32 arguments. Handle5 takes a handle, three uint32 arguments, a signed int32 offset and a final uint32 argument. Select the mode at bind time.

* **Safe** supports blocking and callbacks. Choose it for drivers, unknown call graphs and any procedure that might reenter Go.
* **Fast** switches to the system stack and retains the Go processor. The entire call graph must be short, bounded, nonblocking and unable to call Go. A hidden lock, callback or instrumentation hook can stall GC or crash the process.
* **Direct** uses a register jump on the goroutine stack. Supply the exact readable function size through its return instruction, up to 128 bytes. The [amd64](../src/runtime/trogon_leaf_linux_amd64.go) and [arm64](../src/runtime/trogon_leaf_linux_arm64.go) validators allow a small set of straight-line integer operations, handle-relative accesses and a final return. Unsupported code fails binding. Keep the code immutable and the native handle valid for each accessed byte. The validator cannot check the symbol's true signature, pointer lifetime, permissions or bounds. Use only audited leaf routines. Never jump directly to a Vulkan driver.

Prefer `lib.BindHandle4("name", native.Safe, 0)` or its Handle5 equivalent. A bound call protects the library through return and reports false after close. The package-level binders and the low-level `runtime.TrogonVerifyLeaf` borrow the address. The caller must prevent library unload for their full lifetime. A bad extent can fault even during binding. Fast and Direct reject the package's callback trampolines. They cannot detect every indirect path to Go.

Use native-owned memory and integer handles throughout these APIs. A Go pointer hidden in a uintptr does not keep an object alive or follow a moving stack. GC cannot repair incorrect native pointers or recover an invalid call. The normal runtime transition supports GC and stack growth during registered callbacks. Fast and Direct depend on reaching the next safe point promptly. Neither path should block, panic across the boundary, unwind the Go stack or retain Go memory.

### Native scopes

`lib.BindScope("render")` binds a native function returning int32 and taking six uintptr words. `scope.Run([6]uintptr{…})` makes one full runtime transition on the calling thread. The routine may branch, issue calls, wait and invoke registered callbacks before returning. The library remains open across nested calls and callbacks. Concurrent close returns `native.ErrBusy`. A later call after close returns `native.ErrClosed`. The raw `native.RunScope` variant borrows code and data. Use a native entry point, never a Go closure.

For the public GPU API, bind once and use an active Vulkan pass after setting its pipeline and resources. The parameter values below use the fixture's convention of seven draws and a non-indexed draw selector.

```go
entry, err := lib.BindScope("render")
if err != nil {
    return err
}
status, ran := pass.RunVulkanDrawScope(entry, 0, 7, 0, false)
if !ran {
    // Check encoder validation and use ordinary draws on a supported fallback.
} else if status != 37 {
    // This routine ran and may have already emitted draws. Do not retry.
}
```

The native argument order is context, VkCommandBuffer, vkCmdDraw, vkCmdDrawIndexed, a and b. The indexed address is zero unless the last Go argument is true and index state validates. The encoder checks pipeline and binding state and flushes pending bind groups. Held passes, pending commands, ended passes and unsupported backends refuse entry. The native routine owns per-draw bounds and must preserve the pass state, avoid reentering the encoder and discard all borrowed handles on return. A true result means the routine ran, including negative application statuses.

Each driver call happens immediately. The routine can observe one result before choosing the next call. No command array is built or replayed. A Go loop issuing independent calls still pays one transition per call. The only automatic use of a scope here is the scalar fallback for a span of indirect draws when the device cannot issue the span as one multi-draw. Applications can supply their own native routines through the public method.

### Earlier scope measurements on 1 January 2027

Linux amd64, Core i7-12700, CPU 8, one Go processor, Lavapipe with one software worker. Medians of 20 samples per method. All paths reported zero Go allocations per operation. Native allocation and application frame time were outside these measurements.

| One arithmetic call, 1,000,000 per sample | ns per call |
| --- | ---: |
| Raw C indirect call | 1.58 |
| Verified runtime leaf | 1.55 |
| Borrowed Handle4 Direct | 2.14 |
| Borrowed Handle4 Fast | 8.84 |
| Borrowed Handle4 Safe | 22.56 |

The same C function updated a volatile native counter on each invocation. Each test checked the final value. Verification and symbol lookup ran outside timing. Library-owned handles also pay for concurrent close protection. The small difference between raw C and the verified leaf falls within sample variability.

| Vulkan recording, 12,000 draws per sample | Draw ns | DrawIndexed ns |
| --- | ---: | ---: |
| C loop calling a cached pointer | 3.50 | 3.77 |
| Go immediate call through CmdList | 26.02 | 26.75 |
| Native scope for each draw | 50.54 | 48.97 |
| Native routine issuing up to 64 draws per entry | 4.02 | 4.83 |
| Native routine issuing 12,000 draws per entry | 3.34 | 3.89 |

The C control and scope used the same driver procedures. The C control crossed into native code once per sample. The Go immediate path performed one full runtime transition per draw. Scope timings include the protected entry and native decision logic. Recording excludes GPU submission, queue execution and public encoder validation. These are separate cgo-free measurements from the isolated cgo comparison above. Opening a separate scope for one draw was slower than ordinary Go dispatch. Near-C Vulkan costs required keeping control in native code for multiple calls.

### Reproducing and validation

```sh
F=./forks/trogon-go/trogon
TROGON_LIVE_SDK=1 TROGON_NATIVE_CALLS=2 "$F/dev-build"
"$F/verify-native"
TROGON_TEST_VULKAN=1 TROGON_BENCH_MODES=1 "$F/verify-modes" amd64
"$F/verify-modes" arm64
```

[verify-modes](verify-modes) uses Clang and LLD for the standalone fixture. Set `CLANG` and `LLD` as needed. Cross-execution on amd64 needs `TROGON_QEMU` and `QEMU_LD_PREFIX` for Linux arm64 glibc. The script runs the complete native suite normally and again in a position-independent executable with `-gcflags=runtime/native=-d=checkptr=2`. Timings use the ordinary binary. Set `TROGON_TEST_VULKAN=1` for the pixel and file descriptor tests on a local driver. Use native hardware for timings.

The local package under `output/trogon-go/scope.X72iNtvs/` includes raw samples, `summary.csv`, disassembly, build metadata and test logs. GC stress covered 48 million calls across amd64 and emulated arm64 with GOGC=10 and one or four processors. A separate amd64 run under CPU profiling covered another 48 million calls. Tests exercised register order, signed offsets, rejected instructions, stack growth, reentry, concurrent close and use after close. A borrowed-address crash during early testing led to the protected Scope API. The borrowed contract still requires external lifetime management.

Lavapipe passed pixel comparisons for indexed, ordinary and alternating draws and a public two-pass readback. The driver lacks DMA-BUF export support for the tested transfer buffer. No physical GPU, Vulkan validation layers or native ARM64 hardware were available for this run. The stress runs provide evidence for the tested code paths only.
