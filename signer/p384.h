#ifndef TKEY_HYBRID_P384_H
#define TKEY_HYBRID_P384_H

// P-384 key derivation and raw ECDSA signatures for the hybrid device.
#include <stdbool.h>
#include <stdint.h>

enum {
    CDI_BYTES = 32,
    P384_SCALAR_BYTES = 48,
    P384_DIGEST_BYTES = 48,
    P384_PUBLIC_BYTES = 1 + 2 * P384_SCALAR_BYTES,
    P384_SIGNATURE_BYTES = 2 * P384_SCALAR_BYTES,
};

// Derive the P-384 scalar from the CDI and export an uncompressed SEC 1 point.
bool p384_keypair(uint8_t public_key[P384_PUBLIC_BYTES],
                  uint8_t scalar[P384_SCALAR_BYTES],
                  const uint8_t cdi[CDI_BYTES]);

// Produce a fixed-width, big-endian r || s signature over a SHA-384 digest.
bool p384_sign(uint8_t signature[P384_SIGNATURE_BYTES],
               const uint8_t digest[P384_DIGEST_BYTES],
               uint8_t scalar[P384_SCALAR_BYTES]);

#endif
