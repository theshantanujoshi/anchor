# Third-party attribution

The original three-thirds/regex-parser is MIT licensed; retain LICENSE and
upstream provenance. github.com/dlclark/regexp2 v1.12.0 is MIT licensed and is
included in Go binaries; see its LICENSE in the pinned module source.

Optional Node runtime is independently installed, under Node.js and bundled
component licenses. Optional pcre2-wasm 10.49.3 is MIT licensed; it bundles PCRE2
under BSD-3-Clause WITH PCRE2-exception. Its LICENSE and NOTICE are installed by
npm ci --prefix runtimes and must accompany any redistribution of that package.
No Node or PCRE2 WASM binary is included in Anchor's CLI archives.
