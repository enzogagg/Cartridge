/* custom linker script in order to generate a GameBoyAdvance binary */
OUTPUT_FORMAT("elf32-littlearm", "elf32-bigarm", "elf32-littlearm")
OUTPUT_ARCH(arm)
ENTRY(_bootstrap)

/* address only the cartridge memory area
 * @notes:
 * - skip the cartridge header
 * - other memory area will be cover soon.. */
MEMORY {
    rom (rx) : ORIGIN = 0x080000c0, LENGTH = 32M
}

/* aggressively keep code binary and force it to be located at the start of
 * the ROM.
 * @notes:
 * - .text.start (where _bootstrap lives, see bootstrap.S) is placed first,
 *   deterministically, regardless of the order object files are linked in
 * - everything else (.text, including main() and later C code) follows */
SECTIONS {
    .text : {
        KEEP(*(.text.start));
        KEEP(*(.text));
    } > rom
}
