"use strict";
const el=id=>document.getElementById(id);
function trit(){const n=Number(el("trit").value),a=Math.floor(n/9)-1,b=Math.floor(n/3)%3-1,c=n%3-1;el("tritOut").textContent=n+" → ["+[a,b,c].join(", ")+"]";el("equation").textContent="9×("+a+") + 3×("+b+") + ("+c+") + 13 = "+n;}
function ring(){const n=Number(el("ring").value),a=n*Math.PI/54,x=100+82*Math.cos(a),y=100-82*Math.sin(a);el("ray").setAttribute("x2",String(x));el("ray").setAttribute("y2",String(y));el("dot").setAttribute("cx",String(x));el("dot").setAttribute("cy",String(y));el("ringOut").textContent=n+" · mod 4 = "+n%4+" · mod 27 = "+n%27+" · "+(n*360/108).toFixed(2)+"°";}
el("trit").addEventListener("input",trit);el("ring").addEventListener("input",ring);trit();ring();