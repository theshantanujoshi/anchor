# Single-pass NFA search

Tagged search now carries ordered starting positions through a single input
scan. Threads at the same state/position retain the earliest highest-priority
path; pending candidates preserve First/Longest behavior. Search, SearchFirst,
and public capture searches share this implementation. Tests compare against the
pre-optimization restart implementation on generated ambiguous/capture/assertion
inputs. Input positions observe cancellation; compiled state/capture-cell limits
bound working state. Complexity depends on input length, states, transitions and
capture slots; capture copying is not constant-cost. This is not a DFA claim.

Windows/amd64, Ryzen 5 5600H, go1.26.2, one-iteration diagnostic benchmark,
a+b on 2048 a characters (unsuccessful): single pass 1.21 ms / 1.06 MB / 14341
allocations; restart 804 ms / 638 MB / 10497062 allocations. These measurements
are workload evidence, not a general speed guarantee. Reproduce with go test
./matcher -run '^$' -bench Search -benchtime=1x -benchmem.

## M15 additions

NewCompileCache is explicit, with entry/charged-byte/TTL caps, concurrent compile
deduplication, bounded in-flight keys, LRU eviction and Clear. Keys include source,
all serialized compile/parser options, runtime version and explicit JS runtime
identity. Only inspectable NFA patterns are retained; opaque native/Go compiled
memory cannot be safely charged and is returned uncached. Charged bytes include
retained NFA state/transition/range capacity and metadata; allocator overhead is
estimated conservatively, not a process-RSS guarantee.

CompileOptions.EnableOptimizations enables a proven mandatory literal-prefix
filter. It skips impossible starting positions while retaining the original NFA,
source AST, policy, assertions and capture executor. Differential search/iteration
tests cover ordering, Unicode and flags. No speculative DFA is enabled.
Five-iteration Windows diagnostic workload (4096 x characters, needle(a+)):
baseline1.06ms/737KB/16389 allocations; prefix rejection0.28us/0 allocations.
Other workloads include successful search, Unicode captures, compilation and
extraction. scripts/bench.ps1 and manual benchmark CI record repeated samples;
only a deterministic allocation budget is gated, not fragile wall-time ratios.
