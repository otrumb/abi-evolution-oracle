# ABI Evolution Oracle

`abi-evolution-oracle` is a reproducible experiment and CLI for measuring
Ethereum ABI consumer compatibility across frozen old/new ABI pairs. It executes
go-ethereum decoding, `abigen` source generation and compilation, event layout
probes, collision handling, structural controls, and a pinned `abidiff` baseline.

## Bounded evidence, not deployment advice

Reports consumer compatibility evidence only for tested corpus,
consumers, versions, and configurations. Runtime behavior, storage compatibility,
and security are not assessed. Deployment compatibility is unknown. Demand and
adoption are unvalidated. Results must not be generalized into universal
safe/breaking claims.

## Problem this solves

ABI changes can affect decoding, generated Go bindings, and event layouts
differently. Use the frozen cases to inspect those consumer-specific results
and recompute the recorded experiment's score.

## Install v0.1.1

Download the Windows amd64 or Linux amd64 archive and `SHA256SUMS` from
[release v0.1.1](https://github.com/otrumb/abi-evolution-oracle/releases/tag/v0.1.1).
Verify the archive hash against `SHA256SUMS`, then extract the CLI and put it on
your `PATH`. The prebuilt CLI does not require Go.

Or install the pinned Go module (Go 1.27.5 is the release toolchain):

```bash
go install github.com/otrumb/abi-evolution-oracle/cmd/abi-evolution-oracle@v0.1.1
```

### Build from source

Current source requires Go 1.25.0 or newer. CI and release builds pin Go 1.27.5,
a supported stable patch released on December 8, 2026, listed in the
[Go release history](https://go.dev/doc/devel/release#go1.27).
The module minimum is a compatibility floor, not a recommended security baseline;
Go 1.25 is outside upstream support. Use Go 1.27.5 for source builds.

```bash
export GOTOOLCHAIN=local
export CGO_ENABLED=0
go build -trimpath -o abi-evolution-oracle ./cmd/abi-evolution-oracle
```

PowerShell uses `$env:GOTOOLCHAIN='local'` and `$env:CGO_ENABLED='0'`.

## Verify the corpus and score frozen evidence

From the [v0.1.1 source tree](https://github.com/otrumb/abi-evolution-oracle/tree/v0.1.1)
root, use the installed CLI on `PATH` to validate the corpus and recompute its
recorded score. The archive and `go install` do not install `corpus/` or
`evidence/`. Use a new `evidence-score` directory for the copy so scoring leaves
the checked-in evidence untouched. These commands need no `abigen`, `abidiff`, or RPC:

```bash
abi-evolution-oracle verify-corpus
test ! -e evidence-score &&
  cp -R evidence evidence-score &&
  abi-evolution-oracle score evidence-score evidence-score/gates.json
```

PowerShell:

```powershell
abi-evolution-oracle verify-corpus
& {
    if (Test-Path -LiteralPath 'evidence-score') { throw 'Choose a new evidence-score directory' }
    Copy-Item -Recurse -LiteralPath 'evidence' -Destination 'evidence-score' -ErrorAction Stop
    abi-evolution-oracle score evidence-score evidence-score/gates.json
}
```

For a smoke test from source, replace `abi-evolution-oracle` with
`go run ./cmd/abi-evolution-oracle` in both CLI commands. Both should exit `0`.

`verify-corpus` validates corpus shape, hashes, provenance, and expectations.
`score` writes `score.json` inside the given evidence directory
(`evidence-score/score.json` here). It uses recorded observations, baseline
records, corpus verification, and the supplied gate file. Those recorded gates
belong to the frozen evidence, not to a fresh replay. `score` does not rerun
the consumers or validate a new ABI pair.

## Experiment scope and internals

The checked-in corpus contains exactly 50 original synthetic cases: 12
directional, 12 name-only, 12 event, 8 collision, and 6 structural cases. The
corpus is frozen and dedicated under CC0-1.0; no public ABI was copied.

The recorded experiment uses:

- Go 1.24.0 with `GOTOOLCHAIN=local` and `CGO_ENABLED=0`
- go-ethereum and `abigen` v1.15.11
- `jay-tank/abidiff` commit `c9488370c95cd0f9406d3fbec6aa26cc95c1f3b6`

That Go version records the original experiment. Current source uses
`golang.org/x/crypto` v0.52.0 and its required `golang.org/x/sys` v0.45.0.
Current source uses go-ethereum v1.17.0. The independently supplied `abigen`
remains pinned to v1.15.11 as the generation reference. Frozen corpus and
evidence remain unchanged; local compatibility checks do not establish closure
of the five pre-merge Dependabot alerts.

The checked-in evidence reports a technical score of 100/100 for this experiment.
That score is experiment evidence, not market validation.

## Additional commands

Run from repository root with the supplied tool paths:

```bash
go run ./cmd/abi-evolution-oracle probe-one D06 /path/to/abigen
go run ./cmd/abi-evolution-oracle run /tmp/evidence /path/to/abidiff /path/to/abigen
```

- `probe-one` executes one fixture with a supplied `abigen` v1.15.11 binary.
- `run` executes all probes and the supplied pinned baseline into a chosen
  evidence directory. It performs no live RPC.

Exit code `0` means command success, `1` means execution or validation failure,
and `2` means invalid command usage.

## Replay probes and baseline separately

Build `abigen` from go-ethereum v1.15.11 and check out `abidiff` at the exact
commit above. Its CLI entry point is `src/cli.js` and needs Node 18 or newer.
Use a new `evidence-replay` directory for fresh results.

```bash
GOTOOLCHAIN=local CGO_ENABLED=0 GOBIN="$PWD/.tools" go install github.com/ethereum/go-ethereum/cmd/abigen@v1.15.11
git clone --no-checkout https://github.com/jay-tank/abidiff.git .tools/abidiff
git -C .tools/abidiff checkout c9488370c95cd0f9406d3fbec6aa26cc95c1f3b6
node .tools/abidiff/src/cli.js --help
go run ./cmd/abi-evolution-oracle run evidence-replay .tools/abidiff/src/cli.js .tools/abigen
```

`run` writes fresh `observations.jsonl` and `abidiff.jsonl` to `evidence-replay/`
and prints its summary, score, and verdict to stdout. On success it also explains
on stderr that replay is partial: it lacks independent gate evidence such as
determinism and test verification. Even when all probes and baselines pass, the
replay can report `73/NO-GO` and exit `0`: the exit code reports command success,
not a final technical verdict. Execution and validation errors still exit `1`.

`run` does not read the frozen gates or write `score.json`. Use `score` with the
recorded evidence and its gate file to reproduce the frozen `100/GO`; do not use
`evidence/gates.json` to score fresh replay results.

On Windows, use `.exe` for the `abigen` output. CI performs bounded full
baseline replay on Ubuntu only. No live RPC, credentials, provider allowlist,
or chain allowlist is used.

See [`evidence/final-verdict.md`](evidence/final-verdict.md),
[`docs/tdd-evidence.md`](docs/tdd-evidence.md), and
[`docs/correction-log.md`](docs/correction-log.md) for evidence and correction
history. Technical closure does not erase earlier corrections or historical
publication-lock semantics.

## License

Project source is MIT licensed; see [`LICENSE`](LICENSE). Corpus files under
`corpus/` are separately dedicated under CC0-1.0; see
[`corpus/LICENSE-CC0-1.0.txt`](corpus/LICENSE-CC0-1.0.txt). Third-party tools and
dependencies retain their own licenses and ownership.
