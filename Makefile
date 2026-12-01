TOOLCHAIN_PREFIX := arm-none-eabi-
CC                := $(TOOLCHAIN_PREFIX)gcc
OBJCOPY           := $(TOOLCHAIN_PREFIX)objcopy

# path to the cartridge SDK binary (built from ./cartridge),
# override on the command line if yours lives elsewhere:
#   make CARTRIDGE=/path/to/cartridge
CARTRIDGE ?= cartridge/bin/cartridge

INCLUDE := include
SRCDIR  := source

CFLAGS  := -mcpu=arm7tdmi -mlittle-endian -nostdlib -I$(INCLUDE)
LDFLAGS := -T gba.ld

TARGET := game
SRCS   := $(SRCDIR)/bootstrap.S $(SRCDIR)/main.c $(SRCDIR)/video.c

all: $(TARGET).gba

$(TARGET).elf: $(SRCS) gba.ld
	$(CC) $(CFLAGS) $(LDFLAGS) -o $@ $(SRCS)

$(TARGET).bin: $(TARGET).elf
	$(OBJCOPY) -O binary $< $@

$(TARGET).gba: $(TARGET).bin
	$(CARTRIDGE) hdr gen -o $@ -b $< -n "$(TARGET)"

# regenerate the .elf with a linker map (gba.map), to inspect symbol
# placement and confirm _bootstrap really lands first in .text
map:
	$(CC) $(CFLAGS) $(LDFLAGS) -Wl,-Map=gba.map -Wl,--print-memory-usage -o $(TARGET).elf $(SRCS)

clean:
	rm -f $(TARGET).elf $(TARGET).bin $(TARGET).gba gba.map

.PHONY: all clean map
