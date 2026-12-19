// Reproduce: node tests/oracles/ecmascript.cjs > tests/testdata/ecmascript.json
if (process.version !== 'v24.19.0') throw Error('requires Node v24.19.0');
const cases = [
 ['a|ab','','ab'], ['(?<x>a)?b','u','b'], ['.','u','😀'],
 ['(?<=é)界','u','é界'], ['^a$','m','x\na\ny'], ['b','y','ab'],
 ['(?=(a))','g','aa'], [String.raw`\p{Letter}+`,'u','é界'], [String.raw`(a)?\1b`,'','b'],
 ['a$','','a\n'], ['(?:)','','😀'], ['a*','gu','aa😀'],
];
console.log(JSON.stringify({runtime:process.version,edition:2025,cases:cases.map(([pattern,flags,input])=>{
 const re=new RegExp(pattern,flags.replace(/d/g,'')+'d');const m=re.exec(input);
 return {pattern,flags,input,spans:m?m.indices.map(x=>x||[-1,-1]):null};
})},null,2));
