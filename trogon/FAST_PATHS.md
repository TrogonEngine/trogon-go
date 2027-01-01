# Reducing instruction counts in Trogon hot paths

The compiler matches operations in static single assignment (SSA) form. The expression and its indices determine whether a rule applies. The matrix pass can recognize functions with any name. The launcher limits the experiment to `mgl32` so the rest of the game stays at baseline.

## Matrix multiplication

The [trogonMatrix pass](../src/cmd/compile/internal/ssa/trogonmatrix.go) looks for a single basic block with two arguments and one result, all passed by value. The left matrix has 16 column-major `float32` elements. The second argument and the result each contain 4, 8, 12 or 16 elements. One four-component column represents a vector.

For each output column, the compiler reads four coefficients and broadcasts each one across four lanes with `PSHUFD` using `0x00`, `0x55`, `0xaa` and `0xff`. Four `MULPS` and three `ADDPS` instructions compute four dot products in the original addition order. One `MOVUPS` stores the entire column. All output columns reuse the four columns of the left matrix.

These instructions require only SSE2 on amd64. The program can run without AVX2. At `GOAMD64=v3` and `v4`, the pass leaves the original code in place when the compiler can fuse multiplication and addition. If the simulation already uses `TROGON_NOFMA=1`, the pass can run at these levels too. Test any change in rounding policy separately.

A call, an external pointer access, a different index, regrouped additions or an extra write causes the matcher to bail out before changing the graph. The ABI stays the same.

## Grouped index order

With the `trogonorder` build tag, [slices.NewTrogonGroupOrder](../src/slices/trogon_group_order.go) constructs a reusable sorter for packet indices. Each index belongs to a numbered group. The caller supplies a comparison for the group keys. Equal keys are ordered by group number and indices within a group retain their input order.

```go
order := slices.NewTrogonGroupOrder(cmp.Compare[uint64])
keys := []uint64{7, 3}
membership := []int32{0, 1, 0}
packet := []int32{4, 6, 9}
order.Sort(packet, keys, membership) // packet is now [6, 4, 9]
end := order.GroupEnd(0)             // the first batch ends at 1
```

Use the same sorter for subsequent frames. It compares private copies of all three inputs before copying the previous output. If just membership or packet indices change, it repeats the counting and placement steps. When keys change, the sorter compares them again. An unchanged group count lets it start from the previous permutation. A change in the number of groups rebuilds the permutation from scratch.

The comparator must depend only on key values. It must treat equal keys as interchangeable. The fast equality check uses the architecture's byte comparison only when the Go type descriptor permits bitwise equality. Other keys use ordinary Go equality. The cache stores no hash and makes no assumption about unchanged slice addresses.

The sorter retains storage for the largest frame seen. Each packet index needs three int32 slots, and each group needs one key and two integers, plus slice capacity and bookkeeping. Use a separate sorter for each independent stream and discard it when the stream ends. Measure workloads with frequent changes separately from steady scenes.

## Three-row transforms

The [affine pass](../src/cmd/compile/internal/ssa/trogonaffine.go) looks for three rows of a column-major transform. A point includes translation and a direction omits it. A caller can receive a three-float array or three scalar results, optionally followed by a separate result such as scale.

```go
func point(m *[16]float32, p [3]float32) [3]float32 {
    return [3]float32{
        m[0]*p[0] + m[4]*p[1] + m[8]*p[2] + m[12],
        m[1]*p[0] + m[5]*p[1] + m[9]*p[2] + m[13],
        m[2]*p[0] + m[6]*p[1] + m[10]*p[2] + m[14],
    }
}
```

On AMD64 each matrix column fits in one unaligned 16-byte load. The compiler broadcasts the three scalar coefficients, then computes the rows together with three `MULPS` and either two or three `ADDPS` instructions. The fourth lane is discarded. No input vector padding is needed. Returning an array writes eight bytes and then four bytes.

If the same function computes squared axis lengths for a bounding sphere, the pass can reuse each loaded column. For example, it computes `m[0]*m[0] + m[1]*m[1] + m[2]*m[2]` with one packed multiply and two scalar adds. It sums the first three squares in order and ignores the fourth. All three squares must come from the same matrix column and memory version as the transform. The compiler can look past up to three direct writes to local float32 temporaries from inlined bit conversions. It stops at calls and writes through pointers.

The matcher requires a checked pointer to a complete 16-float matrix, matching coefficients and consistent memory versions for each column. It preserves the order of the additions. Reordered sums, short matrices, mixed lanes and incompatible writes fall back to the normal compiler. The pass stays off on other architectures, with soft floats or with optimization disabled. On AMD64 v3 and v4 it also stays off if the compiler could use fused multiply-add.

From the TrogonEngine root, rebuild the compiler, check the generated instructions and compare five paired samples on 4,096 points per operation.

```sh
fork="$PWD/forks/trogon-go"
GOWORK=off GOEXPERIMENT='' "$fork/trogon/go" -C "$fork/src" install cmd/compile
GOWORK=off "$fork/trogon/go" -C "$fork/src" test -count=1 -run '^TestTrogonAffine$' cmd/compile/internal/test
"$fork/trogon/bench-vectors" --compiler-only "$PWD/output/trogon-go"
```

The benchmark writes `affine-0.txt` and `affine-1.txt` in the results directory. Set `TROGON_AFFINE=2` with `dev-build`, `harbor` or the fork's Go wrapper for compiler diagnostics. Use level 1 for performance comparisons. Only the renderer package receives the flag. Existing settings for append, the vector passes and floating-point contraction are preserved.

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
