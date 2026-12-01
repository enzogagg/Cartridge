# cartridge

A small GBA (Game Boy Advance) SDK and homebrew project, written in Go,
built while following Epitech Lyon's "Cartridge" UserGroup.

## Layout

- `cartridge/` — the SDK CLI (Go, [cobra](https://github.com/spf13/cobra)):
  cartridge header inspection/generation, build orchestration, emulator
  launching.
- `source/` — the GBA program itself: `bootstrap.S` (ARM assembly entry
  point, stack setup), `main.c` (kernel entry), `video.c` (screen driver).
- `include/` — public headers (`types.h`, `video.h`).
- `gba.ld`, `Makefile` — the linker script and build rules used to turn
  `source/` into a cartridge.

## Requirements

- Go 1.21+
- [`arm-none-eabi-gcc`](https://github.com/Homebrew/homebrew-core) (cross
  compiler for the GBA's ARM7TDMI)
- [mGBA](https://mgba.io/) for emulation (open-source, no BIOS dump needed)

## Usage

```sh
cd cartridge && go build -o bin/cartridge ./cmd/cartridge && cd ..

./cartridge/bin/cartridge hdr dump game.gba   # inspect a cartridge header
./cartridge/bin/cartridge hdr gen -b bin -o out.gba -n "NAME"  # wrap a binary
./cartridge/bin/cartridge build               # compile the GBA program
./cartridge/bin/cartridge emu                 # run it in mGBA
```

## Status

Early stage: header dump/gen, the toolchain, and a bootstrap that paints
the screen red are working. More to come as the UserGroup progresses.
