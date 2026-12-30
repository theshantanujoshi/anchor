# Streaming decision and implemented subset

FindAllReader supports nonempty literal expressions (including a noncapturing
literal group) only. KMP scans validated UTF-8 scalars with a4096-byte reader and
pattern-sized prefix table; matches/captures are absolute bytes, nonoverlapping.
Captures, anchors, classes, repetition, references and assertions are rejected
rather than buffered without bounds. Default input64MiB (maximum1GiB),1000
matches (maximum10000). The caller must close or cancel a blocking reader;
context checks occur between reads. Chunk-partition tests split supplementary
scalars and literal matches at every small partition. This is a proceed decision
for literal streaming only, not a universal regex reader implementation.

Pattern.Scan is a separate bounded record workflow. It validates each UTF-8
record, strips LF and preceding CR for matching, retains original byte offsets,
and reports one-based line and scalar column. A final unterminated record is
processed; no artificial empty record is added after final LF. Defaults:64MiB
file,1MiB record,1000 matches and4MiB serialized result budget. CLI scan PATTERN
[FILE...] uses stdin for '-' or no files, JSONL or explicit text output, sequential concurrency1,
maximum128 explicit files and no directory/symlink traversal. It fails on the
first input error; previously emitted JSONL remains valid partial output.
