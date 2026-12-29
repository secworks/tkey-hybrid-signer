# ML-DSA-87 on physical TKey

One hardware run on the `test-mldsa87-on-tkey` branch used a temporary
instrumented RV32 build and a test key derived with a one-time USS. The
instrumentation was kept outside the repository.

| Operation | Device ticks | Time at 18 MHz | Stack high-water mark |
| --- | ---: | ---: | ---: |
| Key generation | 19,923,280 | 1.106849 s | 69,896 bytes (68.3 KiB) |
| Signing | 109,362,129 | 6.075674 s | 76,360 bytes (74.6 KiB) |

The device timer covered the cryptographic operations. Signing time excludes
waiting for touch and transferring the signature. Stack usage was measured
by painting unused stack RAM before each operation and reading the high-water
mark relative to the SDK's initial stack pointer.

The device returned a 2,592-byte public key and a 4,627-byte signature.
OpenSSL 3.5.10 on the host verified the signature against the original
message using the returned public key.

At the observed signing peak, approximately 24 KiB of the 128 KiB RAM
remained after accounting for the instrumented image, static data, and
stack. These figures describe a single run.

## Retest with mldsa-native v2.1.0

A second hardware run used the same measurement method and a fresh one-time
USS. OpenSSL verified the 4,627-byte signature against the original message
using the public key returned by the device.

| Operation | Device ticks | Time at 18 MHz | Stack high-water mark | Change from baseline |
| --- | ---: | ---: | ---: | --- |
| Key generation | 20,666,670 | 1.148148 s | 25,624 bytes (25.0 KiB) | 3.7% longer, 63.3% less stack |
| Signing | 70,924,212 | 3.940234 s | 28,520 bytes (27.9 KiB) | 35.1% shorter, 62.7% less stack |

Approximately 73 KiB of RAM remained at the observed signing peak, up from
24 KiB in the baseline build. Signing time excludes touch and signature
transfer. The comparison uses one run per version.
