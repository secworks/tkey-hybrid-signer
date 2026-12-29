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
