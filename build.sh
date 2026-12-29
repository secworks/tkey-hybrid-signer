#!/bin/sh
set -eu

cd "$(dirname "$0")"

fetch_dependency() {
    if [ -d "deps/$1" ]; then
        return
    fi

    scratch=$(mktemp -d)
    trap 'rm -rf "$scratch"' EXIT
    curl -fsSL "$2" -o "$scratch/source.tar.gz"
    mkdir "$scratch/source"
    tar -xzf "$scratch/source.tar.gz" --strip-components=1 -C "$scratch/source"
    mkdir -p deps
    mv "$scratch/source" "deps/$1"
    rm -rf "$scratch"
    trap - EXIT
}

fetch_dependency tkey-libs https://codeload.github.com/tillitis/tkey-libs/tar.gz/refs/tags/castor-alpha-1
fetch_dependency mldsa-native https://codeload.github.com/pq-code-package/mldsa-native/tar.gz/db65535319d9750d75d34c6d170677415f9d2c46

exec make "$@"
