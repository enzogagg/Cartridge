// _bootstrap is pinned in its own section (.text.start) so the linker
// script can force it first in the final binary, regardless of the order
// object files are linked in (see gba.ld).
.section .text.start
.global _bootstrap

//---
// Code area
//---

// Bootstrap code: minimal hardware setup, then hand off to main().
// The screen itself is no longer touched here: that's video.c's job now.
// @notes
// - this code is located right after the CARTRIDGE header
// - no interruption handler setup...So, aggressively mask all possible
//   interrupt to avoid hardware crash
_bootstrap:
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
hw_wram_stack_addr:
    .long 0x03007F00
