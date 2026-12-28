// Wypisuje wszystkie angielskie teksty strony (tr() i słownik EN) w stałej kolejności.
const fs=require('fs');
module.exports=function(file){const s=fs.readFileSync(file,'utf8'),out=new Set();const bad=[];
const re=/\btr\(/g;let m;while(m=re.exec(s)){ // drugi argument: wyrażenie do pasującego nawiasu
  let i=m.index+3,d=0,q='',st=i,args=[];for(;i<s.length;i++){const c=s[i];if(q){if(c==='\\')i++;else if(c===q)q='';continue}if(c==="'"||c==='"'||c==='`'){q=c;continue}if('([{'.includes(c))d++;else if(')]}'.includes(c)){if(!d){args.push(s.slice(st,i));break}d--}else if(c===','&&!d){args.push(s.slice(st,i));st=i+1}}
  if(args.length!==2)continue;try{const v=Function('return ('+args[1]+')')();if(typeof v==='string'&&/[A-Za-z]{2}/.test(v))out.add(v)}catch(e){if(!/^\s*\w+\s*$/.test(args[1]))bad.push(args[1].slice(0,300))}}
let i=s.indexOf('const EN=');const e=s.slice(i,s.indexOf('const PL=',i));const EN=Function(e+';return EN')();Object.values(EN).forEach(v=>typeof v==='string'&&/[A-Za-z]{2}/.test(v)&&out.add(v));
return {list:[...out],bad}};
if(require.main===module){const a=module.exports(__dirname+'/../../index.html'),b=module.exports(__dirname+'/../../../phone-backup/index.html');const all=[...new Set([...a.list,...b.list])];fs.writeFileSync(__dirname+'/en.json',JSON.stringify(all));console.log(a.list.length,b.list.length,all.length,all.join(' ').length);console.log('ZLE',a.bad,b.bad)}
