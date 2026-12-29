# tkey-hybrid-signer
Hybrid signer for Tillitis TKey combining ML-DSA-87 and ECDSA P-384

## ML-DSA-87 device prototype

This branch builds a standalone ML-DSA-87 device app. It uses the
[Tillitis PQ device signer](https://github.com/tillitis/tkey-pq-device-signer)
as its base and keeps its framed protocol. The app identifies itself as
`tk1 ml87`, version 1. It derives its key at app startup and signs a
64-byte external message representative (μ) after a touch. A client
must read a 2,592-byte public key and a 4,627-byte signature.

### Build

Use Clang, LLD, llvm-ar and llvm-objcopy from matching LLVM releases
on your PATH.

```sh
./build.sh
```

The script fetches the pinned TKey SDK and mldsa-native into `deps/`.
The loadable device image is `build/app.bin`. After the first build,
`make` rebuilds it using the local dependencies.

The device sources retain their upstream license notices. The SHA-256
implementation used by the inherited RNG is by Brad Conte. See
[`LICENSES/`](LICENSES/) and [the SHA-256 notice](signer/sha256/README.md).
