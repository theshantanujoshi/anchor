// Reproduce with Node24.19.0; independent of Anchor's worker or Go package.
if(process.version!=='v24.19.0'||process.versions.unicode!=='17.0')throw Error('wrong oracle runtime');
const cases=[
 [String.raw`(?<x>[\p{ASCII}&&\p{Letter}]+)`,'dgv','éAB 3C'],
 [String.raw`[\p{Letter}--[A-Z]]+`,'dgv','Aéa Z'],
 [String.raw`(?<emoji>\p{RGI_Emoji})`,'dgv','x👩‍💻😀'],
 ['(?:)','dgu','😀'],['.','dg',String.fromCharCode(0xd800,0xd83d,0xde00)]
];
const states=cases.map(([pattern,flags,input])=>{
 const re=new RegExp(pattern,flags),steps=[];
 for(let i=0;i<6;i++){
  const m=re.exec(input);steps.push({spans:m?m.indices.map(s=>s||[-1,-1]):null,lastIndex:re.lastIndex});
  if(!m)break;
  if(m[0]===''){const a=input.charCodeAt(re.lastIndex),b=input.charCodeAt(re.lastIndex+1);re.lastIndex+=(flags.includes('u')||flags.includes('v'))&&a>=0xd800&&a<=0xdbff&&b>=0xdc00&&b<=0xdfff?2:1;}
 }
 return {pattern,flags,units:Array.from({length:input.length},(_,i)=>input.charCodeAt(i)),steps};
});
const replacements=['$$','$&',"$`","$'",'$<x>:$2:$<missing>','$01|$00|$09|$1|$0','$12','$99'].map(template=>({template,want:'a ab'.replace(/(?<x>a)(b)?/g,template)}));
console.log(JSON.stringify({runtime:process.version,unicode:process.versions.unicode,states,replacements},null,2));
