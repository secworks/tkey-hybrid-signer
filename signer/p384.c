// P-384 operations using BearSSL i31 with fixed-base multiplication.
#include "p384.h"

#include <bearssl.h>
#include <monocypher/monocypher.h>
#include <string.h>

// P-384 fixed-base implementation defined in fixed_base.c.
extern const br_ec_impl tkey_p384_fixed_base;

// Derive the scalar with the existing TKey ECDSA seed format.
bool p384_keypair(uint8_t public_key[P384_PUBLIC_BYTES],
                  uint8_t scalar[P384_SCALAR_BYTES],
                  const uint8_t cdi[CDI_BYTES]) {
    enum { P384_CURVE_ID = 2 };
    uint8_t seed[sizeof("TKey ECDSA scalar v1") + 1 + CDI_BYTES] =
        "TKey ECDSA scalar v1";
    br_hmac_drbg_context drbg;
    br_ec_private_key key;

    seed[sizeof(seed) - CDI_BYTES - 1] = P384_CURVE_ID;
    memcpy(seed + sizeof(seed) - CDI_BYTES, cdi, CDI_BYTES);
    br_hmac_drbg_init(&drbg, &br_sha256_vtable, seed, sizeof(seed));
    const size_t size = br_ec_keygen(&drbg.vtable, &tkey_p384_fixed_base, &key,
                                     scalar, BR_EC_secp384r1);
    crypto_wipe(&drbg, sizeof(drbg));
    crypto_wipe(seed, sizeof(seed));

    return size == P384_SCALAR_BYTES &&
           br_ec_compute_pub(&tkey_p384_fixed_base, NULL, public_key, &key) ==
               P384_PUBLIC_BYTES;
}

// Use BearSSL's deterministic ECDSA signer with the P-384/SHA-384 pair.
bool p384_sign(uint8_t signature[P384_SIGNATURE_BYTES],
               const uint8_t digest[P384_DIGEST_BYTES],
               uint8_t scalar[P384_SCALAR_BYTES]) {
    const br_ec_private_key key = {BR_EC_secp384r1, scalar, P384_SCALAR_BYTES};
    return br_ecdsa_i31_sign_raw(&tkey_p384_fixed_base, &br_sha384_vtable, digest,
                                &key, signature) == P384_SIGNATURE_BYTES;
}
