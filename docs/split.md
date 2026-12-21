# Split contract

Pattern.Split(ctx,input,SplitOptions) retains leading/trailing/adjacent empty
fields from nonempty delimiters. Zero-width separators at input start/end are
ignored; internal ones split normally with iterator progress. IncludeCaptures is
explicit and defaults false; unmatched delimiter captures become empty fields.
MaxParts defaults to 1000 (maximum 10000) and counts every emitted field including
captures; if a complete delimiter expansion would exceed it, the remaining input
is one final unsplit field. MaxBytes and iterator limits bound output/work.
CLI regex split --max-parts N --include-captures PATTERN INPUT emits JSON.
This is an Anchor extraction contract independent of backend split defaults.
