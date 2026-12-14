const {start,act,stop}=require("../browser.cjs");
const assert=require("node:assert/strict");

async function run(){
 const ctx=await start({proxy:"http://127.0.0.1:9",key:"test"});
 const body=`<!doctype html><title>Selections</title>
  <select aria-label="Items" multiple onchange="window.n=(window.n||0)+1">
   <optgroup label="Group">${Array.from({length:87},(_,i)=>'<option value="same">'+i+'</option>').join("")}</optgroup>
   <optgroup disabled><option>Unavailable</option></optgroup>
  </select>
  <select aria-label="Single"><option>one</option><option>two</option></select>`;
 await ctx.route("https://form.example.org/**",r=>r.fulfill({contentType:"text/html",body}));
 let v=await act({op:"open",url:"https://form.example.org/"});
 const item=name=>v.items.find(i=>i.name===name);
 assert.equal(item("Items").option_count,88);
 const page=ctx.pages()[0];
 let ref=item("Items").ref;
 const first=(await act({op:"options",ref})).options_page;
 const revision=first.revision;
 assert.equal(first.next,32);
 assert.equal(first.rows[0].group,"Group");
 await assert.rejects(act({op:"options",ref,offset:32}));
 const last=(await act({op:"options",ref,offset:64,revision})).options_page;
 assert.equal(last.next,undefined);
 assert.ok(last.rows.at(-1).disabled);
 for(const indices of [[],[1,1],[0,87],[-1],[88],[1.5],undefined])
   await assert.rejects(act({op:"choose",ref,revision,indices}));
 await page.evaluate(()=>document.querySelector("select").options[73].text="other");
 await assert.rejects(act({op:"choose",ref,revision,indices:[73]}));
 assert.equal(await page.evaluate(()=>window.n),undefined);
 const visible=(await act({op:"options",ref})).options_page;
 await page.evaluate(()=>document.querySelector("select").options[73].style.display="none");
 await assert.rejects(act({op:"choose",ref,revision:visible.revision,indices:[73]}));
 const hiddenOption=(await act({op:"options",ref})).options_page;
 assert.ok((await act({op:"options",ref,offset:64,revision:hiddenOption.revision})).options_page.rows[9].disabled);
 await assert.rejects(act({op:"choose",ref,revision:hiddenOption.revision,indices:[73]}));
 await page.evaluate(()=>document.querySelector("optgroup").style.display="none");
 const group=(await act({op:"options",ref})).options_page;
 assert.ok(group.rows[0].disabled);
 await assert.rejects(act({op:"choose",ref,revision:group.revision,indices:[0]}));
 await page.evaluate(()=>document.querySelector("optgroup").style.display="");
 assert.equal(await page.evaluate(()=>window.n),undefined);
 const changed=(await act({op:"options",ref})).options_page;
 v=await act({op:"choose",ref,revision:changed.revision,indices:[0,32,70]});
 assert.equal(v.choice_result.verified,true);
 assert.equal(await page.evaluate(()=>window.n),1);
 await assert.rejects(act({op:"choose",ref,revision:changed.revision,indices:[1]}));
 ref=item("Items").ref;
 const selected=(await act({op:"options",ref})).options_page;
 assert.deepEqual(selected.selected,[0,32,70]);
 v=await act({op:"choose",ref,revision:selected.revision,value:"clear"});
 assert.ok(v.choice_result.verified);
 ref=item("Single").ref;
 const single=(await act({op:"options",ref})).options_page;
 await assert.rejects(act({op:"choose",ref,revision:single.revision,indices:[0,1]}));
 await assert.rejects(act({op:"choose",ref,revision:single.revision,value:"clear"}));
 v=await act({op:"choose",ref,revision:single.revision,indices:[1]});
 assert.equal(item("Single").selected,"two");
 ref=item("Items").ref;
 const initial=(await act({op:"options",ref})).options_page;
 await page.evaluate(()=>document.querySelector("select").onchange=e=>e.target.selectedIndex=0);
 v=await act({op:"choose",ref,revision:initial.revision,indices:[1,4]});
 assert.equal(v.choice_result.verified,false);
 console.log("Native list, duplicate values, events, disabled options and revisions passed");
}
run().catch(e=>{console.error(e);process.exitCode=1;}).finally(stop);
