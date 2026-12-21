# Portability and translation

compat.Check reports compatible/incompatible/uncertain nodes with source spans
and reasons. compat.Translate supports the resolved regular subset between
project-v1 and go-1.26 under explicit leftmost-first selection. Literals/classes,
ordered alternatives, captures/names, repetition preference, and assertions are
emitted with explicit resolved semantics. Output is validated in the target and
limited to 4096 bytes; unsupported empty project bodies and advanced forms fail.
Native ECMAScript/PCRE2 grammars are uncertain and have no certified conversion.
No lossy conversion or silent fallback is offered. CLI commands compat/translate
accept --target go-1.26|project-v1. Reference tests compare captured byte spans.
