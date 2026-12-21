# Replacement contract

Pattern.Replace(ctx,input,template,ReplaceOptions) requires an explicit template
Dialect: anchor-braced-v1 accepts ${0}, ${1}, ${name}, and $$; literal-v1 inserts
text verbatim. Unmatched groups expand to empty. Unknown groups, malformed tokens,
and unsupported dialects are errors. Pattern syntax never selects template syntax.
ReplaceFunc accepts a callback instead; callback work itself cannot be forcibly
interrupted, so callbacks must cooperate with the caller's context.
First stops after one match; the default replaces all. Output is capped at 4 MiB
(or MaxBytes), and match limits come from Iteration. Errors return no partial text.
CLI: regex replace --template-dialect anchor-braced-v1 PATTERN INPUT TEMPLATE.
