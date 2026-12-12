// Playwright worker. One disposable browser per session, no profile sharing.
const { chromium } = require("playwright-core");
const { createInterface } = require("node:readline");
let browser, context, page, revision = 0, serial = 0, denied = 0;
const tabs = new Map(), refs = new Map(), last = new WeakMap();
const reply = data => process.stdout.write(JSON.stringify(data) + "\n");

async function start({proxy,key}) {
  browser = await chromium.launch({
    channel: process.env.MAGELLAN_CHANNEL || "chrome",
    proxy: {server: proxy, username:"magellan", password:key, bypass:"<-loopback>"},
    args:["--disable-quic","--force-webrtc-ip-handling-policy=disable_non_proxied_udp"],
    timeout:15000
  });
  context = await browser.newContext({
    acceptDownloads:false, serviceWorkers:"block", locale:"es-ES",
    viewport:{width:1280,height:840}, reducedMotion:"reduce"
  });
  context.setDefaultTimeout(4500);
  context.setDefaultNavigationTimeout(17500);
  await context.routeWebSocket("**/*", socket=>socket.close());
  await context.route("**/*", route => {
    const req = route.request();
    if (!req.url().startsWith("https://") || !["GET","HEAD"].includes(req.method()) || req.resourceType()==="media") {
      denied++;
      return route.abort();
    }
    return route.continue();
  });
  context.on("page", p=>{
    if (tabs.size>=6) return void p.close().catch(()=>{});
    const id=String(++serial);
    tabs.set(id,p);
    p.on("close",()=>tabs.delete(id));
    p.on("dialog",d=>d.dismiss().catch(()=>{}));
    p.on("download",d=>d.cancel().catch(()=>{}));
  });
}

// Keep exact node identities outside of markup. No selector or code from a caller.
function scan({query, offset, textOffset}) {
  const clean = s=>String(s||"").replace(/\s+/g," ").trim().slice(0,160);
  const items=[], nodes=[];
  const selector='a[href],button,input:not([type=hidden]),textarea,select,summary,[role=button],[role=link],[role=tab],[role=checkbox],[role=menuitem],[role=combobox],[role=option],[contenteditable=true]';
  let total=0;
  function collect(root) {
    for(const n of root.querySelectorAll("*")){
      if(n.shadowRoot)collect(n.shadowRoot);
      if(!n.matches(selector)||n.disabled||n.getAttribute("aria-disabled")==="true"||!n.checkVisibility({visibilityProperty:true,opacityProperty:true}))continue;
      const rect=n.getBoundingClientRect();
      if(!rect.width || !rect.height)continue;
      const role=n.getAttribute("role") || (n.tagName==="A"?"link":n.tagName==="INPUT"?n.type:n.localName);
      const name=clean(n.getAttribute("aria-label")||n.labels?.[0]?.innerText||n.placeholder||n.title||n.innerText||n.querySelector("img")?.alt||(n.type==="submit"?n.value:"")||n.name);
      const href=n.localName==="a" && typeof n.href==="string" && n.href.startsWith("https://") ? n.href.slice(0,450):undefined;
      if(query && !(name+" "+role+" "+(href||"")).toLowerCase().includes(query))continue;
      if(total++<offset||nodes.length>=45)continue;
      const options=n.localName==="select"?Array.from(n.options).slice(0,32).map(o=>({name:clean(o.text),value:clean(o.value)})):undefined;
      const editable = n.localName==="textarea" || n.isContentEditable || (n.localName==="input" && ["text","search","url"].includes(n.type));
      items.push({role,name,href,options,editable:editable||undefined,visible:rect.bottom>0&&rect.top<innerHeight});
      nodes.push(n);
    }
  }
  collect(document);
  const raw=document.body?.innerText||"";
  const lines=raw.slice(0,1000000).split("\n").map(x=>x.trim()).filter(Boolean);
  const full=(query?lines.filter(s=>s.toLowerCase().includes(query)):lines).join("\n");
  let end=textOffset+4600;
  if(/[\uD800-\uDBFF]/.test(full[end-1]||""))end++;
  return {nodes, summary:{total,items,text:full.slice(textOffset,end),text_offset:textOffset,
    next_text:end<full.length?end:null,truncated:raw.length>1000000,
    y:Math.round(scrollY),height:document.documentElement.scrollHeight}};
}

