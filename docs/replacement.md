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

## Interoperable templates

Explicit go-expand-v1 implements Go expansion names/numeric ambiguity, escaped
dollars and unmatched/unknown empty substitutions. ecmascript-replace-v1 supports
whole-match, named/numeric captures, literal dollars and prefix/suffix tokens
with JS numeric fallback rules. Pattern syntax still selects no template dialect.
Existing braced/literal behavior stays unchanged. Go oracle comparisons and
independent Node24.19.0 fixtures (including $01 numeric fallback and prefix/suffix)
test these additions. PCRE2 replacement remains
unsupported; native match budgets and extraction caps are not bypassed.
