"use strict";
const el=id=>document.getElementById(id);
let messages=[];
function add(role,text){const a=document.createElement("article");a.textContent=(role==="user"?"Bạn":"AI")+"\n"+text;el("chat").append(a);}
el("form").addEventListener("submit",async e=>{
 e.preventDefault();const input=el("prompt"),content=input.value.trim();if(!content)return;
 const send=el("send"),reset=el("reset");send.disabled=reset.disabled=true;el("status").textContent="Đang suy luận cục bộ…";
 const q=[...messages.slice(-10),{role:"user",content}];
 try{const r=await fetch("/api/chat",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({messages:q})});const data=await r.json();if(!r.ok)throw new Error(data.error||"Lỗi engine");add("user",content);add("assistant",data.answer);messages=[...q,{role:"assistant",content:data.answer}];input.value="";el("status").textContent="Đã nhận phản hồi cục bộ";}
 catch(err){el("status").textContent=String(err.message);}
 finally{send.disabled=reset.disabled=false;}
});
el("reset").addEventListener("click",()=>{messages=[];el("chat").replaceChildren();el("status").textContent="Đã xóa phiên";});
