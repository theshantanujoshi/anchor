const fs = require('fs');
const q = JSON.parse(fs.readFileSync(0, 'utf8'));
function main() {
  if (process.version !== 'v24.19.0') return { error: 'unsupported_node_version' };
  if (q.flags.includes('v')) return { error: 'unsupported_unicode_sets' };
  new RegExp(q.pattern, q.flags); // Validate duplicates before adding internal d/g.
  const re = new RegExp(q.pattern, q.flags.replace(/d/g, '') + 'd' + (/[gy]/.test(q.flags) ? '' : 'g'));
  if (q.op === 'parse') return { valid: true };
  let m;
  if (q.op === 'full') {
    // Preserve source assertion semantics; insist on absolute end without
    // relying on JS $, which also accepts a position before final newline.
    const full = new RegExp('(?:' + q.pattern + ')(?![\\s\\S])', q.flags.replace(/[dgy]/g, '') + 'dy');
    m = full.exec(q.input);
  } else { re.lastIndex = q.offset || 0; m = re.exec(q.input); }
  if (!m) return { spans: null };
  return { spans: m.indices.map(x => x || [-1, -1]) };
}
try { process.stdout.write(JSON.stringify(main())); }
catch (e) { process.stdout.write(JSON.stringify({ error: e instanceof SyntaxError ? 'invalid_ecmascript_syntax' : 'native_failure' })); }
