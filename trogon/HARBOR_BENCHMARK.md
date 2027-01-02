# Measuring the Harbor walk

To isolate the compiler's [three-row transform pass](FAST_PATHS.md#three-row-transforms), build two packages with `TROGON_AFFINE=0` and `TROGON_AFFINE=1`. Keep `TROGON_APPEND`, the PGO profile and all other options identical. The recorded renderer flags in `flags.txt` include `trogonaffine=1` only in the enabled build.

## Try the live build

From the multi-repository workspace root, run the updated game in your desktop session. The launcher supplies the delivery route, time of day, TAA and 72 FPS cap. The report path must be new. Use the installed fork compiler for the build.

```sh
report=$(mktemp -d "$PWD/output/harbor/desktop.XXXXXXXX")
TROGON_LIVE_SDK=1 ./forks/trogon-go/trogon/harbor \
    -gpu-culling shadows -sea-seed 0 -swapchain-pacing=true -gc-window 0s \
    -duration 10s -walk-report "$report/frames.json"
```

The launcher uses the game's workspace by default. Set `TROGON_LIVE_SDK=1` to use the sibling SDK. The benchmark selects that SDK by default because the original game export lacks the depth counters needed for scoring. With the reorganized SDK, a temporary Go build overlay adjusts only the game's SDK import paths. It leaves the game and its pinned workspace unchanged. Set `TROGON_LOCKED=1` separately to measure direct handoffs between goroutines bound to OS threads. Use `-gpu-culling both` to include adaptive camera culling. The default benchmark uses shadow culling and the ordinary scheduler.

## Compare frozen packages

`TROGON_LANES` selects the cloth compiler pass at build time. Use `1` for the default straight-line forwarding, `2` to also forward across branches or `0` to disable both. Build a separate package for each setting. Check the flags in each package, hold the PGO profile and budget constant and alternate the run order. The walk includes scheduling, submission and GPU work, so a faster solver alone cannot establish an improvement in frame time.

Run from the TrogonEngine root. The Linux reference uses KWin's virtual Wayland backend, a discrete NVIDIA Vulkan adapter, 20 logical CPUs, normal priority and the shared Go fork. Reserve room for two Harbor binaries, a compiler cache and the temporary build directory. Use new output directories for each build.

```sh
F="$PWD/forks/trogon-go/trogon"
GOWORK=off GOEXPERIMENT='' "$F/go" -C forks/trogon-go/src install cmd/compile
GOWORK=off "$F/go" -C forks/trogon-go/src test -short -count=1 -run '^TestTrogonAppend$' cmd/compile/internal/test
GOWORK=off "$F/go" test "$F"/walkscore/*.go
out=$(mktemp -d "$PWD/output/harbor/walk.XXXXXXXX")
TROGON_APPEND=0 "$F/bench-harbor" build "$out/control"
TROGON_APPEND=1 "$F/bench-harbor" build "$out/candidate"
cmp "$out/control/sources.txt" "$out/candidate/sources.txt"
```

The runner verifies the selected SDK and the local platform and GPU forks. It hashes the contents of an exported SDK even when the export has no Git metadata. It checks the standalone audio fork only when the selected packages import it. The live SDK keeps its audio drivers in `audio/drivers`. The shared Go fork supplies runtime/native. Each package records Git heads, digests of tracked changes, hashes of untracked files, toolchain hashes, resolved modules and binary metadata. A build fails on source drift. A walk checks the frozen package, compiler and reference stage. Keep those files together. The [CPU load program](walkload/main.go) matches the original reference and runs only during a loaded benchmark.

Run the walks sequentially without other benchmarks. Complete the idle and loaded series separately. Use at least two blocks for screening, then five for qualification.

```sh
for workers in 0 20; do
    for block in 1 2; do
        "$F/bench-harbor" run "$out/control"   "w$workers-$block-a" "$workers" shadows
        "$F/bench-harbor" run "$out/candidate" "w$workers-$block-b" "$workers" shadows
        "$F/bench-harbor" run "$out/candidate" "w$workers-$block-c" "$workers" shadows
        "$F/bench-harbor" run "$out/control"   "w$workers-$block-d" "$workers" shadows
    done
done
```

