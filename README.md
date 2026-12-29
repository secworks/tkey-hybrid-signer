# tkey-hybrid-signer
Hybrid signer for Tillitis TKey combining ML-DSA-87 and ECDSA P-384

## Client

The standalone client signs files with the TKey and verifies detached
signatures on the host. It uses `id-MLDSA87-ECDSA-P384-SHA512` (OID
`1.3.6.1.5.5.7.6.49`) as specified in
[RFC 10073](https://www.rfc-editor.org/rfc/rfc10073.html).

Build the device image with `./build.sh` and the client with
`make client` (Go 1.25 or later). From the repository root:

```sh
./build/tkey-hybrid-signer sign -pubkey message.pub -sig message.sig message.txt
./build/tkey-hybrid-signer verify -pubkey message.pub -sig message.sig message.txt
```

The client detects the TKey automatically. Use `-device` to select
a serial port or `-app` to supply a different device image. Signing
loads the app when the TKey is in loader mode and reuses a running
hybrid app with the expected ID and version. A single touch authorizes
both signatures.

At load time the client supplies a USS prefix to separate its derived
keys from those of other clients using the same device image. The USS
input is:

```text
tkey-hybrid-signer:v1:mldsa87-p384 || 0x00 || optional user USS bytes
```

Without `-uss-file`, the input ends at the zero-byte separator. With
`-uss-file FILE`, the client appends the file's bytes as-is. The USS
applies only when loading the device app. A running app keeps its
derived keys. Reconnect the TKey to apply the prefix to an app loaded
by an earlier client, or to change the user USS.

The binary `.sig` contains the 4,627-byte ML-DSA-87 signature followed
by the DER-encoded ECDSA signature. The binary public key contains the
ML-DSA-87 public key followed by the uncompressed SEC 1 P-384 point.
Verification uses a trusted copy of that 2,689-byte public key and
requires both signature components to verify. Use the same `-context`
value for signing and verification if you set one. The default
application context is empty.

### Client tests

`make test-client` runs the host tests without a TKey. They verify the
[RFC 10073 Appendix E](https://www.rfc-editor.org/rfc/rfc10073.html#appendix-E)
vectors with empty and non-empty contexts, check that the encoding of
the device's raw signature matches the RFC vectors byte for byte, and
reject altered messages, contexts, and signature components. They
also check the USS prefix with and without user bytes.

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

Run `make verify-checksum` to compare `build/app.bin` with the SHA-256
reference in `tkey-hybrid-signer.bin.sha256`. The reference was verified
with Homebrew LLVM and LLD 23.1.8. The TKey uses the device image in
key derivation, so verify the checksum before loading a rebuilt image.

The device sources retain their upstream license notices. The SHA-256
implementation used by the inherited RNG is by Brad Conte. See
[`LICENSES/`](LICENSES/) and [the SHA-256 notice](signer/sha256/README.md).

The local [`crypto_wipe()`](signer/wipe.h) function was copied and adapted from
[Monocypher 4.0.2 by Loup Vaillant](https://github.com/tillitis/tkey-libs/blob/2e64cb328faf461ab16e642a72ec46e35f305bf9/monocypher/monocypher.c#L163-L167).
Upstream offers BSD-2-Clause or CC0-1.0. This copy uses
[BSD-2-Clause](LICENSES/BSD-2-Clause.txt).
