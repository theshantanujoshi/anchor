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
