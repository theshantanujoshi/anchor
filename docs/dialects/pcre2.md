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
parse acceptance does not imply execution support. Every pcre2-10.49 Compile request
returns unsupported_pcre2_execution; analysis exposes parse-only status.
The standalone tests/oracles/pcre2.mjs generator records actual native syntax acceptance and capture counts. TestPCRE2Conformance verifies those fixtures and mandatory execution rejection. Full/search capture execution conformance remains blocked by the recorded backend decision, not certified by these parse fixtures.

## Separate native execution profile

`pcre2-10.47` selects python-pcre2 0.7.1 with native PCRE2 10.47. Install the
hash-locked requirements in runtimes/python-requirements.txt; deployments set
ANCHOR_PCRE2_PYTHON_PATH to the installed package directory. No Node or CGO is
needed for this route. Validation and matching run in isolated Python processes.

The profile enables UTF/UCP/LF and the binding's PCRE2_ALT_BSUX option, disables
JIT and rejects backslash-C. ALT_BSUX changes JavaScript-style hex/Unicode escape
handling, so this is an explicitly configured profile rather than default PCRE2.
Native source metadata/capture vectors remain authoritative. Duplicate names
are rejected because the result model maps one name to one numeric slot.

Use First policy; Auto chooses the pcre2-native backend. Search/full return
UTF-8 byte spans, including assertion captures outside group zero. Full matching
anchors consumption before execution; reset-start can report a narrower span.
Native iteration/extraction and internal history/tracing are not certified and
return explicit unsupported results.

CompileOptions.PCRE2Limits defaults to match=1000000, depth=1000 and heap=32768
KiB, with maxima 10000000/10000/65536. Pattern-supplied LIMIT overrides reject.
Parent wall-clock cancellation kills the process (default 100ms, maximum 1s);
allow 1s when process startup needs headroom. Limit errors are distinct from
no-match. Output, input and source caps apply independently; no total RSS bound
is claimed. The supplied wheel determines supported Python/platform combinations.

`scripts/build-pcre2-oracle.py` builds a standalone C interpreter from the same
pinned PCRE2 release, independently of the Python binding. pcre2_oracle_test.go
compares full/search ordering and vectors, including Unicode and specialized
examples. Set ANCHOR_REQUIRE_PCRE2_ORACLE=1 to fail on an absent oracle. Required
native/oracle jobs pass on Windows/Linux/macOS; see
[verification](../certification-2026-12-31.md). The broader independent error/limit
corpus remains open. Parsing with 10.49 never silently executes using 10.47.
