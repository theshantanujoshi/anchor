# Review artifacts and platform support

Go 1.26.2 builds the pure-Go baseline/project/Go library and CLI for Windows,
Linux and macOS on amd64/arm64. Node v24.19.0 is optional for ECMAScript. PCRE2
validation additionally needs npm ci --ignore-scripts --prefix runtimes; deployed
installations may set ANCHOR_PCRE2_MODULE to the absolute pcre2-wasm package path.
PCRE2 execution remains unavailable. No CGO is required for normal use.

scripts/release.ps1 builds six review archives, version/revision metadata and
SHA256SUMS with trimpath and CGO disabled. Archives contain the CLI, upstream
license, third-party license text and install/support notes. Verify SHA256SUMS,
extract for the correct platform, then run regex version and regex help.
Optional Node/WASM dependencies are installed separately, not silently bundled.
The manual packaging workflow uploads review artifacts only; publication and
stable release tags require a separate release decision.

CI covers Windows/Linux/macOS unit/conformance, vet/build, race checks with CGO,
parser fuzz smoke and version/inspection smoke checks. Local Windows tests/build/
vet/fuzz and cross-builds can be verified here; CI/race outcomes must not be
claimed until the remote jobs actually run after scheduled pushes.
