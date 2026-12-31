# Review packages and installation

The canonical Go module is `github.com/theshantanujoshi/anchor` (package `regex`),
with Go 1.26.2 as the tested toolchain. No stable tag, registry upload or hosted
service is published by these milestones.

Run `./scripts/release.ps1 -Version v0.2.0-preview` to build review archives for
Windows/Linux/macOS on amd64/arm64. Each archive contains `regex`, `anchor-lsp`,
`anchor-playground`, version/revision metadata, LICENSE, third-party license text
and these installation notes. Builds use trimpath and disable CGO. The manual
release workflow uploads review artifacts only.

Verify the archive against SHA256SUMS before extracting. On Windows:

```powershell
./scripts/install.ps1 -Archive ./anchor-v0.2.0-preview-windows-amd64.zip -Checksums ./SHA256SUMS -Destination ./anchor-tools
./anchor-tools/regex.exe version
./anchor-tools/anchor-lsp.exe -version
./anchor-tools/anchor-playground.exe -version
```

The installer validates the checksum and rejects entries outside the explicit
destination. It does not change PATH or register services. On Unix use
`sha256sum -c SHA256SUMS` (macOS: `shasum -a 256 -c SHA256SUMS`), extract the
matching tar.gz, then run the same commands without `.exe`. Add the directory to
PATH if desired. Upgrade by extracting a verified archive into a new directory
and switching PATH; uninstall by removing that directory and any editor launch
configuration. Pure-Go matching, LSP and the local playground work offline.

From source, `go install ./cmd/regex ./cmd/anchor-lsp ./cmd/anchor-playground`
builds the commands. Installation from the public canonical module was also
verified using an empty module cache and this pinned implementation revision:

```powershell
go install github.com/theshantanujoshi/anchor/cmd/regex@f7d6015684be
go install github.com/theshantanujoshi/anchor/cmd/anchor-lsp@f7d6015684be
go install github.com/theshantanujoshi/anchor/cmd/anchor-playground@f7d6015684be
```

These commands install a revision, not a stable tagged release. Source installs
use default dev build labels; review archives embed their version and revision.

Optional runtimes are installed separately:

- ECMAScript: Node v24.19.0, installed locally.
- PCRE2 10.49 parse-only: additionally `npm ci --ignore-scripts --prefix runtimes`;
  deployments may set ANCHOR_PCRE2_MODULE to the absolute pcre2-wasm package path.
- PCRE2 10.47 execution/project insensitive references: Python and
  `python -m pip install --require-hashes -r runtimes/python-requirements.txt --target runtimes/python`.
  Outside the checkout set ANCHOR_PCRE2_PYTHON_PATH to that installed directory.
  The bridge requires python-pcre2 0.7.1 and PCRE2 10.47 exactly. For offline
  installs download the locked wheels beforehand and use pip's local directory.

These runtimes and their licenses are not bundled in Anchor archives. See
THIRD_PARTY_LICENSES.md before redistributing an optional runtime.
`regex inspect --dialect pcre2-10.47 a` checks availability;
`regex search --dialect pcre2-10.47 --policy leftmost-first --timeout 1s a a`
checks execution. Missing runtimes return explicit errors.

See editor.md for the standalone stdio LSP (not an editor-store extension) and
playground.md for the offline browser UI.

The [31 December verification](certification-2026-12-31.md) records passing
Windows/Linux/macOS native, race and amd64 package-install jobs, six-target
archive builds, browser E2E/accessibility and a public module install. Download
`anchor-review-packages` from the linked package workflow for those review
archives and SHA256SUMS. ARM64 archives are cross-built, not certified across a
complete runtime-install matrix. Broader independent PCRE2 limit conformance and
manual editor/screen-reader checks remain open. Stable v1 still requires the
remaining acceptance items and a separate reviewed publication decision.
