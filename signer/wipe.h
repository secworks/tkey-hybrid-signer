// SPDX-FileCopyrightText: 2017-2020 Loup Vaillant
// SPDX-License-Identifier: BSD-2-Clause

#ifndef TKEY_HYBRID_WIPE_H
#define TKEY_HYBRID_WIPE_H

// Explicit memory clearing for the hybrid device app.
#include <stddef.h>
#include <stdint.h>

// Copied and adapted from crypto_wipe() in Monocypher 4.0.2 by Loup Vaillant.
// https://github.com/tillitis/tkey-libs/blob/2e64cb328faf461ab16e642a72ec46e35f305bf9/monocypher/monocypher.c#L163-L167
// Zero sensitive data through volatile stores so the compiler retains them.
static inline void crypto_wipe(void *secret, size_t size) {
    volatile uint8_t *bytes = secret;

    for (size_t i = 0; i < size; i++) {
        bytes[i] = 0;
    }
}

#endif
