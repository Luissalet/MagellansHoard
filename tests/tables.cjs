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
 console.log("ARIA tables, logical positions, nested grids, snapshots and stale revisions OK");
}
run().catch(e=>{console.error(e);process.exitCode=1;}).finally(()=>stop());
