TOOLCHAIN_PREFIX := arm-none-eabi-
CC                := $(TOOLCHAIN_PREFIX)gcc
OBJCOPY           := $(TOOLCHAIN_PREFIX)objcopy

# path to the cartridge SDK binary (built from ./cartridge),
# override on the command line if yours lives elsewhere:
#   make CARTRIDGE=/path/to/cartridge
CARTRIDGE ?= cartridge/bin/cartridge

CFLAGS  := -mcpu=arm7tdmi -mlittle-endian -nostdlib
LDFLAGS := -T gba.ld

TARGET := game
SRCS   := bootstrap.S

all: $(TARGET).gba

$(TARGET).elf: $(SRCS) gba.ld
	$(CC) $(CFLAGS) $(LDFLAGS) -o $@ $(SRCS)

$(TARGET).bin: $(TARGET).elf
	$(OBJCOPY) -O binary $< $@

$(TARGET).gba: $(TARGET).bin
	$(CARTRIDGE) hdr gen -o $@ -b $< -n "$(TARGET)"

clean:
	rm -f $(TARGET).elf $(TARGET).bin $(TARGET).gba

.PHONY: all clean
