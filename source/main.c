#include "types.h"
#include "video.h"

/* main(): kernel entry point, called from _bootstrap once the stack is set
 * up. r15/r14/r13 are a diagnostic copy of the PC/LR/SP registers as they
 * were right before we jumped here (see bootstrap.S), not real arguments. */
void main(u32 r15, u32 r14, u32 r13)
{
    (void)r15;
    (void)r14;
    (void)r13;

    dinit();
    dclear(C_RED);

    while (1) {
        ;
    }
}
