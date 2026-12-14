// The only input is the JSON report of a saved edition. No browsing or scripts.
const { chromium }=require("playwright-core");
const esc=value=>String(value??"").replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
function link(url,label){
  try{
    const u=new URL(url);
    if(u.protocol==="https:"&&!u.username&&!u.password)
      return '<a href="'+esc(u.href)+'">'+esc(label)+'</a>';
  }catch{}
  return esc(label);
}
const status=new Map(Object.entries({
  matched:"Coincidencia",partial:"Resultado parcial",missing:"Pendiente",review:"Textos distintos · revisar",
  complete:"Recorrido completo",paused:"En pausa",readable:"Página leída",blocked:"Acceso limitado",
}));
const label=x=>esc(status.get(x)||x);
function reference(ref){
  if(!ref) return "";
  const matches=/\.(\d+)\.(\d+)$/.exec(ref);
  return '<span class="ref">'+(matches?"["+matches[1]+", "+matches[2]+") · ":"")+esc(ref)+'</span>';
}
function html(data){
  const sections=data.rows.map((row,index)=>{
    const count=data.context?.questions[index];
    const items=row.citations.map(c=>{
      const ids=[c.source,...(c.also||[])].map(i=>link(data.urls[i],String(i+1)));
      return '<article><div class="meta">Fuentes '+ids.join(", ")+' · Grupo '+c.group+'</div>'+
        '<blockquote>'+esc(c.quote)+'</blockquote>'+reference(c.ref)+'</article>';
    });
    const leads=row.leads?.length?'<p>Solo indicios en '+row.leads.map(i=>i+1).join(", ")+'</p>':"";
    const line=label(row.status)+(count?" · Citas incluidas "+count.selected+" de "+count.available:"");
    return '<section><header><h2>'+(index+1)+'. '+esc(row.question)+'</h2><p class="meta">'+line+'</p></header>'+
      items.join("")+leads+'</section>';
  });
  const changes=(data.deltas||[]).map(d=>'<section><h2>'+esc(d.field)+'</h2><p>'+link(d.url,d.url)+'</p>'+
      '<h3>Antes</h3><p>'+esc(d.before||"Sin dato")+'</p>'+reference(d.old_ref)+
      '<h3>Ahora</h3><p>'+esc(d.after||"Sin dato")+'</p>'+reference(d.new_ref)+
      (d.deliveries||[]).map(x=>'<p>Revisar entrega a '+esc(x)+'</p>').join("")+'</section>');
  return '<!doctype html><html lang="es"><meta charset="utf-8">'+
    '<meta http-equiv="Content-Security-Policy" content="default-src \'none\'; style-src \'unsafe-inline\'">'+
    '<title>'+esc(data.title)+'</title><style>'+
    'body{margin:0;color:#172f39;font:11pt/1.44 Arial,sans-serif;overflow-wrap:anywhere}'+
    'h1,h2{font-family:Georgia,serif;font-weight:normal;line-height:1.13;color:#122f38;margin:0 0 8pt}'+
    'h1{font-size:23pt}h2{font-size:16pt;margin-top:18pt}h3{font-size:11pt;margin-bottom:3pt}'+
    'a{color:#145c63}p{margin:0 0 7pt}.meta{color:#135b60;font-size:10pt;font-weight:bold}'+
    'article{padding:9pt 0 10pt;border-top:0.6pt solid #bed3d1;margin-top:6pt}'+
    'blockquote{font:12pt/1.42 Georgia,serif;white-space:pre-wrap;margin:6pt 0}'+
    '.ref{display:block;color:#445963;font:8.5pt/1.35 Consolas,monospace;word-break:break-all}'+
    'ol{padding-left:22pt}li{margin:0 0 6pt;font-size:10pt}'+
    'li,header,article,.ref{break-inside:avoid}h1,h2,h3,header,.meta{break-after:avoid}p{widows:3;orphans:3}'+
    '</style><body><p class="meta">MAGELLAN &nbsp; / &nbsp; Expediente · Edición '+data.version+' · '+label(data.status)+'</p>'+
    '<h1>'+esc(data.title)+'</h1><p>'+esc(data.notice)+'</p>'+
    (data.context?'<p>Caracteres de citas incluidos · '+data.context.used_chars+' de '+data.context.limit_chars+
      ' &nbsp; Citas omitidas · '+data.context.omitted+'</p>':"")+
    sections.join("")+(changes.length?'<h2>Cambios</h2>'+changes.join(""):"")+
    '<h2>Fuentes</h2><ol>'+data.urls.map(u=>'<li>'+link(u,u)+'</li>').join("")+'</ol>'+
    (data.issues?.length?'<h2>Avisos</h2>'+data.issues.map(x=>'<p>'+esc(x)+'</p>').join(""):"")+'</body></html>';
}
async function render(report){
  const browser=await chromium.launch({channel:process.env.MAGELLAN_CHANNEL||"chrome",headless:true,timeout:12000});
  try{
    const context=await browser.newContext({javaScriptEnabled:false,offline:true,serviceWorkers:"block"});
    await context.route("**/*",route=>route.abort());
    const page=await context.newPage();
    await page.setContent(html(report),{timeout:8000});
    return await page.pdf({format:"A4",displayHeaderFooter:true,printBackground:true,tagged:true,outline:true,
      margin:{top:"19mm",bottom:"22mm",left:"20mm",right:"20mm"},headerTemplate:"<div></div>",
      footerTemplate:'<div style="width:100%;margin:0 20mm;font:11px Arial;color:#445963">Magellan &nbsp; · &nbsp; Edición '+report.version+
      '<span style="float:right"><span class="pageNumber"></span> / <span class="totalPages"></span></span></div>'});
  }finally{await browser.close();}
}
if(require.main===module){
  let raw="";
  process.stdin.setEncoding("utf8").on("data",s=>raw+=s).on("end",async()=>{
    try{
      const data=await render(JSON.parse(raw));
      if(data.length>4*1024*1024) throw Error();
      process.stdout.write(data);
    }catch{process.exitCode=1;}
  });
}
module.exports={html,render};