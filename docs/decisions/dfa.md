# Bounded DFA decision

The experimental boolean-only lazy cache rejects captures, assertions, lazy
priority and advanced nodes. Limits: at most 4096 cache entries and at most 1 MiB
of serialized keys/state references (plus runtime container overhead). Exhaustion
restarts the existing NFA for an identical result. Tests force churn/exhaustion
and compare every result with NFA matching. Production routing does not use it.

Defer shipping. Windows/amd64 Ryzen 5 5600H / go1.26.2, 100 iterations,
(?:a|b)*b on 256 alternating characters: prototype 178 us / 39 KB per call;
NFA 89 us / 35 KB. String-key construction outweighs any reuse in this workload.
Reproduce: go test ./internal/experiments -run '^$' -bench DFA -benchtime=100x
-benchmem. These measurements do not justify a production acceleration claim.