async function observe(r) {
  if(!page || page.isClosed()) page=tabs.values().next().value;
  if(!page)throw Error("No open tab");
  await page.waitForLoadState("domcontentloaded",{timeout:3500}).catch(()=>{});
  if(!page.url().startsWith("https://"))throw Error("No public HTTPS page");
  const offset=Math.max(0,r.offset||0), query=(r.query||"").trim().toLowerCase();
  const group=await page.evaluateHandle(scan,{query,offset,textOffset:Math.max(0,r.text_offset||0)});
  const summary=await group.evaluate(g=>g.summary);
  const nodes=await group.getProperty("nodes");
  const handles=await nodes.getProperties();
  await group.dispose();
  await nodes.dispose();
  await Promise.all([...refs.values()].map(({handle})=>handle.dispose().catch(()=>{})));
  refs.clear();
  revision++;
  summary.items.forEach((item,i)=>{
    item.ref="r"+revision+"."+i;
    refs.set(item.ref,{handle:handles.get(String(i)),item,page});
  });
  const result={url:page.url(),title:await page.title(),...summary,offset,denied,
    tabs:[...tabs].map(([id,p])=>({id,active:p===page,url:p.url().slice(0,500)}))};
  if(!query && !offset && !r.text_offset){
    const previous=last.get(page);
    if(previous){
      const known=new Set(previous.split("\n"));
      result.changed=previous!==summary.text;
      result.added=summary.text.split("\n").filter(x=>!known.has(x)).join("\n").slice(0,950);
    }
    last.set(page,summary.text);
  }
  if(r.op==="extract")result.data=await page.evaluate(()=>{
    const headings=Array.from(document.querySelectorAll("h1,h2,h3")).slice(0,40).map(n=>n.innerText.slice(0,150));
    const tables=Array.from(document.querySelectorAll("table")).slice(0,3).map(t=>
      Array.from(t.rows).slice(0,15).map(row=>Array.from(row.cells).slice(0,8).map(c=>c.innerText.trim().slice(0,100))));
    const products=[];
    function visit(o,level=0){
      if(!o || typeof o!=="object" || level>5 || products.length>=20)return;
      if(Array.isArray(o)){o.slice(0,80).forEach(i=>visit(i,level+1));return;}
      if([o["@type"]].flat().includes("Product")){
        const val=x=>String(x??"").slice(0,180);
        const offers=[o.offers].flat().filter(Boolean).slice(0,5).map(a=>({
          price:val(a.price??a.lowPrice),currency:val(a.priceCurrency),availability:val(a.availability)}));
        products.push({name:val(o.name),sku:val(o.sku),offers});
      }
      for(const field of ["@graph","mainEntity","itemListElement","item"])visit(o[field],level+1);
    }
    for(const node of Array.from(document.querySelectorAll('script[type="application/ld+json"]')).slice(0,30)){
      if(node.textContent.length<800000)try{visit(JSON.parse(node.textContent))}catch{}
    }
    return {headings,tables,products};
  });
  if(r.image) result.image=(await page.screenshot({type:"jpeg",quality:68,timeout:6000})).toString("base64");
  return result;
}

async function act(r){
  const value=r.value||"";
  denied=0;
  switch(r.op){
    case "tab":case "open":{
      if(tabs.size>=6)throw Error("Six open tabs. Drop one before opening another.");
      const next=await context.newPage();
      try{await next.goto(r.url,{waitUntil:"domcontentloaded"});}
      catch(e){await next.close();throw e;}
      page=next;break;
    }
    case "switch":case "drop":{
      const target=tabs.get(value);
      if(!target)throw Error("Unknown tab");
      if(r.op==="drop"){
        if(tabs.size===1)throw Error("Use close for the last tab");
        await target.close();
        if(target===page)page=tabs.values().next().value;
      }else page=target;
      break;
    }
    case "observe":case "extract":break;
    case "wait":
      if(!value.trim())throw Error("Provide text to wait for");
      await page.getByText(value).first().waitFor({state:"visible",timeout:8500});
      break;
    case "scroll":await page.mouse.wheel(0,Math.min(3000,Math.max(-3000,Number(value)||700)));break;
    case "back":await page.goBack({waitUntil:"domcontentloaded"});break;
    case "forward":await page.goForward({waitUntil:"domcontentloaded"});break;
    case "fill":case "select":case "enter":case "click":{
      const ref=refs.get(r.ref);
      if(!ref || ref.page!==page)throw Error("Stale reference. Observe the page first.");
      const {handle,item}=ref;
      if(!await handle.isVisible())throw Error("Control no longer visible. Observe again.");
      if(r.op==="fill"||r.op==="enter"){
        if(!item.editable)throw Error("Choose a text or search field");
        if(r.op==="fill")await handle.fill(value.slice(0,3000));
        else await handle.press("Enter");
      }else if(r.op==="select")await handle.selectOption({value});
      else await handle.click();
      break;
    }
    default:throw Error("Unsupported operation");
  }
  if(["scroll","fill","enter","click","select"].includes(r.op))await new Promise(resolve=>setTimeout(resolve,200));
  return observe(r);
}
(async()=>{
  let initialized=false;
  try{
    for await(const line of createInterface({input:process.stdin})){
      const r=JSON.parse(line);
      if(!initialized){await start(r);initialized=true;continue;}
      try {reply(await act(r));}
      catch(e){reply({error:String(e.message).split("\n")[0].slice(0,320)});}
    }
  }catch(e){reply({error:String(e.message).split("\n")[0].slice(0,320)});}
  finally{await browser?.close();}
})();
