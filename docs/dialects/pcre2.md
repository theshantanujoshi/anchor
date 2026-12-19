# PCRE2 10.49 parse profile

The optional native grammar uses pcre2-wasm 10.49.3 (MIT wrapper; PCRE2 BSD-3-Clause
WITH PCRE2-exception), installed by npm ci --prefix runtimes. Its package lock
pins the distribution integrity. Node validation is isolated in a killed process.
UTF/UCP are enabled, LF newline is selected, and backslash-C is prohibited to
avoid byte-splitting scalars. Options.Flags accepts i/m/s/x/U. Inline PCRE2
options follow the native grammar and can override newline conventions.

Ordinary/named captures and references, lookaround, atomic/possessive forms, and
specialized constructs use actual PCRE2 validation, retained as a Native source
node. Metadata records capture count from the actual compiled pattern. Specialized
parse acceptance does not imply execution support. Every PCRE2 Compile request
returns unsupported_pcre2_execution; analysis exposes parse-only status.
The standalone tests/oracles/pcre2.mjs generator records actual native syntax acceptance and capture counts. TestPCRE2Conformance verifies those fixtures and mandatory execution rejection. Full/search capture execution conformance remains blocked by the recorded backend decision, not certified by these parse fixtures.
