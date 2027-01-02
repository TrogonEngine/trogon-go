# Single native results

The optional `trogonscalar` build tag changes the prepared `runtime/native.Call` path for fixed integer and pointer signatures that return a single 32-bit or 64-bit word. This also covers eligible bindings in platform, audio and Steam without changing their signatures. No application needs a new compiler flag or syntax.

The signature planner rejects variadic calls, floating-point values, aggregates as results and arguments beyond the platform register limit. These calls keep the full adapter. The compact path has eight argument slots and one entry address. The runtime keeps the frame in a separate pool, off the movable Go stack. The adapter stores the result into the first slot before it reads the thread's OS error. The caller copies exactly the declared result width after the transition. Blocking and callback behavior is unchanged.

The default build keeps the existing implementation. Treat the tag as experimental outside Linux until the specific OS, architecture and library have been tested. Windows checks must cover the last-error slot. Unix checks must cover errno.

## Local checks

From the Go fork, run `LLD=ld ./trogon/verify-entry` on Linux. It runs the scalar checks with both tag sets under strict pointer checks. To measure the return path on the host, compile the independent test fixture once. This fixture is separate from the Go executable.

```sh
dir=$(mktemp -d)
clang -ffreestanding -fPIC -O2 -Wall -Werror -c trogon/nativeentry/testdata/modes.c -o "$dir/modes.o"
ld -shared -o "$dir/modes.so" "$dir/modes.o"
for tags in trogonnative trogonnative,trogonscalar; do
    TROGON_MODES_LIBRARY="$dir/modes.so" GOWORK=off ./trogon/go -C src test \
        -tags="$tags" -run '^TestMode(VoidRegisters|ScalarConcurrency)$' \
        -bench '^BenchmarkWordReturn$' -benchmem -cpu 1 -count 10 runtime/native
done
```

On a Core i7-12700 pinned to logical CPU 18, the isolated 64-bit result probe measured 51.72 ns per call with the original frame and 49.47 ns with the compact frame. Each median used 20 samples of 1,500,000 calls, alternating ABBA. Both reported zero Go allocations per call. These figures include checking the returned value and errno. They measure the fixture alone and do not predict application frame rate.
