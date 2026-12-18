# next-ip

<div align="center">
  <img src="https://raw.githubusercontent.com/hoverkraft-tech/next-ip/main/.github/logo.svg" alt="Next IP logo" width="200" />
</div>

---

[![Main - Continuous Integration](https://github.com/hoverkraft-tech/next-ip/actions/workflows/main-ci.yml/badge.svg)](https://github.com/hoverkraft-tech/next-ip/actions/workflows/main-ci.yml)
[![GitHub release](https://img.shields.io/github/v/release/hoverkraft-tech/next-ip)](https://github.com/hoverkraft-tech/next-ip/releases/latest)
[![PRs welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://github.com/hoverkraft-tech/next-ip/blob/main/CONTRIBUTING.md)
[![License](https://img.shields.io/github/license/hoverkraft-tech/next-ip)](LICENSE)

## Overview

Next IP prints the next IPv4 or IPv6 addresses within a subnet, one per line.

```console
$ next-ip 192.0.2.12/24
192.0.2.13
```

## Installation

**[Download the latest release](https://github.com/hoverkraft-tech/next-ip/releases/latest)** for your platform.
The executable runs without Go. On Linux and macOS, use `uname -m` to choose
x64 for `x86_64` or ARM64 for either `arm64` or `aarch64`. Windows builds target x64.

Download the executable for your platform and `checksums.txt` from the same
release into an empty directory. Before renaming the file, compare its SHA-256
hash with the entry for its filename in `checksums.txt`.

| Platform             | Show the SHA-256 hash                 | Rename the verified file                                       |
| -------------------- | ------------------------------------- | -------------------------------------------------------------- |
| Linux                | `sha256sum next-ip_*_linux_*`         | `mv next-ip_*_linux_* next-ip`                                 |
| macOS                | `shasum -a 256 next-ip_*_darwin_*`    | `mv next-ip_*_darwin_* next-ip`                                |
| Windows (PowerShell) | `(Get-FileHash .\next-ip_*.exe).Hash` | `Get-Item .\next-ip_*.exe \| Rename-Item -NewName next-ip.exe` |

On Linux and macOS, run `chmod +x next-ip`, then `./next-ip 192.0.2.12/24`.
On Windows, run `.\next-ip.exe 192.0.2.12/24` in PowerShell.
Both commands print `192.0.2.13`. To run `next-ip` from any directory, move
the executable to a directory on your `PATH`.

### With Go

Install the command into your Go binary directory.

```sh
go install github.com/hoverkraft-tech/next-ip/cmd/next-ip@latest
```

Add the directory printed by `go env GOBIN` to your `PATH`. If it is empty,
use the `bin` directory under the path printed by `go env GOPATH`.

You can also try Next IP without installing the command or cloning the repository.

```sh
go run github.com/hoverkraft-tech/next-ip/cmd/next-ip@latest 192.0.2.12/24
```

## Usage

Use `next-ip [options] <address/prefix>`. The starting address is excluded.
Count and step must be positive. The step applies to the first result too.

```console
$ next-ip --count 3 --step 2 --mask 192.0.2.12/24
192.0.2.14/24
192.0.2.16/24
192.0.2.18/24

$ next-ip 2001:db8::ff/64
2001:db8::100

$ next-ip -c 2 -s 2 -m 2001:db8::fe/64
2001:db8::100/64
2001:db8::102/64
```

| Option          | Default | Effect                                |
| --------------- | ------- | ------------------------------------- |
| `-c`, `--count` | `1`     | Number of addresses to print          |
| `-s`, `--step`  | `1`     | Distance between successive addresses |
| `-m`, `--mask`  | Off     | Keep the prefix length in the output  |

### Subnet boundaries and scripting

Next IP does not probe the network or skip reserved addresses. For example,
the address after `192.0.2.254/24` is `192.0.2.255`, the subnet's broadcast address.

Requesting two addresses from that starting point would cross the subnet
boundary. The command writes an error to standard error and prints no partial
list. Check the exit status before using the output in a script.

| Exit status | Meaning                                            |
| ----------- | -------------------------------------------------- |
| `0`         | Success                                            |
| `1`         | Invalid arguments, invalid CIDR or subnet exceeded |
| `2`         | Unknown option or an invalid option value format   |

## Go library

Import [`github.com/hoverkraft-tech/next-ip`](https://pkg.go.dev/github.com/hoverkraft-tech/next-ip)
as `nextip` and call `nextip.NextIPs` or `nextip.NextIPsWithStep`.

## Contributing

See [Contributing](https://github.com/hoverkraft-tech/next-ip/blob/main/CONTRIBUTING.md)
and the [development guide](https://github.com/hoverkraft-tech/next-ip/blob/main/docs/development/README.md).

## License

[Apache License 2.0](LICENSE)