Use `off`, `camera` or `both` in the last argument to test the other visibility paths. A request for an inactive GPU path fails validation. The default scheduler uses `trogonlocked=0`. Test `TROGON_LOCKED=1` and `2` separately. Leave GC enabled. A profiled run should be separate from a scored run. To profile just the timed part of a live game, use `-duration 10s -walk-cpu-profile NEW_FILE` instead of `-walk-report NEW_FILE`.

The camera follows the delivery route at 1920 × 1080 with TAA, 1536-pixel reflections, a fixed sea seed and no adaptive resolution. The cap is 72 FPS. `frames.json` keeps every interval after the first present. `score` checks the monotonic interval against the 60 Hz budget, including startup hitches after warm-up. A successful process exit means a valid measurement. Check the late count to determine whether the run met the budget. The virtual compositor measures application pacing only.

The interval ending at present N includes updates through acquisition, draw including pacing, and present plus event handling. Acquire and draw cross threads as Unix timestamps, so the stage sum can differ slightly from the monotonic interval. `ShadowValid` covers both camera and shadow counters. The final interval can lack these counters after teardown. Depth passes count render passes, layers count projections and dispatches count GPU compute commands. Candidates describe inputs before rejection. Reading them requires no GPU synchronization.

## Attribute a missed deadline

Use a live build with the submission probe. Keep traces separate from scored runs. The host mode samples the update and render threads. The GPU mode also enables delayed pass timestamps, which can increase submission time.

```sh
TROGON_WALK_TRACE=host "$F/bench-harbor" run "$out/control" host 20 shadows
TROGON_WALK_TRACE=gpu  "$F/bench-harbor" run "$out/control" gpu  20 shadows
```

For an interactive capture, add `-walk-trace host` or `-walk-trace gpu` to the live launch command with `-walk-report`. Without the trace option, no scheduler samples or GPU timestamp queries are requested by the report.

Each interval can include a `Trace` with extract, throttle, encode and submit durations. Linux samples per-thread CPU execution and runnable wait from `/proc/thread-self/schedstat`. Read these counters only when `CPUValid` is true. If a thread changed, counters were unavailable or the OS lacks support, use wall time only. The sampled spans cover part of the interval. Runnable time is already included in wall time. `AfterSubmitNS` includes any pacing before the draw callback returns.

GPU samples are joined by frame ID. A missing sample, `Incomplete` or `Error` means the duration is unknown. The last frame can be missing at shutdown. The sum of timed passes can overlap CPU work and omits time outside the queries. The scorer reports coverage and counts only complete GPU results.

## Compare a profile-guided build

First capture a representative CPU profile in a separate run after lighting warm-up. Use the same workload and settings as the comparison. The example below runs in a desktop session.

```sh
TROGON_LIVE_SDK=1 "$F/harbor" -gpu-culling shadows -sea-seed 0 \
    -swapchain-pacing=true -gc-window 0s -duration 10s \
    -walk-cpu-profile "$out/train.pprof"
"$F/bench-harbor" build "$out/plain"
TROGON_PGO="$out/train.pprof" "$F/bench-harbor" build "$out/guided"
cmp "$out/plain/sources.txt" "$out/guided/sources.txt"
```

Use an absolute path for `TROGON_PGO`. The runner copies the profile to `walk.pprof` inside the package, passes that copy to Go and includes it in the manifest. An unset variable selects `-pgo=off`. Repeat the interleaved walks above with the plain and guided packages, leaving tracing off. Validate image quality separately.

Optionally set `TROGON_PGO_BUDGET=320` with the same training profile to limit the compiler's extra inlining allowance for hot calls. The value is a compiler cost, independent of machine instruction counts. The runner applies it to Trogon modules and repeats it alongside the renderer and cloth flags so package overrides retain their other settings. Without this variable Go uses its usual profile-guided inlining budget.

