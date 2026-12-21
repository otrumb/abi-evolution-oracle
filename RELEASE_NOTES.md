# ABI Evolution Oracle v0.1.1 release candidate

Local candidate from merged source `0c0a702c2ad745b0e88e684c70e78915d97c6e34`.
Current source uses go-ethereum v1.17.0, golang.org/x/crypto v0.52.0, and
golang.org/x/sys v0.45.0. CI and release builds pin Go 1.27.5.
Frozen corpus, recorded experiment versions, and evidence remain unchanged.
Publication, including draft creation, requires separate explicit authorization;
the release job remains disabled. The historical v0.1.0 authorization does not
authorize v0.1.1.

## Historical v0.1.0 release notes

First experimental release of a local CLI that reports consumer compatibility evidence for a frozen 50-case Ethereum ABI corpus and pinned consumer versions.

Included evidence covers directional result decoding, generated Go client compatibility, event filter and decode behavior, collision ambiguity, and structural controls. Linux amd64 and Windows amd64 archives include the CLI, MIT license, and README.

## Scope limits

Runtime behavior, storage compatibility, and security were not assessed. Deployment compatibility is unknown. Demand and adoption are unvalidated. Results apply only to the checked-in corpus, consumers, versions, and configurations.

The release does not provide a universal compatibility, safety, or contract-upgrade verdict.
