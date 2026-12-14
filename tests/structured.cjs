const assert=require("node:assert/strict");
const {start,act,stop}=require("../browser.cjs");
const {advertisedOffer,amazonFields}=require("../quote.cjs");
const ad={price:"1.234,56€",seller:"Shop",stock:"En stock",destination:"Enviar a 28001",charge:"GRATIS",delivery:"Entrega GRATIS el viernes, 3 de abril. Ver detalles",quantity:"1"};
const listing=(patch={})=>advertisedOffer({...ad,...patch},"28001");
assert.equal(listing().advertised.subtotal,1234.56);
assert.equal(listing().state,"pending");
assert.equal(listing({charge:"2,10 €",delivery:"Entrega 2,10 € el 3 de abril"}).advertised.subtotal,1236.66);
for(const patch of [{destination:"128001"},{price:"desde 22,00€"},{seller:""},{quantity:"2"},{stock:"Sin existencias"}])
  assert(!listing(patch).advertised);
for(const delivery of ["Devoluciones GRATIS","Entrega GRATIS para miembros","Entrega GRATIS con pedido de 30 €",ad.delivery+" con cupón","Entrega GRATIS en punto de recogida","Entrega 4,90 € el viernes, 3 de abril"])
  assert(!Object.hasOwn(listing({delivery}).advertised,"subtotal"));

const html=`<!doctype html><html lang="es"><title>Fixtures</title>
<meta name="citation_author" content="First"><meta name="citation_author" content="Last">
<meta name="citation_date" content="2025-03-03">
<script type="application/ld+json">{"@graph":[{"@type":"Event","name":"Reading","startDate":"2025-03-04","location":{"name":"Park","address":{"addressLocality":"Madrid"}}},
{"@type":"ProductGroup","name":"Table","hasVariant":[{"@type":"https://schema.org/Product","name":"Table A","sku":"A","gtin13":"0000000000017","offers":{"@type":"AggregateOffer","lowPrice":"99","priceCurrency":"EUR","highPrice":"200","url":"javascript:alert()"}}]}]}</script>
<script type="application/ld+json">{invalid}</script>
<ul><li><h3><a href="/info">Reading</a></h3><time datetime="2025-03-04">March 4</time><span class="event-location">Park</span></li></ul>
<form><label>City<span style="display:none">SENSITIVE</span><span style="visibility:hidden">SENSITIVE</span><span style="opacity:0">SENSITIVE</span><input name="method" required value="SENSITIVE"></label><label>Notes<textarea>SENSITIVE</textarea></label>
<input type="hidden" name="key" value="SENSITIVE"><input type="password" value="SENSITIVE"></form>
<form method="post"><input name="elements"><input name="method">${'<input type="hidden">'.repeat(80)}<input name="extra"></form>`;
async function run(){
 const ctx=await start({proxy:"http://127.0.0.1:9",key:"test"});
 await ctx.route("https://*.example.org/**",r=>r.fulfill({contentType:"text/html",body:html}));
 await act({op:"open",url:"https://top.example.org/"});
 const {data:d}=await act({op:"extract"});
 assert.deepEqual(d.structured.invalid,[1]);
 assert.equal(d.metadata.published,"2025-03-03");
 assert.deepEqual(d.metadata.authors,["First","Last"]);
 assert.equal(d.dates[0].url,"https://top.example.org/info");
 assert.equal(d.dates[0].location,"Park");
 assert.equal(d.entities[0].address,"Madrid");
 assert.equal(d.products[0].gtin,"0000000000017");
 assert.equal(d.products[0].offers[0].price_kind,"lowPrice");
 assert(!d.products[0].offers[0].url);
 assert.equal(d.forms[0].fields.length,2);
 assert.equal(d.forms[0].fields[0].label,"City");
 assert.equal(d.forms[0].method,"get");
 assert.equal(d.forms[1].method,"post");
 assert.equal(d.forms[1].fields.length,2);
 assert(d.structured.truncated);
 assert(!JSON.stringify(d.forms).includes("SENSITIVE"));
 const page=ctx.pages()[0];
 const row=(id,label,p,open)=>`<div class="a-accordion-row-container">
  <div class="accordion-header" aria-expanded="${open}" aria-controls="${id}">${label}
   <div id="corePrice_feature_div"><span class="a-price"><span class="a-offscreen">${p}€</span></span></div>
  </div>
  <div id="${id}"><select id="quantity"><option>1</option></select>
   <div id="availability">En stock</div>
   <div id="offer-display-features">Vendedor<br>${id}</div>
   <div id="mir-layout-DELIVERY_BLOCK-slot-PRIMARY_DELIVERY_MESSAGE_LARGE">${ad.delivery}</div></div></div>`;
 const buy=row("normal","Compra única","23,11",true);
 const sub=row("sns","Suscríbete y ahorra","18,00",false);
 async function readRows(content){
   await page.setContent(`<div id="desktop_buybox"><p id="contextualIngressPtLabel_deliveryShortLine">Madrid 28001</p><div id="buyBoxAccordion">${content}</div></div>`);
   return page.locator("#desktop_buybox").evaluate(amazonFields);
 }
 const fields=await readRows(sub+buy);
 assert.equal(fields.price,"23,11€");
 assert.equal(fields.seller,"normal");
 assert.equal(listing(fields).advertised.purchase_mode,"one_time");
 for(const bad of [sub,sub.replace("false","true"),sub.replace("false","true")+buy,
     sub.replace("accordion-header","accordion-title").replace("false","true"),
     buy.replace('class="a-accordion-row-container"','class="a-accordion-row-container" style="opacity:0"'),
     buy.replace("normal","sns")+sub,buy.replace("Compra única","Suscripción")])
   assert((await readRows(bad)).ambiguous);
 assert.deepEqual(listing(await readRows(buy.replace('class="a-price"','class="a-price" style="opacity:0"'))).missing,["price"]);
 assert.deepEqual(listing(await readRows(buy+'<div></div>')).advertised.price,23.11);
 assert.deepEqual(listing(await readRows(buy.replace('<select','<div id="selectQuantity"><b class="a-dropdown-prompt">2</b></div><select'))).missing,["one_unit"]);
 assert.deepEqual(listing(await readRows(sub+buy.replace('id="quantity"','id="absent"'))).missing,["one_unit"]);
 assert.deepEqual(listing(await readRows(sub+buy.replace("offer-display-features","absent"))).missing,["seller"]);
 assert.deepEqual(listing(await readRows(sub+buy.replace("corePrice_feature_div","absent"))).missing,["price"]);
 console.log("structured extraction and seller messages OK");
}
run().catch(e=>{console.error(e);process.exitCode=1;}).finally(()=>stop());