# Reducing instruction counts in Trogon hot paths

The compiler matches operations in static single assignment (SSA) form. The expression and its indices determine whether a rule applies. The matrix pass can recognize functions with any name. The launcher limits the experiment to `mgl32` so the rest of the game stays at baseline.

## Matrix multiplication

The [trogonMatrix pass](../src/cmd/compile/internal/ssa/trogonmatrix.go) looks for a single basic block with two arguments and one result, all passed by value. The left matrix has 16 column-major `float32` elements. The second argument and the result each contain 4, 8, 12 or 16 elements. One four-component column represents a vector.

For each output column, the compiler reads four coefficients and broadcasts each one across four lanes with `PSHUFD` using `0x00`, `0x55`, `0xaa` and `0xff`. Four `MULPS` and three `ADDPS` instructions compute four dot products in the original addition order. One `MOVUPS` stores the entire column. All output columns reuse the four columns of the left matrix.

These instructions require only SSE2 on amd64. The program can run without AVX2. At `GOAMD64=v3` and `v4`, the pass leaves the original code in place when the compiler can fuse multiplication and addition. If the simulation already uses `TROGON_NOFMA=1`, the pass can run at these levels too. Test any change in rounding policy separately.

A call, an external pointer access, a different index, regrouped additions or an extra write causes the matcher to bail out before changing the graph. The ABI stays the same.

## Vector components across branches

The cloth solver updates both endpoints of a constraint conditionally. A later read of a temporary vector can force the compiler to write its components to the stack and load them again. With `-d=trogonlanes=2`, the compiler can instead select a component from the incoming values at a branch join using a scalar SSA phi. The arithmetic and indexing checks stay in place.

The pass handles constant offsets in local, non-address-taken arrays of two to four floats. Every predecessor must supply a compatible value. The search stops at unresolved aliases, calls and loop back edges. Writes through a slice argument cannot overlap a private local in this frame. This exception applies only to a direct argument, never to a slice constructed from a local. The search examines up to two nested joins with two to four inputs each, 24 memory operations per straight path and 96 operations in total per load.

Use `-d=trogonlanes=3,ssa/check/on` for compiler diagnostics. Run `./trogon/go test -run '^TestTrogonLanes$' cmd/compile/internal/test` from the fork to exercise aliasing, loops, out-of-range indices and both 64-bit code generators. Compare code and timings with mode 1 before changing any launcher defaults.

## Find matches

Use `-d=trogonmatrix=2` to list recognized products during compilation. Level 1 applies the same transformation silently. For a quick check, build just the math library from the workspace root.

```sh
fork="$PWD/forks/trogon-go"
work="$fork/trogon/harbor.work"
if [ -f "$PWD/harbor/go.work" ]; then work="$PWD/harbor/go.work"; fi
GOWORK="$work" GOAMD64=v1 "$fork/trogon/go" -C harbor build \
    -gcflags='github.com/go-gl/mathgl/mgl32=-d=trogonmatrix=2,ssa/check/on' \
    github.com/go-gl/mathgl/mgl32
```

For `Mat4.Mul4`, the diagnostic reports that 16 `MULPS` and 12 `ADDPS` instructions replace 112 scalar arithmetic operations. Inspect the final binary to include loads, shuffles, copies and the return instruction in the count.

## Inspect the generated code

Build the fork first, then run these commands from the workspace root. Both binaries use the same source tree and a temporary output directory.

```sh
fork="$PWD/forks/trogon-go"
work="$fork/trogon/harbor.work"
if [ -f "$PWD/harbor/go.work" ]; then work="$PWD/harbor/go.work"; fi
out=$(mktemp -d)
for mode in 0 1; do
    GOWORK="$work" GOAMD64=v1 "$fork/trogon/go" -C harbor build \
        -buildvcs=false -gcflags="github.com/go-gl/mathgl/mgl32=-d=trogonmatrix=$mode,ssa/check/on" \
        -o "$out/harbor-$mode" .
    "$fork/trogon/go" tool objdump -s 'mgl32.Mat4.Mul4$' "$out/harbor-$mode" > "$out/mul-$mode.asm"
    awk '/^TEXT/ {found=1} /^  / {n++} END {if (!found) exit 1; print n}' "$out/mul-$mode.asm"
done
grep -E 'PSHUFD|MULPS|ADDPS' "$out/mul-1.asm"
GOWORK=off "$fork/trogon/go" -C "$fork/src" test -count=1 -run '^TestTrogonMatrix$' cmd/compile/internal/test
```

The static count includes the return instruction. To measure runtime cost, alternate builds on a fixed core with the same inputs and record the median of several runs. Repeat the Harbor walk with the same resolution, lighting, camera, frame cap and background load. Record the number of frame intervals above 16.67 ms, the 99th percentile and the maximum.

## Develop a fast path

1. Find the cost in the game profile. Use `go tool pprof -list` to locate source lines and `go tool objdump` to identify conversions, stack copies and arithmetic.
2. Inspect SSA before machine lowering with `-d=ssa/dse/dump=Mat4.Mul4`. Check memory dependencies, offsets and operation order. The optimizer may swap operands of commutative operations.
3. Validate all preconditions before changing the graph. Reuse backend operations where possible. When adding instructions, edit the rules in `src/cmd/compile/internal/ssa/_gen`, regenerate the files and check register constraints.
4. Test the intended pattern and near matches that require the fallback. Include zeros, subnormals, infinities, NaNs and cancellation. Compare finite results bit for bit and check NaN classification.
5. Rebuild the compiler with `GOEXPERIMENT='' ./forks/trogon-go/trogon/go -C forks/trogon-go/src install cmd/compile`. Use separate caches when comparing compilers with the same version string. Verify the instructions in the final binary and repeat the timing measurements.
