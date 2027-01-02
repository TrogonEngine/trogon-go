# Trogon Go

![A green-backed trogon and a blue gopher watch a sailboat cross the harbor at sunset.](trogon/assets/trogon-go.webp)

Trogon Go is the [Go 1.27.5](https://github.com/golang/go/tree/go1.27.5) fork
that builds **Trogon Studio** and **Harbor**. Both use the same compiler and
runtime. [Trogon Native](trogon/NATIVE.md) lets Go code call native libraries
such as Vulkan with `CGO_ENABLED=0`.

[Toolchain guide](trogon/README.md) · [Native calls](trogon/NATIVE.md) · [Harbor benchmarks](trogon/HARBOR_BENCHMARK.md) · [ARM64](trogon/ARM64.md)

## Build the toolchain

Start on the `trogon` branch with a separate [Go installation](https://go.dev/doc/install)
available on your path. Run these commands from the root of this repository.

```sh
./trogon/build.bash
./trogon/go version
./trogon/go env GOROOT CGO_ENABLED
```

The build stays in this checkout. The wrapper should print the path to this
repository followed by `0`. If you have several Go installations, set
`GOROOT_BOOTSTRAP` to the one you want to use for the build.

## Build Studio and Harbor

In a Trogon Engine workspace, keep this checkout at `forks/trogon-go`.
From the workspace root, use the same wrapper for both applications.

```sh
./forks/trogon-go/trogon/verify-native
./forks/trogon-go/trogon/dev-build
```

The build writes a new package under `output/`. Harbor uses the SDK selected
by the game. Set `TROGON_LIVE_SDK=1` to test changes in the sibling
`trogon/` checkout. To compare individual Vulkan calls on Linux, follow
the [Harbor benchmark guide](trogon/HARBOR_BENCHMARK.md#individual-native-calls).

## Upstream Go

The Go project maintains the [canonical repository](https://go.googlesource.com/go)
and a [GitHub mirror](https://github.com/golang/go). See the official
[downloads](https://go.dev/dl/), [source installation instructions](https://go.dev/doc/install/source)
and [contribution guide](https://go.dev/doc/contribute) for upstream Go.

Unless otherwise noted, Go source files are distributed under the
[BSD-style license](LICENSE). The Go gopher was designed by
[Renée French](https://reneefrench.blogspot.com/) and is licensed under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
The banner reimagines the gopher alongside a trogon in a Brazilian harbor.
