// Reproduce with node tests/oracles/pcre2.mjs from the repository root.
import {createPCRE2,FLAGS} from '../../runtimes/node_modules/pcre2-wasm/lib/index.js';
const api=await createPCRE2();
const cases=[String.raw`(?<x>a)\k<x>`,String.raw`(?>a|ab)c`,'a++',String.raw`(?<=é)界`,'[invalid','(?R)','(?|(a)|(b))'];
console.log(JSON.stringify({package:'pcre2-wasm@10.49.3',flags:'UTF|UCP|NEVER_BACKSLASH_C; LF',cases:cases.map(pattern=>{try{const re=api.compile('(*LF)'+pattern,FLAGS.UTF|FLAGS.UCP|FLAGS.NEVER_BACKSLASH_C);const captures=re.patternInfo().captureCount;re.destroy();return{pattern,valid:true,captures}}catch{return{pattern,valid:false,captures:0}}})},null,2));