### Check code growth

Use the fork's disassembler on the two benchmark binaries. Keep the same symbol pattern for both listings.

```sh
symbols='github.com/trogonengine/.*\.(drawCasters|prepareInstances|Project|clearPanel|step|submit|flushBatch)$'
for variant in plain guided; do
    GOWORK=off "$F/go" tool objdump -s "$symbols" "$out/$variant/harbor" > "$out/$variant.asm"
done
GOWORK=off "$F/go" test "$F"/hotcode/*.go
GOWORK=off "$F/go" run "$F/hotcode/main.go" "$out/plain.asm" "$out/guided.asm" > "$out/code.csv"
```

`hotcode` counts disassembled instructions, calls, bounds panic calls, slice growth calls and instructions with explicit stack references. Missing symbols have blank cells. They can be inlined, renamed or eliminated. A stack reference can be an argument access or an address calculation. A bounds panic call marks a failure path. Compare runtime profiles and presentation intervals before attributing an increase in execution time to larger functions.

## Direct append experiment

`TROGON_APPEND=1` enables direct struct literal placement for the renderer in the launchers. Mode 2 logs matches and mode 3 also explains skipped candidate moves. The baseline remains 0. The compiler handles pointer-free, 16–128 byte struct literals with a unique compiler temporary, an explicit zero, and at most eight scalar stores. It checks all address uses, the growth branch and dominance. It keeps the original values and writes the result only after the capacity check. Named values, escaped storage and pointer fields keep the ordinary path.

```sh
TROGON_LIVE_SDK=1 TROGON_APPEND=3 "$F/harbor" -check-stage
"$F/go" tool objdump -s 'render\.\(\*Renderer\).drawCasters$' "$out/candidate/harbor"
"$F/go" -C trogon test -short -run '^TestSphere' -bench '^BenchmarkSphereFrustum$' -benchmem ./core/vec
```

The frustum benchmark amortizes preparation over repeated ranges. End-to-end timings include preparation. The portable reference remains available with `GOEXPERIMENT=''`.

## Individual native calls

Use a matching GPU checkout and the shared Go fork. The comparison keeps both render and compute passes immediate. An occlusion pass can defer recording until its query resets are known, but each deferred driver command still receives its own runtime transition. The control uses the same fixed draw adapters as the candidate. Only the generated argument frames change. Keep other workloads off the machine during scored walks.

```sh
F="$PWD/forks/trogon-go/trogon"
out=$(mktemp -d "$PWD/output/harbor/native.XXXXXXXX")/comparison
"$F/bench-native" build "$out"
"$F/bench-native" run "$out" 5
"$F/bench-native" report "$out" 5
```

Each block uses ABBA or BAAB in alternating order. Five blocks give ten walks per build and load condition, 40 walks in all. The 20-worker series deliberately loads the full reference CPU. The report uses the median of each per-walk metric. Peak RSS in MiB covers the Harbor process including startup. Allocation volume is Go heap traffic per interval in the timed walk. It differs from retained memory.

Use `TROGON_WALK_CALLS` with `bench-harbor build` to isolate the two switches. All four combinations require a current local GPU module and Linux amd64 or arm64.

| Value | Dedicated draw adapters | Generated argument frames |
| --- | --- | --- |
| generic | off | off |
| draws | on | off |
| words | off | on |
| both | on | on |

The fixed 72 FPS cap remains the default. Keep uncapped comparisons separate and profile in a separate session. The CPU profile covers timed play after warm-up. Traces and CPU profiles are mutually exclusive.

```sh
TROGON_WALK_FPS=0 "$F/bench-harbor" run "$out/draws" uncapped 0 shadows
TROGON_WALK_FPS=0 "$F/bench-harbor" run "$out/both" uncapped 0 shadows
TROGON_WALK_FPS=0 TROGON_WALK_PROFILE=1 "$F/bench-harbor" run "$out/both" cpu 0 shadows
GOWORK=off "$F/go" tool pprof -top "$out/both/harbor" "$out/both/cpu/play.pprof"
```
