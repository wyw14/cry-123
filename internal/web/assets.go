package web

func ThemeCSS() string {
	return `
:root{color-scheme:dark;background:#090d12;color:#edf3f7;font-family:Inter,Segoe UI,sans-serif}
*{box-sizing:border-box}body{margin:0;background:#090d12;color:#edf3f7}
header{height:58px;border-bottom:1px solid #26313b;display:flex;align-items:center;padding:0 24px;gap:24px;background:#0d131a}
header strong{font-size:17px}nav{display:flex;gap:8px}nav a{color:#afbeca;text-decoration:none;padding:8px 10px;border-radius:4px}
nav a:hover,nav a.active{background:#1a2630;color:#fff}main{max-width:1180px;margin:0 auto;padding:24px}
h1{font-size:25px;margin:0 0 6px}p.lead{color:#93a6b5;margin:0 0 22px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:12px}.panel{border:1px solid #2a3641;background:#101820;border-radius:6px;padding:16px}
.panel h2{font-size:14px;color:#9eb0be;text-transform:uppercase;margin:0 0 12px}.value{font-size:28px;font-variant-numeric:tabular-nums}
.rows{display:grid;gap:8px}.row{display:flex;justify-content:space-between;border-bottom:1px solid #25303a;padding:7px 0}.row span:first-child{color:#93a6b5}
.controls{display:flex;gap:8px;flex-wrap:wrap;margin:18px 0}button{border:1px solid #416074;background:#183244;color:#eaf5fb;border-radius:4px;padding:9px 13px;cursor:pointer}
button.danger{border-color:#854845;background:#3b1c1c}.status{padding:10px 12px;border-left:3px solid #4d9a74;background:#12241c;margin-top:12px;min-height:40px}
input,select{background:#0b1117;border:1px solid #344450;color:#fff;border-radius:4px;padding:9px}pre{white-space:pre-wrap;color:#bcd0dc;font-size:12px;max-height:320px;overflow:auto}
@media(max-width:650px){header{height:auto;align-items:flex-start;flex-direction:column;padding:14px}nav{flex-wrap:wrap}main{padding:16px}.grid{grid-template-columns:1fr}}
`
}

func Script(api string) string {
	return `
const output=document.querySelector('#output');
async function refresh(){const response=await fetch('` + api + `');const data=await response.json();output.textContent=JSON.stringify(data,null,2);render(data)}
async function send(path,body){const response=await fetch(path,{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify(body||{})});const data=await response.json();document.querySelector('#notice').textContent=JSON.stringify(data);await refresh()}
function render(data){document.querySelectorAll('[data-field]').forEach(node=>{const value=node.dataset.field.split('.').reduce((item,key)=>item&&item[key],data);node.textContent=value===undefined?'--':String(value)})}
refresh();setInterval(refresh,5000);
`
}
