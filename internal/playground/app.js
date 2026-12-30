'use strict';
const $ = id => document.getElementById(id);
const encoder = new TextEncoder(), decoder = new TextDecoder('utf-8', {fatal:true});
let controller = null, generation = 0;
function sliceBytes(text,start,end){const bytes=encoder.encode(text);return decoder.decode(bytes.slice(start,end));}
function cell(row,value){const td=document.createElement('td');td.textContent=String(value);row.append(td);}
function showMatches(text,matches,names){
 const area=$('highlights');area.replaceChildren();let cursor=0;
 for(const match of matches){area.append(document.createTextNode(sliceBytes(text,cursor,match.start)));const mark=document.createElement('mark');mark.textContent=match.end===match.start?'∣':sliceBytes(text,match.start,match.end);area.append(mark);cursor=match.end;}
 area.append(document.createTextNode(sliceBytes(text,cursor,encoder.encode(text).length)));
 const body=$('captures');body.replaceChildren();
 matches.forEach((match,i)=>match.captures.forEach((capture,index)=>{const row=document.createElement('tr');cell(row,i+1);const named=Object.keys(names).filter(key=>names[key]===index).join(', ');cell(row,index===0?'whole match':named||index);cell(row,capture.start<0?'unmatched':sliceBytes(text,capture.start,capture.end));cell(row,capture.start<0?'—':capture.start+'–'+capture.end);body.append(row);}));
 $('match-count').textContent=matches.length+' MATCH'+(matches.length===1?'':'ES');
}
$('cancel').addEventListener('click',()=>{generation++;controller?.abort();controller=null;$('run').disabled=false;$('cancel').disabled=true;$('status').textContent='Canceled. Your input is unchanged.';});
$('workbench').addEventListener('submit',async event=>{
 event.preventDefault();controller?.abort();controller=new AbortController();const current=++generation,signal=controller.signal;
 const request={pattern:$('pattern').value,input:$('input').value,dialect:$('dialect').value,policy:$('policy').value,trace:$('trace').checked};
 $('run').disabled=true;$('cancel').disabled=false;$('status').textContent='Checking your pattern…';
 $('trace-output').textContent='Trace not requested.';$('trace-panel').open=false;$('backend').textContent='ENGINE';
 try{
  const response=await fetch('/api/run',{method:'POST',signal,headers:{'Content-Type':'application/json','X-Anchor-Token':document.querySelector('meta[name="csrf-token"]').content},body:JSON.stringify(request)});
  if(!response.ok)throw new Error('Request stopped ('+response.status+'). Check input and output limits.');
  const result=await response.json();if(current!==generation)return;
  if(result.error){showMatches(request.input,[],{});const location=result.error.span?' (pattern bytes '+result.error.span.start+'–'+result.error.span.end+')':'';$('explanation').textContent=result.error.code+': '+result.error.message+location;$('status').textContent='Pattern could not run: '+result.error.code;return;}
  showMatches(request.input,result.matches||[],result.names||{});$('explanation').textContent=result.explanation||'Explanation unavailable.';$('backend').textContent='ENGINE '+result.backend;
  $('trace-output').textContent=result.trace?JSON.stringify(result.trace,null,2):result.trace_error?result.trace_error.code:'Trace not requested.';$('trace-panel').open=Boolean(result.trace||result.trace_error);
  $('status').textContent=(result.matches||[]).length+' matches · '+result.profile+' · offsets in UTF-8 bytes.';
 }catch(error){if(current===generation&&error.name!=='AbortError')$('status').textContent=error.message;}
 finally{if(current===generation){controller=null;$('run').disabled=false;$('cancel').disabled=true;}}
});
