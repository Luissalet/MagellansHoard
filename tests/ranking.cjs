const {start,act,stop}=require("../browser.cjs");
const assert=require("node:assert/strict");
async function run(){
 const ctx=await start({proxy:"http://127.0.0.1:9",key:"test"});
 const html=Array.from({length:92},(_,i)=>"<button>Source "+i+"</button>").join("")+
   '<a href="/reference">Éditions de la Source</a><ul><li><a href="/trees">Forest trees</a></li></ul><button>Other</button><div id="root"></div>'+
   '<script>document.getElementById("root").attachShadow({mode:"open"}).innerHTML="<button>Source 東京</button>"</script>';
 await ctx.route("https://rank.example.org/**",r=>r.fulfill({contentType:"text/html;charset=utf-8",body:html}));
 const q={rank_controls:true,query:"source editions reference"};
 const v=await act({op:"open",url:"https://rank.example.org/"});
 assert.equal(v.items.length,45);
 assert.equal(v.items[0].name,"Source 0");
 assert.equal((await act({op:"observe",query:q.query})).total,0);
 const obs=await act({op:"observe",...q});
 assert.equal(obs.items[0].name,"Éditions de la Source");
 assert.equal(obs.total,94);
 assert.equal(obs.items[1].name,"Source 0");
 assert.equal(obs.items.length,45);
 const last=await act({op:"observe",...q,offset:90});
 assert.equal(last.items.length,4);
 assert.equal(last.items.at(-1).name,"Source 東京");
 assert.equal((await act({op:"observe",...q,query:"東京 source"})).items[0].name,"Source 東京");
 await assert.rejects(act({op:"observe",...q,query:"!"}));
 assert.equal((await act({op:"observe",...q,query:"trees forest"})).items[0].role,"link");
 const guide=await act({op:"guide",...q});
 const check={op:"guide_check",revision:guide.revision,ref:guide.items[0].ref,value:"click"};
 assert.deepEqual((await act(check)).destinations,["https://rank.example.org/reference"]);
 await ctx.pages()[0].locator('a[href="/reference"]').evaluate(a=>a.href="/changed");
 await assert.rejects(act(check));
 const page=ctx.pages()[0];
 await page.setContent('<ul><li><a href="/">Data sources</a></li><li><a href="#details">More</a></li><li><a href="#details">More</a></li></ul><section id="details"><h2>Data sources</h2></section><h2>Unrelated chapter</h2>');
 const params={op:"guide",query:"data sources",rank_controls:true};
 assert.equal((await act(params)).items.some(i=>i.name==="More"),false);
 const auto=await act({...params,value:"goal"});
 assert.equal(auto.total,1);
 assert.equal(auto.items[0].section_label,"Data sources");
 const local={...check,revision:auto.revision,ref:auto.items[0].ref};
 assert.deepEqual((await act(local)).destinations,["https://rank.example.org/#details"]);
 await page.locator("h2").first().evaluate(h=>h.innerText="Other data");
 await assert.rejects(act(local));
 assert.equal((await act({...params,value:"goal",query:"unrelated"})).total,0);
 await page.setContent('<a href="#marker">More</a><a href="#other">Other</a><a name="marker"></a><h2>Data sources</h2><p id="other">Info</p><h2>Data sources</h2>');
 const marker=await act({...params,value:"goal"});
 assert.equal(marker.total,1);
 assert.equal(marker.items[0].section_label,"Data sources");
 console.log("Control ranking, shadow DOM, pagination and stale destination passed");
}
run().catch(e=>{console.error(e);process.exitCode=1;}).finally(stop);
