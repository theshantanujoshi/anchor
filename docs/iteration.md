# Bounded iteration

Pattern.Iterator(ctx,input,IterationOptions) returns isolated mutable iteration
state; Pattern.FindAll collects it. MaxMatches defaults to 1000 (maximum 10000),
MaxBytes defaults to 4 MiB. Limits return typed errors; FindAll returns accumulated
matches plus the error. Spans remain absolute byte offsets and assertions always
see the original input. Project/Go suppress empty matches adjacent to a previous
match; JS uses its empty-match progress rules and reports unrepresentable UTF-16
progress when non-u progression would split a supplementary scalar.

Cancellation is checked between steps and at NFA input positions. Node execution
is killed on context expiry. regexp2 stops within its configured coarse timeout;
a context cannot force its internal clock to check sooner. Go standard matching
is linear and bounded by the input/result caps, with context checked before and
after the standard call. Pattern is reusable concurrently; each Iterator belongs
to one caller. CLI: regex find-all --max-matches 1000 PATTERN INPUT.
