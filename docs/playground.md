# Local playground

Run `go run ./cmd/anchor-playground` and open the printed loopback URL. The
packaged `anchor-playground` command has the same interface. Use `-addr
127.0.0.1:0` for an available port, Ctrl+C to stop, and `-version` for build
metadata. The listener only accepts literal loopback addresses.

Choose project-v1 or go-1.26, a match policy, a pattern and test text. Results
show byte spans, named/numbered captures, explanations and optional actual NFA
execution traces. Unicode highlighting converts byte spans before displaying
text. Project execution is restricted to the NFA; advanced patterns return an
explicit error. Go execution uses the standard library. NFA trace requests for
the Go executor return an explicit unsupported result.

Everything runs locally. Assets are embedded; no CDN, account, telemetry, hosted
matching or optional runtime download is required. The bridge uses same-origin
requests, an ephemeral token, a restrictive content policy and loopback Host
validation. Limits are 4096 pattern bytes, 64 KiB subject, 100 matches, 1 MiB
response, two concurrent requests and a two-second cooperative execution
deadline. Traces have separate work/event/byte caps. Cancel aborts the request;
late responses cannot replace newer results. Go standard matching is bounded by
input/pattern size and cannot be interrupted mid-call.

Controls have labels and visible keyboard focus, results use a live status
region and tables, and scrollable output is keyboard reachable. The end-to-end
suite checks Unicode matching, captures, traces, syntax and result-limit errors,
cancellation, keyboard navigation, 390-pixel layout and automated accessibility.
Automated checks do not certify every screen reader.

For development, run `npm ci --prefix playground`, install Playwright Chromium
with `npx --prefix playground playwright install chromium`, then
`npm test --prefix playground`. Set `ANCHOR_CHROME` to an installed Chrome path
to use that browser instead. Tests start and stop their own loopback process;
no persistent server is required.
