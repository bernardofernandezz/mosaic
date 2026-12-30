# Install

MOSAIC is one program for Linux, WSL2 and Windows, on x86-64 and ARM64. It needs no root and no Administrator rights.

v0.0.1 has no files for ARM64. They come with the next release.

## Script

On Linux and WSL2:

```sh
curl -fsSL https://raw.githubusercontent.com/bernardofernandezz/mosaic/main/scripts/install.sh | sh
```

On Windows, in PowerShell:

```powershell
irm https://raw.githubusercontent.com/bernardofernandezz/mosaic/main/scripts/install.ps1 | iex
```

The script downloads the latest release, checks its checksum and installs it for your user only: into `~/.local/bin`, or
into `%LOCALAPPDATA%\Programs\mosaic`, which it adds to your `PATH`. To read it first, open
[install.sh](../../scripts/install.sh) or [install.ps1](../../scripts/install.ps1). The top of each one says how to
choose a version or another directory.

## By hand

Download the file for your system from the [releases](https://github.com/bernardofernandezz/mosaic/releases):

| Platform | File |
| --- | --- |
| Linux, WSL2 | `mosaic-<version>-linux-amd64` |
| Linux on ARM64 | `mosaic-<version>-linux-arm64` |
| Windows | `mosaic-<version>-windows-amd64.exe` |
| Windows on ARM64 | `mosaic-<version>-windows-arm64.exe` |

Rename it to `mosaic`, or `mosaic.exe` on Windows, and put it into a directory of your `PATH`. On Linux, also make it
executable with `chmod +x mosaic`.

## With Go

This needs [Go](https://go.dev/dl/) 1.26 or newer:

```sh
go install github.com/bernardofernandezz/mosaic/cmd/mosaic@latest
```

## Update

Install it again in the same way. The [changelog](../../CHANGELOG.md) says what is new, and what may break a script.

A running daemon keeps the old version until you restart it. On Windows it also keeps the program from being replaced, so
stop it first there:

```sh
mosaic daemon stop      # agents are not affected
mosaic daemon start
```

## Remove

1. Run `mosaic daemon stop`.
2. Delete the program. If the script installed it, that is `~/.local/bin/mosaic`, or the directory
   `%LOCALAPPDATA%\Programs\mosaic` and its entry in the `PATH` of your user.
3. Delete the [state directory](configuration.md#files), and the configuration if you wrote one. MOSAIC writes nowhere
   else.

## Next steps

- [Look at your first agent](README.md#quickstart)
- [Read the list](agents.md#the-list)
- [Start the daemon with your shell](daemon.md#start-and-stop)
