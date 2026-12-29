# tkey-hybrid-signer
Hybrid signer for Tillitis TKey combining ML-DSA-87 and ECDSA P-384

## Hybrid device app

The app derives both key pairs at startup. A single touch authorizes
both signatures. The app returns the signature pair after both
operations succeed.

The ML-DSA-87 implementation uses mldsa-native v2.1.0. ECDSA P-384
reuses the [BearSSL 0.6 i31 backend](vendor/bearssl/README.md), scalar
derivation, and fixed-base comb table implementation from the
[Secworks ECDSA signer](https://github.com/secworks/tkey-ecdsa-signer).
The build generates the P-384 table for key generation and signing.

In hardware testing, a physical TKey produced both signatures and the
host verified them. See the [hardware test notes](notes/hybrid-tkey-hardware-test.md)
for measurements and comparison with the generic P-384 implementation.

### Device protocol

The app uses the
[Tillitis PQ device signer](https://github.com/tillitis/tkey-pq-device-signer)
framing. The device reports the TKey app identifier `tk1 hy87` and app
version `1`. The app ID uses `hy87` as its four-character suffix.
OpenSSH uses `ssh-mldsa87-p384` as the algorithm name.

A host supplies both signing inputs. Each payload below is a concatenation,
with the ML-DSA-87 field first.

| Command | Payload | Size |
| --- | --- | ---: |
| `CMD_GET_PUBKEY` response | ML-DSA-87 public key + uncompressed SEC 1 P-384 point | 2,689 bytes |
| `CMD_LOAD_DATA` input | ML-DSA-87 external message representative (μ) + SHA-384 digest | 112 bytes |
| `CMD_GET_SIG` response | ML-DSA-87 signature + fixed-width P-384 `r \|\| s` | 4,723 bytes |

Set the input size to 112 with `CMD_SET_SIZE` before sending the signing
input. Public key replies carry up to 127 bytes of payload per frame.
Successful signature replies carry a status byte followed by up to 126
bytes of payload per frame. The final frames are zero-padded. The host
is responsible for computing both signing inputs for the intended
hybrid signature format.

### Build

Put Clang, LLD, llvm-ar, and llvm-objcopy from matching LLVM releases
on your PATH, along with Python 3.

```sh
./build.sh
```

The script fetches the pinned TKey SDK and mldsa-native into `deps/`.
The loadable device image is `build/app.bin`. After the first build,
`make` rebuilds it using the local dependencies.

The device sources retain their upstream license notices. The SHA-256
implementation used by the inherited RNG is by Brad Conte. See
[`LICENSES/`](LICENSES/) and [the SHA-256 notice](signer/sha256/README.md).
