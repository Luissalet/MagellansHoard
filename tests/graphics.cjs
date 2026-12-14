const assert=require("node:assert/strict");
const {start,act,stop}=require("../browser.cjs");
async function run(){
 const ctx=await start({proxy:"http://127.0.0.1:9",key:"test"});
 const html=`<figure><svg width="230" height="180"><title>Rain</title>
   ${'<text x="12" y="12">May</text>'.repeat(80)}<g opacity="0"><text>Hidden</text></g>
   <rect width="30" height="70" y="20" aria-label="May 50"></rect></svg>
   <figcaption>Monthly</figcaption></figure>
   <canvas></canvas><svg width="50" height="20"></svg>
   <div aria-hidden="true"><canvas></canvas></div>
   <img width="300" height="100" alt="Budget" src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg'%3E%3Crect width='100' height='80' fill='red'/%3E%3C/svg%3E">`;
 await ctx.route("https://*.example.org/**",r=>r.fulfill({contentType:"text/html",body:html}));
 await act({op:"open",url:"https://top.example.org/"});
 const {data,revision}=await act({op:"extract"});
 assert.deepEqual(data.figures.map(x=>x.kind),["svg","canvas","img"]);
 const req={op:"figure",index:0,revision};
 const result=await act(req);
 assert.equal(result.capture.text,"Rain\nMonthly\nMay\nMay 50");
 assert.equal(result.image_sha256,require("node:crypto").createHash("sha256").update(Buffer.from(result.image,"base64")).digest("hex"));
 await assert.rejects(act(req),/revision/);
 req.revision=(await act({op:"extract"})).revision;
 assert.equal((await act({...req,index:1})).capture.text,"");
 req.revision=(await act({op:"extract"})).revision;
 await assert.rejects(act({...req,index:3}),/public figure/);
 const p=ctx.pages().find(p=>p.url().startsWith("https://top.example.org"));
 await p.locator("img").evaluate(el=>{el.src=el.src.replace("red","blue")});
 await assert.rejects(act({...req,index:2}),/changed/);
 await p.locator("text").first().evaluate(el=>el.setAttribute("x","72"));
 await assert.rejects(act(req),/changed/);
 req.revision=(await act({op:"extract"})).revision;
 await p.locator("rect").evaluate(el=>el.setAttribute("aria-label","June"));
 await assert.rejects(act(req),/changed/);
 await act({op:"extract"});
 await assert.rejects(act(req),/revision/);
 console.log("figure labels, JPEG, canvas and revisions OK");
}
run().catch(e=>{console.error(e);process.exitCode=1;}).finally(()=>stop());
