CC = clang
OBJCOPY = llvm-objcopy
AR = llvm-ar

LIBDIR ?= deps/tkey-libs
MLDSA_DIR ?= deps/mldsa-native-2.1.0/mldsa

TARGET_FLAGS = --target=riscv32-unknown-none-elf -march=rv32iczmmul -mabi=ilp32 \
	-mcmodel=medany -mno-relax
CPPFLAGS += -I$(LIBDIR)/include -I$(LIBDIR) -I$(MLDSA_DIR) -Isigner \
	-DMLD_CONFIG_FILE=\"mldsa_config.h\"
CFLAGS += -std=gnu99 -O2 -flto -fno-common -Wall -Werror=implicit-function-declaration

OBJECTS = build/main.o build/app_proto.o build/rng.o build/sha256.o build/mldsa.o
LIBS = $(LIBDIR)/libcommon.a $(LIBDIR)/libcrt0.a $(LIBDIR)/libmonocypher.a

.PHONY: all clean sdk
all: build/app.bin

build:
	mkdir -p $@

sdk:
	$(MAKE) -C $(LIBDIR) CC="$(CC)" AS="$(CC)" AR="$(AR)" libcommon.a libcrt0.a libmonocypher.a

build/%.o: signer/%.c | build
	$(CC) $(TARGET_FLAGS) $(CPPFLAGS) $(CFLAGS) -MMD -MP -c $< -o $@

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
