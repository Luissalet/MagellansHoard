const assert=require("node:assert/strict");
const { chromium }=require("playwright-core");
const {market,pickup,references}=require("../market.cjs");
const store={sku:"ABCDE",name:"North",town:"León",department:"LEÓN",isOpen:true,availability:"immediate",availabilityCode:1,unitPrice:10};
const obs=pickup([{...store,code:"1"},{...store,code:"2",isOpen:false},{...store,code:"3",sku:"OTHER"},
 {...store,code:"4",availability:"none",availabilityCode:0}],store.sku,{province:"Leon"});
assert.deepEqual(obs.area,{checked:3,available:1,unknown:1,sold_out:1});
assert.equal(obs.stores[2].price,undefined);
assert.deepEqual(references([["English","Europe","10,99 €"],["French","US","€4"],["Spanish","EU","1 € + 3 €"]]),[{language:"en",price:10.99}]);

(async()=>{
 const b=await chromium.launch({channel:"chrome"});
 try{
 const c=await b.newContext();
 await c.route("**/*",route=>{
   const url=new URL(route.request().url());
   const body=url.host==="www.google.es" ? '<div data-docid="1"><h3>Box</h3><div>24,00 €</div><div>3,99 € de envío</div><a href="https://shop.example/box">Shop</a></div><div data-docid="2"><h3>Wrong</h3><div>Desde 64,50 €</div><div>Envío</div><div>3,99 €</div></div><div data-docid="3"><h3>Wrong</h3><div>1.200,00 €</div><div>Entrega</div><div>2,99 €</div></div><div data-docid="4"><h3>Wrong</h3><div>Envío</div><div>3,99 €</div></div>' :
     url.host==="www.tcggo.com" ? '<table><tr><td><a href="https://www.cardmarket.com/item">Spanish</a></td><td>Europe</td><td>60 €</td></tr></table>':
     '<div id="table"><div class="article-row"><i class="icon-language" title="German"></i><div class="price-container"><b class="color-primary">55 €</b></div></div></div>';
   return route.fulfill({body,status:url.pathname==="/deny"?403:200,contentType:"text/html; charset=utf-8"});
 });
 assert.deepEqual((await market(c,{url:"https://www.google.es/search?udm=28&q=a"})).items.map(x=>x.price),[24]);
 assert.equal((await market(c,{url:"https://www.tcggo.com/product"})).references[0].language,"es");
 assert.equal((await market(c,{url:"https://www.cardmarket.com/product"})).references[0].price,55);
 assert.equal((await market(c,{url:"https://www.tcggo.com/deny"})).state,"blocked");
 assert.equal(c.pages().length,0);
 }finally{await b.close();}
})().catch(err=>{console.error(err);process.exitCode=1;});
