const fs = require('fs');
const cache = new Map();
const cacheLimit = Number(process.env.ANCHOR_WORKER_CACHE || 32);
function compiled(pattern,flags) {
 const key=JSON.stringify([pattern,flags]);
 if(cache.has(key)){const value=cache.get(key);cache.delete(key);cache.set(key,value);value.lastIndex=0;return value;}
 const value=new RegExp(pattern,flags);if(cacheLimit>0){if(cache.size>=cacheLimit)cache.delete(cache.keys().next().value);cache.set(key,value);}return value;
}
function main(q) {
 if(process.version!=='v24.19.0')return {error:'unsupported_node_version'};
 new RegExp(q.pattern,q.flags);
 if(q.op==='parse')return {valid:true};
 const input=q.units!==undefined?Array.from(q.units,x=>String.fromCharCode(x)).join(''):q.input;
 if(q.op==='state') {
  const re=compiled(q.pattern,q.flags.replace(/d/g,'')+'d');re.lastIndex=q.offset||0;
  const m=re.exec(input);
  return {spans:m?m.indices.map(x=>x||[-1,-1]):null,last_index:re.lastIndex};
 }
 const re=compiled(q.pattern,q.flags.replace(/d/g,'')+'d'+(/[gy]/.test(q.flags)?'':'g'));
 let m;
 if(q.op==='full'){
  const full=compiled('(?:'+q.pattern+')(?![\\s\\S])',q.flags.replace(/[dgy]/g,'')+'dy');m=full.exec(input);
 }else{re.lastIndex=q.offset||0;m=re.exec(input);}
 return {spans:m?m.indices.map(x=>x||[-1,-1]):null};
}
function safe(q){try{return main(q);}catch(e){return {error:e instanceof SyntaxError?'invalid_ecmascript_syntax':'native_failure'};}}
if(process.env.ANCHOR_WORKER_PROTOCOL==='jsonl'){
 const readline=require('readline');
 readline.createInterface({input:process.stdin,crlfDelay:Infinity}).on('line',line=>{
  if(Buffer.byteLength(line)>8*1024*1024){process.exitCode=2;process.stdin.destroy();return;}
  try {const envelope=JSON.parse(line);process.stdout.write(JSON.stringify({id:envelope.id,response:safe(envelope.request)})+'\n');}catch{process.exitCode=2;process.stdin.destroy();}
 });
}else{const request=JSON.parse(fs.readFileSync(0,'utf8'));process.stdout.write(JSON.stringify(safe(request)));}
