"use strict";

const fold = x => String(x || "").normalize("NFD").replace(/\p{M}/gu,"").trim().toLowerCase();
const euro = text => {
  const match = String(text).trim().match(/^(?:€\s*)?(\d{1,6}(?:[.,]\d{2})?)\s*(?:€|EUR)?$/i);
  if (!match || !/€|EUR/i.test(text)) return null;
  const n = Number(match[1].replace(",","."));
  return n > 0 ? n : null;
};

function pickup(data, sku, r) {
  const shops = new Map();
  for (const x of data) {
    if (!x || x.sku !== sku || !x.code || !x.name || !x.town || !x.department) continue;
    const state = x.availability === "immediate" && x.availabilityCode === 1 && x.isOpen === true
      ? "available" : x.availability === "none" && x.availabilityCode === 0 ? "sold_out" : "unknown";
    const row = {name:String(x.name).slice(0,120),city:String(x.town).slice(0,80),
      province:String(x.department).slice(0,80),state};
    if (state === "available" && Number.isFinite(x.unitPrice) && x.unitPrice > 0) row.price = x.unitPrice;
    if (shops.has(x.code) && JSON.stringify(shops.get(x.code)) !== JSON.stringify(row)) {
      row.state = "unknown";
      delete row.price;
    }
    shops.set(x.code,row);
  }
  const all = [...shops.values()];
  const local = x => !!r.city && fold(x.city) === fold(r.city);
  const area = all.filter(x => r.province ? fold(x.province) === fold(r.province) : !r.city || local(x));
  const count = a => ({checked:a.length,available:a.filter(x=>x.state==="available").length,
    unknown:a.filter(x=>x.state==="unknown").length,sold_out:a.filter(x=>x.state==="sold_out").length});
  area.sort((a,b)=>Number(local(b))-Number(local(a)) || Number(b.state==="available")-Number(a.state==="available"));
  return {sku,national:count(all),area:count(area),stores:area.slice(0,60),
    truncated:area.length>60,state:all.length?"observed":"unknown"};
}

async function game(p,r) {
  const sku = new URL(r.url).pathname.split("/").pop().toUpperCase();
  const active = await p.locator('a[class*="FastCard"][class*="isActive"]').evaluateAll(
    els=>els.filter(e=>e.getAttribute("href") && e.href===location.href).map(e=>e.innerText.trim()).filter(Boolean));
  const button = p.getByRole("button",{name:/Entrega en tienda/i}).first();
  await button.waitFor({state:"visible"});
  const [response] = await Promise.all([
    p.waitForResponse(resp=> {
      const u = new URL(resp.url());
      return resp.ok() && u.origin === "https://www.game.es" && u.pathname === "/api/store/availability"
        && u.searchParams.get("sku")===sku;
    },{timeout:8000}), button.click()
  ]);
  const {data} = await response.json();
  if (!Array.isArray(data)) return {state:"unknown"};
  return {...pickup(data,sku,r),variant:active.join(" ").slice(0,150)};
}

function references(rows) {
  const languages = {english:"en",spanish:"es",french:"fr",german:"de",italian:"it",
    ingles:"en",espanol:"es",frances:"fr",aleman:"de",italiano:"it",portuguese:"pt",japanese:"ja"};
  const prices = new Map();
  for(const [label,region,amount] of rows){
    const language = languages[fold(label)], price = euro(amount);
    if(language && price && /^(europe|europa|eu)$/.test(fold(region)))
      prices.set(language, Math.min(price,prices.get(language) || Infinity));
  }
  return [...prices].map(([language,price])=>({language,price}));
}

async function collect(p,provider) {
  if(provider==="google_shopping"){
    const rows = await p.locator('[data-offer-id],[data-docid],[data-gpcid],[role=listitem],div.sh-dgr__grid-result').evaluateAll(cards=>
      cards.slice(0,150).flatMap(card=>{
        if(!card.getClientRects().length) return [];
        const title=card.querySelector('h3,[role=heading],[data-attrid=title]')?.innerText?.trim();
        const lines=card.innerText.split("\n").map(x=>x.trim()).filter(Boolean);
        if(!title || !lines.length) return [];
        const urls=[...card.querySelectorAll("a[href]")].map(a=>new URL(a.href))
          .filter(u=>u.protocol==="https:" && !u.username && !u.password && !/(^|\.)google\.(es|com)$/.test(u.hostname));
        return [{title:title.slice(0,180),lines,url:urls.length===1?urls[0].href:null}];
      }));
    const unique=new Map();
    for(const {title,lines,url} of rows){
      // Any unexplained second amount can be the item itself. Never promote a fee.
      const shipping=/\b(envio|entrega|portes?|shipping|delivery|transport(e)?|gastos)\b/i;
      const amounts=lines.filter(x=>/€|\bEUR\b/i.test(x));
      const price=euro(amounts[0]);
      if(!price || lines.slice(0,lines.indexOf(amounts[0])).some(x=>shipping.test(fold(x)))) continue;
      if(amounts.slice(1).some(x=>!shipping.test(fold(x)) || (x.match(/€|\bEUR\b/gi)||[]).length!==1)) continue;
      unique.set([title,url,price].join("|"),{title,url,price});
    }
    return {items:[...unique.values()].slice(0,20)};
  }
  const rows=provider==="tcggo" ? await p.locator("table tr").evaluateAll(trs=>
    trs.filter(tr=>tr.getClientRects().length && tr.querySelector('a[href*="cardmarket.com/"]'))
      .map(tr=>[...tr.cells].map(td=>td.innerText.trim())).filter(row=>row.length===3))
    : await p.locator("#table .article-row, .table-body .article-row").evaluateAll(trs=>
      trs.filter(tr=>tr.getClientRects().length).map(tr=>[
        tr.querySelector('.icon-language')?.getAttribute("data-bs-original-title") ||
        tr.querySelector('.icon-language')?.getAttribute("title"),
        "Europe",tr.querySelector(".price-container .color-primary")?.innerText]));
  return {references:references(rows)};
}

async function market(context,r){
  const u=new URL(r.url);
  const provider={"www.game.es":"game","www.google.es":"google_shopping",
    "www.tcggo.com":"tcggo","www.cardmarket.com":"cardmarket"}[u.host];
  const base={provider,url:r.url,currency:"EUR",state:"unknown"};
  const p=await context.newPage();
  try{
    const response=await p.goto(r.url,{waitUntil:"domcontentloaded"});
    await p.waitForTimeout(750);
    const final=new URL(p.url());
    const title=await p.title();
    if([403,429].includes(response?.status()) || /\/sorry\/|^https:\/\/consent\.google/.test(final.href) ||
      /just a moment|un momento|captcha|attention required|access denied|antes de ir a google/i.test(title))
      return {...base,state:"blocked",reason:"access_or_consent_required"};
    if(!response?.ok() || final.origin!==u.origin || final.pathname!==u.pathname ||
       (provider==="google_shopping" && (final.searchParams.get("udm")!=="28" || final.searchParams.get("q")!==u.searchParams.get("q"))))
      return {...base,reason:"unexpected_response"};
    base.title=title.slice(0,240);
    const values=provider==="game"?await game(p,r):await collect(p,provider);
    if(p.url()!==final.href)return {...base,reason:"page_changed"};
    if(provider==="game")return {...base,...values};
    const found=values.items?.length || values.references?.length;
    return found?{...base,...values,state:"observed"}:{...base,reason:"no_identifiable_rows"};
  }catch{return {...base,reason:"read_failed"};}
  finally{await p.close().catch(()=>{});}
}
module.exports={market,pickup,references};
