const fs = require('fs');
const path = require('path');
const {pathToFileURL} = require('url');
async function pcre(q) {
	if(process.version!=='v24.19.0')return {error:'unsupported_node_version'};
  let root=process.env.ANCHOR_PCRE2_MODULE;
  if(!root){let dir=process.cwd();for(let i=0;i<12;i++){const candidate=path.join(dir,'runtimes/node_modules/pcre2-wasm');if(fs.existsSync(path.join(candidate,'package.json'))){root=candidate;break;}const parent=path.dirname(dir);if(parent===dir)break;dir=parent;}}
  if(!root)return {error:'pcre2_unavailable'};
  let pkg;try {pkg=JSON.parse(fs.readFileSync(path.join(root,'package.json'),'utf8'));}catch{return {error:'pcre2_unavailable'};}
  if(pkg.version!=='10.49.3')return {error:'unsupported_pcre2_version'};
  const {createPCRE2,FLAGS,parseFlags}=await import(pathToFileURL(path.join(root,'lib/index.js')).href);
  const seen=new Set();for(const f of q.flags){if(!'imsxU'.includes(f)||seen.has(f))return {error:'invalid_pcre2_flags'};seen.add(f);}
  const api=await createPCRE2();
  const flags=FLAGS.UTF|FLAGS.UCP|FLAGS.NEVER_BACKSLASH_C|parseFlags(q.flags);
  const source='(*LF)'+q.pattern;
  try {
    const re=api.compile(source,flags);const info=re.patternInfo();re.destroy();
    // Matching is intentionally not exported: this wrapper lacks capture span
    // vectors and heap-limit controls required by Anchor's execution contract.
    return {valid:true,captures:info.captureCount};
  }catch(e){return {error:'invalid_pcre2_syntax'};}
}
