// _bootstrap is pinned in its own section (.text.start) so the linker
// script can force it first in the final binary, regardless of the order
// object files are linked in (see gba.ld).
.section .text.start
.global _bootstrap

//---
// Code area
//---

// Bootstrap code, aggressively request a RED screen, then hand off to main()
// @notes
// - do not try this code on real hardware unless you want to destroy your
//   batteries life...
// - this code is located right after the CARTRIDGE header
// - no interruption handler setup...So, aggressively mask all possible
//   interrupt to avoid hardware crash
_bootstrap:
    // screen configuration
    // @note
    // - select the video mode 3 which is configure a basic VRAM
    // - enable the screen display background 2 (as requested with mode 3)
    // @out
    // - r3 -> new display register configuration
    // - r4 -> old display register configuration
    ldr     r0, =reg_dispcnt_addr
    ldr     r0, [r0]
    ldr     r4, [r0]
    ldr     r2, =reg_dispcnt_config
    ldr     r2, [r2]
    strh    r2, [r0]
    ldr     r3, [r0]

    // VRAM color fill
    // @note
    // - very, very, very slow VRAM update
    // - color the whole VRAM in RED
    // - screen size (w=240,h=160)
    ldr     r0, =vram_addr
    ldr     r0, [r0]
    mov     r2, #31
    mov     r1, #(240*160)
color_loop:
    strh    r2, [r0]
    sub     r1, #1
    add     r0, #2
    cmp     r1, #0
    bne     color_loop

    // Register diagnostic + stack setup, then hand off to main()
    // @note
    // - stash the original sp (r13) before we overwrite it: it's whatever
    //   state the BIOS left us in, interesting to inspect from main()
    // - the stack grows downward (full-descending), so r13 must point to
    //   the *end* of the WRAM region we want to use, not its start
    // - calling convention: main(r0, r1, r2) -> main(u32 r15, u32 r14, u32 r13)
    mov     r4, r13                 // stash original sp

    ldr     r13, =hw_wram_stack_addr
    ldr     r13, [r13]

    mov     r0, pc                  // r0 = current pc (pipeline: pc+8)
    mov     r1, r14                 // r1 = lr (whatever the BIOS set)
    mov     r2, r4                  // r2 = original sp (before we overwrote it)
    bl      main

    // Waiting loop of death (should never be reached: main() never returns)
death_loop:
    b       death_loop
    nop

//---
// Data area
//---

.balign 4
vram_addr:
    .long 0x06000000
reg_dispcnt_addr:
    .long 0x04000000
reg_dispcnt_config:
    .word 0x0403
hw_wram_stack_addr:
    .long 0x03007F00
