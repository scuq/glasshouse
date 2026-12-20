---
id: F003
title: Repository layout, eBPF build, and the package of the hub
status: done
phase: P02
tags: [build, packaging]
decisions: [ADR-006]
files: []
---

## Goal
The repository builds `glasshouse-hub` and `ghctl` with their eBPF programs and gives a Debian package from an apt repository of glasshouse.

## Requirements
- One Go module, without cgo. The eBPF programs are C, and the build puts them into the binary.
- The build gives Debian packages for amd64 and arm64.
- A signed apt repository of glasshouse on GitHub Pages holds the packages, and the install script adds it.
- The package installs the systemd unit of the hub with its sandbox settings. The hub starts before the first user session.
- The checks of the build are vet, the tests, and a check for known defects of the dependencies.

## Acceptance
make check debs builds glasshouse-hub for amd64 and arm64, CI checks the generated eBPF code, and tag v0.1.0 published the signed repository at https://scuq.github.io/glasshouse/ with key 66AF569698C278B3BA64E7CC6616462EB0602A9C. install.sh installs glasshouse-hub from it, and test/vm.sh test on arm64 passes all six checks, also glasshouse-hub runs in the mode observe.
