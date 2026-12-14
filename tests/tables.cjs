const assert=require("node:assert/strict");
const {start,act,stop}=require("../browser.cjs");
const html=`<!doctype html><meta charset="utf-8"><title>Tables</title><h2 id="name">Orders</h2>
<div role="grid" aria-labelledby="name" aria-rowcount="58" aria-colcount="4">
  <div role="row" aria-rowindex="1"><span role="columnheader" aria-colindex="1">City</span>
  <span role="columnheader" aria-colindex="4">Price</span></div>
  <div role="row" aria-rowindex="46" aria-colindex="2">
    <span role="gridcell" aria-colspan="2">Paris</span><span role="gridcell">€5</span>
  </div>
</div>
<table><tr><th>Legacy</th></tr></table>
<div role="table" aria-label="More"><div role="row"><div role="cell">
 <div role="treegrid" aria-rowcount="-1"><div role="row"><div role="gridcell">Nested</div></div></div>
</div></div></div>
<div role="grid"><div role="rowgroup">
 <div role="row"><span role="gridcell" aria-rowindex="3" aria-rowspan="0">Alpha</span><span role="gridcell" aria-rowindex="3">Other</span></div>
 <div role="row"><span role="gridcell" aria-rowindex="51">Beta</span></div></div></div>
<button onclick="document.querySelector('[aria-rowspan]').setAttribute('aria-rowspan','1')">Unmerge</button>
<button onclick="document.querySelector('[aria-rowspan]').setAttribute('aria-rowindex','17')">Conflict</button>
<button onclick="document.querySelector('[aria-rowindex]').setAttribute('aria-rowindex','5')">Sort</button>`;
async function run(){
 const ctx=await start({proxy:"http://127.0.0.1:9",key:"test"});
 await ctx.route("https://*.example.org/**",r=>r.fulfill({contentType:"text/html",body:html}));
 await act({op:"open",url:"https://top.example.org/"});
 const {data:d}=await act({op:"extract"});
 assert.equal(d.table_count,5);
 assert.deepEqual(d.tables[0],[["Legacy"]]);
 const t=d.table_info[1];
 assert.equal(t.caption,"Orders");
 assert.equal(t.role,"grid");
 assert.equal(t.partial,true);
 assert.deepEqual(t.row_indices,[1,46]);
 assert.deepEqual(t.column_indices,[[1,4],[2,4]]);
 assert.equal(d.table_info[2].rows,1);
 assert.equal(d.table_info[2].columns,1);
 const tail=await act({op:"table",table:1,row:1,column:1,revision:t.revision});
 assert.deepEqual(tail.data.tables[0],[["€5"]]);
 assert.deepEqual(tail.data.table_info[0].column_indices,[[4]]);
 const capture=await act({op:"dataset",table:1,revision:t.revision});
 assert.equal(capture.capture.table.header_rows,1);
 assert.deepEqual(capture.capture.table.spans,[{row:1,column:0,across:2,down:1}]);
 const nested=await act({op:"table",table:3});
 assert.equal(nested.data.table_info[0].partial,true);
 assert.equal(nested.data.table_info[0].role,"treegrid");
 await act({op:"click",ref:nested.items.find(x=>x.name==="Sort").ref});
 await assert.rejects(act({op:"table",table:1,revision:t.revision}),/changed/);
 const snap=async()=> (await act({op:"table",table:4})).data.table_info[0];
 const a=await snap();
 assert.deepEqual(a.row_indices,[3,51]);
 assert(a.partial && a.spans);
 const merged=await act({op:"dataset",table:4,revision:a.revision});
 assert.equal(merged.capture.table.spans[0].down,0);
 const click=async name=>act({op:"click",ref:(await act({op:"observe"})).items.find(x=>x.name===name).ref});
 await click("Unmerge");
 await assert.rejects(act({op:"table",table:4,revision:a.revision}),/changed/);
 const b=await snap();
 assert(!b.spans);
 await click("Conflict");
 await assert.rejects(act({op:"dataset",table:4,revision:b.revision}),/changed/);
 const c=await snap();
 assert.deepEqual(c.row_indices,[0,51]);
 assert(c.partial);
 const shadow=`<!doctype html><meta charset="utf-8"><h2 id="name">Outside</h2><table><tr><td>A</td></tr></table>
 <div role="grid"></div>
 <x-outer><span id="label" slot="name">Inside</span><span slot="amount" id="amount">42<span hidden>private</span></span></x-outer>
 <button onclick="document.getElementById('amount').textContent='43'">Update</button>
 <button onclick="document.getElementById('label').textContent='Price'">Rename</button>
 <script>
 const root=document.querySelector("x-outer").attachShadow({mode:"open"});
 root.innerHTML='<h3 id="name"><slot name="name"></slot></h3><table aria-labelledby="name"><tr><th>Quantity</th></tr><tr><td>€ <slot name="amount">empty</slot></td></tr><tr><td><slot name="other">Fallback</slot><div>45</div>67</td></tr></table><x-child></x-child><x-private></x-private>';
 root.querySelector("x-child").attachShadow({mode:"open"}).innerHTML='<div role="treegrid" aria-rowcount="10"><div role="row" aria-rowindex="5"><span role="gridcell">Nested</span></div></div>';
 root.querySelector("x-private").attachShadow({mode:"closed"}).innerHTML='<table><tr><td>Closed</td></tr></table>';
 </script>`;
 await ctx.route("https://shadow.example.org/**",r=>r.fulfill({contentType:"text/html",body:shadow}));
 await act({op:"navigate",url:"https://shadow.example.org/"});
 const view=(await act({op:"extract"})).data;
 assert.equal(view.table_count,4);
 assert.equal(view.component_start,2);
 assert.deepEqual(view.component_tables,[{index:2,host:"x-outer"},{index:3,host:"x-child"}]);
 assert.deepEqual(view.headings,["Outside","Inside"]);
 assert.equal(view.table_info[2].caption,"Inside");
 assert.deepEqual(view.tables[2],[["Quantity"],["€ 42"],["Fallback 45 67"]]);
 const rev=view.table_info[2].revision;
 const stored=await act({op:"dataset",table:2,revision:rev});
 assert.deepEqual(stored.capture.table.rows,view.tables[2]);
 const last=(await act({op:"table",table:3})).data;
 assert.deepEqual(last.tables[0],[["Nested"]]);
 assert(last.table_info[0].partial);
 await click("Rename");
 await assert.rejects(act({op:"table",table:2,revision:rev}),/changed/);
 const renamed=(await act({op:"table",table:2})).data.table_info[0];
 assert.equal(renamed.caption,"Price");
 await click("Update");
 await assert.rejects(act({op:"dataset",table:2,revision:renamed.revision}),/changed/);
 const caption=`<!doctype html><meta charset="utf-8"><sales-table><span slot="caption" id="amount">Budget</span></sales-table>
 <button onclick="document.getElementById('amount').textContent='Revenue'">Rename</button>
 <script>document.querySelector("sales-table").attachShadow({mode:"open"}).innerHTML='<table><caption><slot name="caption"></slot></caption><tr><td>12</td></tr></table>';</script>`;
 await ctx.route("https://title.example.org/**",r=>r.fulfill({contentType:"text/html",body:caption}));
 await act({op:"navigate",url:"https://title.example.org/"});
 const title=(await act({op:"extract"})).data.table_info[0];
 assert.equal(title.caption,"Budget");
 await click("Rename");
 await assert.rejects(act({op:"table",table:0,revision:title.revision}),/changed/);
 const virtual=`<!doctype html><meta charset="utf-8"><div role="grid" aria-rowcount="100" style="height:120px;overflow:auto">
 <div style="height:2000px"><div role="row" aria-rowindex="1"><span role="gridcell">First</span></div></div></div>
 <script>const g=document.querySelector('[role=grid]');g.onscroll=()=>{
 setTimeout(()=>g.querySelector('[role=row]').setAttribute('aria-rowindex',1+Math.floor(g.scrollTop/20)),460);
 };</script>`;
 await ctx.route("https://virtual.example.org/**",r=>r.fulfill({contentType:"text/html",body:virtual}));
 await act({op:"navigate",url:"https://virtual.example.org/"});
 const initial=(await act({op:"extract"})).data.table_info[0];
 assert.equal(initial.scroll.top,0);
 const move=(value,revision)=>act({op:"table_scroll",value,revision,table:0});
 await assert.rejects(move("next",""),/revision/);
 await assert.rejects(move("invalid",initial.revision),/revision/);
 const second=(await move("next",initial.revision)).data.table_info[0];
 assert(second.settled&&second.moved&&second.scroll.top===90&&second.row_indices[0]===5&&second.partial);
 await assert.rejects(move("last",initial.revision),/changed/);
 const lastWindow=(await move("last",second.revision)).data.table_info[0];
 assert.equal(lastWindow.scroll.top,lastWindow.scroll.maximum);
 assert.equal((await move("next",lastWindow.revision)).data.table_info[0].moved,false);
 const up=(await move("previous",lastWindow.revision)).data.table_info[0];
 assert.equal(up.scroll.top,lastWindow.scroll.maximum-90);
 const first=(await move("first",up.revision)).data.table_info[0];
 assert.equal(first.scroll.top,0);
 assert.equal(first.revision,initial.revision);
 const growing=virtual.replace(/<script>[\s\S]*$/, `<script>
 const g=document.querySelector('[role=grid]');
 g.onscroll=()=>setTimeout(()=>{
   if(location.pathname==="/continuous"||g.scrollHeight===2000)
     g.firstElementChild.style.height=(g.scrollHeight+1000)+"px";
   g.querySelector('[role=row]').setAttribute('aria-rowindex',1+Math.round(g.scrollTop*99/(g.scrollHeight-g.clientHeight)));
 },150);
 </script>`);
 await ctx.route("https://growing.example.org/**",r=>r.fulfill({contentType:"text/html",body:growing}));
 for(const path of ["once","continuous"]){
   await act({op:"navigate",url:"https://growing.example.org/"+path});
   const start=(await act({op:"extract"})).data.table_info[0];
   const end=(await move("last",start.revision)).data.table_info[0];
   assert(end.moved);
   if(path==="once"){
     assert(end.settled&&end.scroll.top===2880&&end.scroll.maximum===2880&&end.row_indices[0]===100);
   } else assert(!end.settled&&end.scroll.top<end.scroll.maximum);
 }
 const scrolling=`<!doctype html><meta charset="utf-8"><div role="grid" aria-rowcount="6" aria-colcount="1" style="height:120px;overflow:auto"><div style="height:300px"></div></div>
 <script>
 const table=document.querySelector('[role=grid]');
 function draw(){
   const i=Math.round(table.scrollTop/90);
   const nums=location.pathname==="/overlap"?[[1,2,3],[3,4,5],[1,6]][i]:[1+i,2+i,3+i,4+i];
   table.firstElementChild.innerHTML=nums.filter(n=>location.pathname!=="/gap"||n!==3)
    .map(n=>'<div role="row" '+(location.pathname==="/hidden"&&n===3?'hidden ':'')+
     (location.pathname==="/column"?'aria-colindex="2" ':'')+'aria-rowindex="'+n+'"><span role="gridcell" aria-colindex="1">'+(n===2&&i&&location.pathname==="/changed"?"Altered":"Line "+n)+'</span></div>').join("");
 }
 table.onscroll=draw;draw();
 </script>`;
 await ctx.route("https://scrolling.example.org/**",r=>r.fulfill({contentType:"text/html",body:scrolling}));
 const errors={gap:/missing/i,changed:/conflicting/i,hidden:/missing/i,column:/inconsistent/i,overlap:/no matching/i};
 for(const path of ["valid",...Object.keys(errors)]){
   await act({op:"navigate",url:"https://scrolling.example.org/"+path});
   const start=(await act({op:"extract"})).data.table_info[0];
   const collect=revision=>act({op:"table_collect",revision,table:0});
   await assert.rejects(collect("stale"),/changed/);
   if(path!=="valid") await assert.rejects(collect(start.revision),errors[path]);
   else {
     const {capture:{table:t}}=await collect(start.revision);
     assert.equal(t.windows,3);
     assert.equal(t.count,6);
     assert.deepEqual(t.row_indices,[1,2,3,4,5,6]);
     assert.deepEqual(t.rows,t.row_indices.map(n=>["Line "+n]));
   }
   assert.equal((await act({op:"extract"})).data.table_info[0].scroll.top,0);
 }
 console.log("Virtual collection, gaps, conflict and restoration OK");
 console.log("Virtual scrolling, end of range and stale revisions OK");
 console.log("Open shadow roots, slots, nested grid and stale revisions OK");
}
run().catch(e=>{console.error(e);process.exitCode=1;}).finally(()=>stop());
