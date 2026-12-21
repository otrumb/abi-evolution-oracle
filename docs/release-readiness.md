# Local Release Readiness

Production release preparation began only after independent closure PASS at
commit `c7e9ca7a0a0cede919f3036df27625bbed0e76ff` on 2026-10-06.

This append-only status records local release readiness. It does not alter the
historical publication lock, correction log, experiment limitations, or prior
evidence. No remote, push, tag, release, outreach, or adoption claim occurred
during preparation. The later user authorization is recorded separately in
`publication-authorization.json`; it permits only repository creation, main
push, the `v0.1.0` tag, and that release. Outreach, adoption claims, package
publication, and history rewriting remain forbidden.

Release readiness requires both Windows and Ubuntu validation, checked-in
evidence scoring, frozen corpus verification, archive extraction and smoke
tests, checksum verification, line-ending materialization tests, and a clean
repository with no configured remote. Final local gate results belong in the
task closure report; public release remains a separate explicit action.

## v0.1.1 local candidate (2026-12-20)

Prepared from merged commit `0c0a702c2ad745b0e88e684c70e78915d97c6e34` in a
separate detached worktree. Active release validators and archive names target
v0.1.1; CI and release builds retain pinned Go 1.27.5. Local Windows packaging
and verification are separate from Ubuntu validation and publication readiness.
The publication job is unconditionally disabled, including draft creation,
pending separate explicit user authorization. The historical v0.1.0 receipt in
`publication-authorization.json`, frozen corpus and evidence, and prior release
provenance remain unchanged. Exact local check results belong in the task
closure report. No v0.1.1 publication authorization is recorded here.

## v0.1.1 separate authorization

The user explicitly selected "Phat hanh ca hai" (publish both releases),
including a separate ABI v0.1.1 authorization PR, merge, tag push, and publication
after checking draft assets. Bridge is already published. This choice is
recorded in `publication-authorization-v0.1.1.json`; it does not replace the
historical receipt. No authorization timestamp or future merge SHA is asserted.

Local preparation uses verified live main
`1e09bc0e3efbb0c854a1ca55165531ca9a3c6883` in an isolated Windows worktree.
The release job is scoped to `otrumb/abi-evolution-oracle`, `push`, and
`refs/tags/v0.1.1`. It runs the existing policy suite against the exact source
SHA before draft creation and still requires both OS validations and packaging.
Release creation retains `--draft` and `--verify-tag`. A maintainer must verify
the draft's two archives and SHA256SUMS before manually publishing; the workflow
does not publish automatically. The local task performs no commit, push, PR,
merge, tag, or release action. Corpus, evidence, and v0.1.0 remain unchanged.
