<div align="center">
  <img src="logo.png"/>

  [![GitHub Release](https://img.shields.io/github/v/release/ShinoLeah/eDBG?style=flat-square)](https://github.com/ShinoLeah/eDBG/releases)
  [![License](https://img.shields.io/github/license/ShinoLeah/eDBG?style=flat-square)](LICENSE)
  [![Platform](https://img.shields.io/badge/platform-Android%20ARM64-red.svg?style=flat-square)](https://www.android.com/)
  ![GitHub Repo stars](https://img.shields.io/github/stars/ShinoLeah/eDBG)

  English | [README Mirror](README_EN.md)
</div>

> eDBG is a lightweight CLI debugger built on eBPF.<br />
>
> Compared with traditional ptrace-based debuggers, eDBG does not directly intrude on or attach to the target process, which gives it stronger resistance to interference and anti-debug detection.

## Features

- Built on eBPF, with strong resistance to anti-debugging checks.
- Supports common debugging features described below.
- Uses a pwndbg-style CLI and GDB-like interaction model.
- Uses file-plus-offset breakpoint registration for fast startup and support for multi-threaded or multi-process debugging.
- Supports MCP mode, giving LLMs stable dynamic-analysis capabilities with little to no anti-debug bypass work.

## Demo

![](demo.png)

## Requirements

- ARM64 Android only for now, with root access. [KernelSU](https://github.com/tiann/KernelSU) is recommended.
- Kernel version 5.10 or newer. You can check with `uname -r`.

## Usage

1. Download the latest build from [Releases](https://github.com/ShinoLeah/eDBG/releases).

2. Push it to `/data/local/tmp` on the device and make it executable.

   ```shell
   adb push eDBG /data/local/tmp
   adb shell
   su
   chmod +x /data/local/tmp/eDBG
   ```

3. Start the debugger.

   ```shell
   ./eDBG -p com.package.name -l libname.so -b 0x123456
   ```

   | Option | Description |
   | ------ | ----------- |
   | `-p` | Target application package name |
   | `-l` | Target shared library name |
   | `-b` | Initial breakpoint offsets, comma-separated |

   See "Advanced Usage" for more startup options.

4. Launch the target app.

   > eDBG can also attach to an already running app, but it will not launch the target app automatically.

## Notes

- Because breakpoint registration is based on file-plus-offset matching, debugging system libraries such as `libc.so` or `libart.so` can be noticeably slower.
- Important: this project cannot pause the target process arbitrarily, so you must use `-b` to stop execution at a valid location before doing further debugging.
- Because eDBG does not directly trace the process, commands only work reliably after a breakpoint has fired and execution is stopped. Running commands at other times may have undefined results.
- eDBG can start before the target process runs, so selecting a thread ID at startup is not supported.
- Up to 20 enabled breakpoints are supported.

## Commands

- **Breakpoints** `break / b`
  - Offset: `b 0x1234` relative to the initial target library.
  - Memory address: `b 0x6e9bfe214c` while the program is running. This can be wrong when virtual and file offsets differ.
  - Library plus offset: `b libraryname.so+0x1234`
  - Relative current position: `b $+1` for current position plus one instruction.
  - Enable a breakpoint: `enable id`
  - Disable a breakpoint: `disable id`
  - Delete a breakpoint: `delete id`
- **Virtual-offset breakpoint** `vbreak / vb`
  - Sets a breakpoint by virtual offset. Virtual offsets match the offsets shown in IDA. Other commands use file offsets by default.
- **Continue** `continue / c`
  - Resume execution until the next breakpoint.
- **Single-step**
  - `step / s` steps into a function call.
  - `next / n` steps over a function call.
- **Examine memory** `examine / x`
  - Address: `x 0x12345678` with default length `16`
  - Address plus length: `x 0x12345678 128`
  - Address plus type: `x X0 ptr/str/int`
  - Addresses and lengths can be expressions and may use register names, for example `x SP+128 X1+0x58`.
- **Backtrace** `backtrace / bt` or `backtrace1 / bt1`
- **Quit** `quit / q`
  - Exits the debugger without affecting the target process.
- **Info** `info / i`
  - `info b` or `info break`: list all breakpoints. `[+]` means enabled and `[-]` means disabled.
  - `info register`, `info reg`, or `info r`: show register state.
  - `info thread` or `info t`: list current threads and active thread filters.
  - `info file` or `info f`: print file addresses and offsets for the selected target file.
- **Repeat previous command**
  - Press Enter on an empty line.

See "Advanced Usage" for additional commands.

## Advanced Usage

Additional options:

| Option | Description |
| ------ | ----------- |
| `-t` | Thread name filters, comma-separated |
| `-i filename` | Load a configuration file |
| `-s` | Save progress back to the loaded configuration file |
| `-o filename` | Save progress to the specified file, conflicts with `-s` |
| `-hide-register` | Disable register output |
| `-hide-disassemble` | Disable disassembly output |
| `-prefer` | Use `uprobe` or `hardware` breakpoints for stepping. The default mixes both. |
| `-disable-color` | Disable color output |
| `-disable-package-check` | Disable package-name validation. In this mode the package may be a process name, but the library must be an absolute path. Experimental. |
| `-show-vertual` | Show virtual addresses by default. This matches IDA-style offsets, but can make offsets used by `break` and related commands appear inconsistent. |
| `-mcp` | Start the MCP service and listen on a local port for agents connected through `adb forward` |
| `-mcp-port` | MCP listening port, default `19810` |

Additional commands:

- **Hardware breakpoints** `hbreak`
  - Same syntax as `break`, limited to four breakpoints.
- **Write watchpoints** `watch`
  - Same syntax as `break`. Triggers when the target address is written and uses a hardware breakpoint.
- **Read watchpoints** `rwatch`
  - Same as `watch`, but triggers on reads.
- **Finish function** `finish / fi`
  - Run until the current function returns.
  - Current implementation uses `LR`, so if `LR` is being used for something else, use `until` instead.
- **Run until** `until / u`
  - Run until a specified address. Address syntax is the same as `break`.
- **Write memory** `write 0x1235 62626262`
  - Write a hex string to the specified address. Address syntax is the same as `examine`, and the target address must be writable.
- **Dump memory** `dump address length filename`
  - Write the specified memory range to a file.
- **Display memory** `display / disp`
  - Address only: `disp 0x123456`, printed on every breakpoint hit or step.
  - Address plus length: `disp 0x123456 128`
  - Address plus length plus name: `disp 0x123456 128 name`
  - If the memory address changes, for example after an app restart, the displayed value may no longer be valid.
- **Cancel memory display** `undisplay / undisp <id>`
  - Remove the display entry by ID.
- **Set symbol** `set address name`
  - Assign a symbol name to the specified address.
- **Thread filters** `thread / t`
  - `t`: list all available threads.
  - `t + 0`: add a thread filter using thread index `0` from `info t`. This is not a raw `tid`.
  - `t - 0`: remove the thread filter at index `0`.
  - `t all`: remove all thread filters.
  - `t +n threadname`: add a thread-name filter.
- **Disassembly view** `list / l / disassemble / dis`
  - `l`: print 10 instructions starting at the current PC.
  - `l 0x1234`: print 10 instructions at the specified memory address.
  - `l 0x1234 20`: print 20 instructions at the specified memory address.

## MCP Mode

[README_mcp.md](README_mcp.md)

## Compilation

1. Prepare the environment.

   This project cross-compiles from x86 Linux.

   ```shell
   sudo apt-get update
   sudo apt-get install golang-1.18
   sudo apt-get install clang-14
   export GOPROXY=https://goproxy.cn,direct
   export GO111MODULE=on
   ```

2. Download and unpack the Android NDK, then update `NDK_ROOT` in `build_arm.sh`.

3. Build.

   ```shell
   git clone --recursive https://github.com/ShinoLeah/eDBG.git
   ./build_env.sh
   ./build_arm.sh
   ```

### macOS Compilation

On macOS you can use `Makefile_macOS` directly. It runs the repository's Linux `bpftool` through Docker, which avoids the problem that macOS cannot execute `bpftool` directly.

```shell
make -f Makefile_macOS NDK_ROOT=$HOME/Library/Android/sdk/ndk/27.0.12077973 clean all
```

You can also use the default `Makefile` as long as you pass a valid `NDK_ROOT`. On macOS, `genbtf` automatically uses Docker.

## Implementation Notes

- All breakpoints are implemented with uprobes. If avoiding detection matters to you, see the article below.
- `step`, `next`, `until`, and `finish` use hardware breakpoints by default, except on branch instructions where uprobes are still used. This keeps them out of user-space detection paths. If the feature does not work well on your target, try `prefer=hardware` or `prefer=uprobe`.
- It is recommended to place `b` breakpoints on branch instructions and combine them with stepping.
- [Advanced eDBG usage: avoiding observable uprobes signatures](https://www.sh1no.icu/posts/28348c4/)

## References

- [SeeFlowerX/stackplz](https://github.com/SeeFlowerX/stackplz/tree/dev)
- [pwndbg](https://github.com/pwndbg/pwndbg)

## Support

- Star the repo if it is useful to you.
- Issues and pull requests are welcome.
