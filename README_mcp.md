# eDBG MCP

## Overview

- The phone-side `eDBG` binary exposes an HTTP MCP server.
- The host forwards the port with `adb forward`.
- The host-side `edbg-mcp-install` command installs MCP configuration into supported AI clients.
- The installer is a standalone host utility. It does not run on the phone and is not bundled into the Android target binary.

Default MCP URL:

```text
http://127.0.0.1:19810/mcp
```

## Usage

1. Download the latest [Release](https://github.com/ShinoLeah/eDBG/releases) build and the installer for your host platform.

2. Install the MCP tool on the host.

   ```shell
   ./edbg-mcp-install --install
   ```

3. Push `eDBG` to the device and run it in MCP mode.

   ```shell
   adb push eDBG /data/local/tmp
   adb shell
   su
   chmod +x /data/local/tmp/eDBG
   ./data/local/tmp/eDBG --mcp
   ```

   If `--mcp-port` is not specified, eDBG listens on `19810`.

4. Forward the port locally.

   ```shell
   adb forward tcp:19810 tcp:19810
   ```

## MCP Runtime Behavior

- `--mcp` forces `-prefer uprobe -show-vertual`, which disables hardware-breakpoint and single-step related features.
- No startup breakpoint is installed automatically.
- eDBG starts in standby mode and does not launch the target app automatically.
- In the initial standby state there is no selected target yet, so the first safe action is `attach(package, library)`.
- After a target is selected but before the app is launched, only `attach`, `break`, `info_break`, `info_file`, breakpoint-management commands, and `run` are allowed.
- The MCP `break` tool always interprets the supplied offset as a virtual offset, equivalent to `vbreak`.
- `attach` sets the current `package` and `library`.
- `run` launches the attached target app directly with `am start`.
- `continue` blocks until a breakpoint is actually hit.
- `quit` only clears the current MCP context and returns to the initial standby state. It does not stop the MCP server.

## Building the Installer

The repository includes a dedicated installer makefile:

```shell
make -f Makefile_installer current
make -f Makefile_installer all
```

Artifacts are written to:

```text
bin/
```

By default it builds these desktop targets:

- `darwin_amd64`
- `darwin_arm64`
- `linux_amd64`
- `linux_arm64`
- `windows_amd64`
- `windows_arm64`

## Installer Usage

```shell
./edbg-mcp-install --list-clients
./edbg-mcp-install --install
./edbg-mcp-install --install --clients codex,cursor,claude
./edbg-mcp-install --project --install --clients cursor,vscode,zed
./edbg-mcp-install --config
```

If you change `--mcp-port`, or use a different forwarded local port:

```shell
./edbg-mcp-install --install --url http://127.0.0.1:23456/mcp
```

To uninstall the configuration:

```shell
./edbg-mcp-install --uninstall
./edbg-mcp-install --uninstall --clients codex,cursor
```

## Supported AI Clients

You can inspect the current client list with:

```shell
./edbg-mcp-install --list-clients
```

The current implementation covers:

- Claude
- Claude Code
- Cursor
- VS Code
- VS Code Insiders
- Codex
- Cline
- Roo Code
- Kilo Code
- Windsurf
- Zed
- Gemini CLI
- Qwen Coder
- Copilot CLI
- Amazon Q
- LM Studio
- Opencode
- Warp
- Kiro
- Trae
- Augment Code
- Qodo Gen

## Notes

- The installer writes JSON or TOML depending on the client's configuration format.
- Use `--project` with clients that support project-level MCP configuration.
- Global installation only updates clients whose configuration directory already exists, to avoid creating unrelated directories unintentionally.
- `Codex` configuration is written to `~/.codex/config.toml`.
