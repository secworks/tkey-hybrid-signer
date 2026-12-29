CC = clang
OBJCOPY = llvm-objcopy
AR = llvm-ar
PYTHON ?= python3
GO ?= go

LIBDIR ?= deps/tkey-libs
MLDSA_DIR ?= deps/mldsa-native-2.1.0/mldsa

TARGET_FLAGS = --target=riscv32-unknown-none-elf -march=rv32iczmmul -mabi=ilp32 \
	-mcmodel=medany -mno-relax
CPPFLAGS += -I$(LIBDIR)/include -I$(LIBDIR) -I$(MLDSA_DIR) -Isigner \
	-DMLD_CONFIG_FILE=\"mldsa_config.h\"
CFLAGS += -std=gnu99 -O2 -flto -fno-common -Wall -Werror=implicit-function-declaration

BEARSSL = vendor/bearssl
BEARSSL_SOURCES = codec/ccopy.c codec/dec32be.c codec/dec64be.c codec/enc32be.c \
	codec/enc64be.c ec/ec_keygen.c ec/ec_pubkey.c \
	ec/ec_secp256r1.c ec/ec_secp384r1.c ec/ec_secp521r1.c ec/ecdsa_i31_bits.c \
	ec/ecdsa_i31_sign_raw.c hash/dig_size.c hash/sha2big.c hash/sha2small.c \
	int/i31_add.c int/i31_bitlen.c int/i31_decmod.c int/i31_decode.c \
	int/i31_encode.c int/i31_fmont.c int/i31_iszero.c int/i31_modpow.c \
	int/i31_montmul.c int/i31_muladd.c int/i31_ninv31.c int/i31_rshift.c \
	int/i31_sub.c int/i31_tmont.c int/i32_div32.c mac/hmac.c \
	rand/hmac_drbg.c
BEARSSL_OBJECTS = $(addprefix build/bearssl/,$(BEARSSL_SOURCES:.c=.o))
CPPFLAGS += -I$(BEARSSL)/inc

OBJECTS = build/main.o build/app_proto.o build/rng.o build/sha256.o build/mldsa.o \
	build/p384.o build/fixed_base.o build/memory.o $(BEARSSL_OBJECTS)
LIBS = $(LIBDIR)/libcommon.a $(LIBDIR)/libcrt0.a $(LIBDIR)/libmonocypher.a

.PHONY: all clean sdk client test-client verify-checksum
all: build/app.bin

verify-checksum: build/app.bin tkey-hybrid-signer.bin.sha256
	shasum -a 256 -c tkey-hybrid-signer.bin.sha256

client: | build
	cd client && $(GO) build -o ../build/tkey-hybrid-signer .

test-client:
	cd client && $(GO) test ./...

build:
	mkdir -p $@

sdk:
	$(MAKE) -C $(LIBDIR) CC="$(CC)" AS="$(CC)" AR="$(AR)" libcommon.a libcrt0.a libmonocypher.a

build/%.o: signer/%.c | build
	$(CC) $(TARGET_FLAGS) $(CPPFLAGS) $(CFLAGS) -MMD -MP -c $< -o $@

build/comb_tables.h: tools/comb_tables.py $(BEARSSL)/src/ec/ec_secp384r1.c | build
	$(PYTHON) $< $(BEARSSL)/src/ec 6 4 > $@.tmp
	mv $@.tmp $@

build/fixed_base.o: signer/fixed_base.c $(BEARSSL)/src/ec/ec_prime_i31.c build/comb_tables.h | build
	$(CC) $(TARGET_FLAGS) $(CPPFLAGS) -I$(BEARSSL)/src -Ibuild $(CFLAGS) -O3 -MMD -MP -c $< -o $@

build/bearssl/%.o: $(BEARSSL)/src/%.c
	mkdir -p $(@D)
	$(CC) $(TARGET_FLAGS) $(CPPFLAGS) -I$(BEARSSL)/src $(CFLAGS) -O3 -MMD -MP -c $< -o $@

build/sha256.o: signer/sha256/sha256.c | build
	$(CC) $(TARGET_FLAGS) $(CPPFLAGS) $(CFLAGS) -MMD -MP -c $< -o $@

build/mldsa.o: $(MLDSA_DIR)/mldsa_native.c | build
	$(CC) $(TARGET_FLAGS) $(CPPFLAGS) $(CFLAGS) -MMD -MP -c $< -o $@

$(LIBS): | sdk
	@test -f $@

build/app.elf: $(OBJECTS) $(LIBDIR)/app.lds $(LIBS)
	$(CC) $(TARGET_FLAGS) -flto -nostdlib -static -fuse-ld=lld $(LDFLAGS) \
		-T $(LIBDIR)/app.lds -Wl,-Map,build/app.map $(OBJECTS) $(LIBS) -o $@

build/app.bin: build/app.elf
	$(OBJCOPY) -O binary $< $@

clean:
	rm -rf build

$(OBJECTS): Makefile

-include $(OBJECTS:.o=.d)
