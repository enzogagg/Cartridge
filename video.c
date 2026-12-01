#include "video.h"

#define REG_DISPCNT ((volatile u16 *)0x04000000)
#define VRAM        ((volatile u16 *)0x06000000)

#define SCREEN_WIDTH  240
#define SCREEN_HEIGHT 160

void dinit(void)
{
    /* mode 3 (full VRAM bitmap) + background 2 enabled, required by mode 3 */
    *REG_DISPCNT = 0x0403;
}

void dclear(u16 color)
{
    if (color == (u16)C_NONE || color == (u16)C_INVERT)
        return;

    for (u32 i = 0; i < (u32)SCREEN_WIDTH * SCREEN_HEIGHT; i++)
        VRAM[i] = color;
}

/* apply_pixel(): shared by dpixel() and drect(), handles bounds checking and
   the C_NONE/C_INVERT operators so both callers agree on their meaning. */
static void apply_pixel(int x, int y, u16 color)
{
    if (x < 0 || x >= SCREEN_WIDTH || y < 0 || y >= SCREEN_HEIGHT)
        return;
    if (color == (u16)C_NONE)
        return;

    int offset = y * SCREEN_WIDTH + x;

    if (color == (u16)C_INVERT) {
        VRAM[offset] ^= 0x7fff;
        return;
    }
    VRAM[offset] = color;
}

void dpixel(int x, int y, u16 color)
{
    apply_pixel(x, y, color);
}

void drect(i16 x1, i16 y1, i16 x2, i16 y2, u16 color)
{
    if (x1 > x2) {
        i16 tmp = x1;
        x1 = x2;
        x2 = tmp;
    }
    if (y1 > y2) {
        i16 tmp = y1;
        y1 = y2;
        y2 = tmp;
    }

    for (i16 y = y1; y <= y2; y++)
        for (i16 x = x1; x <= x2; x++)
            apply_pixel(x, y, color);
}

int dgetpixel(int x, int y)
{
    if (x < 0 || x >= SCREEN_WIDTH || y < 0 || y >= SCREEN_HEIGHT)
        return C_NONE;
    return VRAM[y * SCREEN_WIDTH + x];
}
