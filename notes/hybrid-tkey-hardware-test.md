# ML-DSA-87 + ECDSA P-384 on physical TKey

## Generic P-384 baseline

One hardware run on `hybrid-device-signer` used mldsa-native v2.1.0,
the generic BearSSL i31 backend, and a one-time USS. The instrumented
device image was 47,208 bytes. The measurement code was built outside
the repository.

| Operation | Device ticks | Time at 18 MHz | Stack high-water mark |
| --- | ---: | ---: | ---: |
| Generate both key pairs | 159,737,637 | 8.874313 s | 26,428 bytes (25.8 KiB) |
| Generate both signatures | 249,238,101 | 13.846561 s | 30,236 bytes (29.5 KiB) |

One touch authorized both signatures. OpenSSL verified ML-DSA-87 and Go
verified ECDSA P-384 on the host. The reported signing time excludes
waiting for touch and transferring the signatures.

The stack watermark uses the same method as the
[standalone ML-DSA-87 test](mldsa87-tkey-hardware-test.md). Approximately
52 KiB of RAM remained at the observed signing peak.

## P-384 fixed-base comb table

One hardware run used the same measurement method and a fresh one-time
USS. The build used the P-384 comb table from `tkey-ecdsa-signer`.
The table occupies 26,208 bytes, and the instrumented device image was
75,224 bytes.

| Operation | Device ticks | Time at 18 MHz | Stack high-water mark | Change from generic baseline |
| --- | ---: | ---: | ---: | --- |
| Generate both key pairs | 51,901,468 | 2.883415 s | 26,476 bytes (25.9 KiB) | 67.5% less time, 48 more stack bytes |
| Generate both signatures | 139,355,349 | 7.741964 s | 30,284 bytes (29.6 KiB) | 44.1% less time, 48 more stack bytes |

Approximately 25 KiB of RAM remained at the observed signing peak,
compared with 52 KiB for the generic baseline.

One touch authorized both signatures. OpenSSL verified ML-DSA-87 and Go
verified ECDSA P-384 on the host. Signing time excludes waiting for
touch and transferring the signatures. The comparison uses one
hardware run per configuration.

## RFC 10073 client test

The standalone hybrid signer client loaded the device app on a physical
TKey with a one-time USS. One touch authorized both component signatures
for `id-MLDSA87-ECDSA-P384-SHA512` (OID `1.3.6.1.5.5.7.6.49`).

The client exported a 2,689-byte composite public key and a 4,731-byte
detached binary signature. The signature contains the 4,627-byte ML-DSA-87
signature followed by the DER-encoded ECDSA P-384 signature, as specified
in [RFC 10073](https://www.rfc-editor.org/rfc/rfc10073.html#section-4.3).

The host client's `verify` command accepted the signature for the
original file and rejected the same signature for an altered file.

### Reusing the loaded device app

A clean device and client build passed `make test-client`. Two separate
client processes then signed different files on the same physical TKey,
with one touch per signing. The first process loaded the app with a
one-time USS. The TKey stayed connected, and the second process reused
the running app with no USS or available device image.

The two exported 2,689-byte public keys matched byte for byte. The host
verified both detached RFC 10073 signatures against their respective
files using the first exported public key. The signatures were 4,730
and 4,731 bytes.

### USS domain separation

The standalone client loaded the same device image on a physical TKey
twice, reconnecting the TKey between loads. The image matched the
repository's SHA-256 reference. The first load used only the USS prefix
`tkey-hybrid-signer:v1:mldsa87-p384` and its zero-byte separator. The
second appended a one-time user USS with `-uss-file`.

Both the ML-DSA-87 and the ECDSA P-384 public keys differed between
loads. Both RFC 10073 signatures verified with their corresponding
public keys. The signature produced with the user USS was rejected
when checked against the public key from the prefix-only load.
