#!/usr/bin/env bash
# Rebuild this checkout in place. Never install into the bootstrap GOROOT.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd -P)
if [[ -z ${GOROOT_BOOTSTRAP:-} ]]; then
    GOROOT_BOOTSTRAP=$(cd / && env -u GOROOT GOTOOLCHAIN=local go env GOROOT)
fi
if [[ $(cd "$GOROOT_BOOTSTRAP" && pwd -P) == "$root" ]]; then
    echo "Set GOROOT_BOOTSTRAP to a different Go installation." >&2
    exit 1
fi
export GOROOT_BOOTSTRAP GOTOOLCHAIN=local CGO_ENABLED=0
unset GOROOT GOEXPERIMENT GOFLAGS GOWORK
cd "$root/src"
exec ./make.bash
