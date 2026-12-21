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

## Install v0.1.0

```bash
go install github.com/otrumb/abi-evolution-oracle/cmd/abi-evolution-oracle@v0.1.0
```

For a pinned source checkout:

Current source prepares a local v0.1.1 release candidate. Separate user approval
is recorded in `docs/publication-authorization-v0.1.1.json`. The release workflow
permits draft creation only for an exact v0.1.1 tag push on the owned repository,
after policy checks and both OS/package validations pass. Publication remains
manual after draft assets are verified.
The install command above refers to the published v0.1.0 release.

Current source requires Go 1.25.0 or newer. CI and release builds pin Go 1.27.5,
a supported stable patch released on December 8, 2026, listed in the
[Go release history](https://go.dev/doc/devel/release#go1.27).
The module minimum is a compatibility floor, not a recommended security baseline;
Go 1.25 is outside upstream support. Use Go 1.27.5 for source builds.
These requirements describe current source, not the published v0.1.0 tag.

```bash
export GOTOOLCHAIN=local
export CGO_ENABLED=0
go build -trimpath -o abi-evolution-oracle ./cmd/abi-evolution-oracle
```

PowerShell uses `$env:GOTOOLCHAIN='local'` and `$env:CGO_ENABLED='0'`.

## Minimal verify-corpus and score workflow

From the source checkout's repository root, validate the bundled corpus and
recompute its recorded score. These commands need no `abigen`, `abidiff`, or RPC:

```bash
go run ./cmd/abi-evolution-oracle verify-corpus
go run ./cmd/abi-evolution-oracle score evidence evidence/gates.json
```

`verify-corpus` validates corpus shape, hashes, provenance, and expectations.
`score` recomputes `evidence/score.json` from checked-in observations, baseline
records, corpus verification, and gate input. It does not rerun the consumers
or validate a new ABI pair.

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

## Reproduce checked-in evidence

Build `abigen` from go-ethereum v1.15.11 and check out `abidiff` at the exact
commit above. Its CLI entry point is `src/cli.js` and needs Node 18 or newer.

```bash
GOTOOLCHAIN=local CGO_ENABLED=0 GOBIN="$PWD/.tools" go install github.com/ethereum/go-ethereum/cmd/abigen@v1.15.11
git clone --no-checkout https://github.com/jay-tank/abidiff.git .tools/abidiff
git -C .tools/abidiff checkout c9488370c95cd0f9406d3fbec6aa26cc95c1f3b6
node .tools/abidiff/src/cli.js --help
go run ./cmd/abi-evolution-oracle run evidence-replay .tools/abidiff/src/cli.js .tools/abigen
go run ./cmd/abi-evolution-oracle score evidence evidence/gates.json
```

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
