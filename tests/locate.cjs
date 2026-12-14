const {start,act,stop}=require("../browser.cjs");
const assert=require("node:assert/strict");
async function run(){
 const ctx=await start({proxy:"http://127.0.0.1:9",key:"test"});
 const html=`<!doctype html><meta charset="utf-8"><style>.space{height:1500px}#panel{height:140px;overflow:auto}</style>
 <p hidden>Alpha Beta</p><p style="opacity:0">Alpha Beta</p>
 <textarea>Alpha Beta</textarea><div contenteditable>Alpha Beta</div>
 <p>Alpha</p><p>Beta</p>
 <div style="padding:80px">
   <p style="height:5px;width:10px;overflow:clip;white-space:nowrap">Fully clipped target</p>
   <details><summary>Closed section</summary>Collapsed words</details>
   <p style="clip-path:inset(100%)">Completely masked</p>
   <p style="width:200px;overflow:auto;white-space:nowrap">${"a".repeat(250)} Horizontal match</p>
 </div>
 <div class="space"></div><p>🌐 Alpha  <b>Beta</b> [20]*</p>
 <div class="space"></div><p>more alpha <em>beta</em> 東京</p>
 <div id="panel"><div class="space"></div><p>Scroll to <b>nested</b> text</p></div>
 <div id="host"></div><script>
 document.querySelector("#host").attachShadow({mode:"open"}).innerHTML="<p>Shadow <strong>City</strong></p>";
 </script>`;
 await ctx.route("https://text.example.org/**",r=>r.fulfill({contentType:"text/html",body:html}));
 await act({op:"open",url:"https://text.example.org/"});
 const seek=(query,index=1,revision,exact=false)=>act({op:"locate_text",query,index,revision,exact});
 const p=ctx.pages()[0];
 const a=(await seek("Alpha Beta")).text_match;
 assert.equal(a.total,2);
 assert(a.visible&&a.before.includes("🌐")&&a.boxes.length>=2);
 assert.equal(a.match,"Alpha Beta");
 const b=(await seek("Alpha Beta",2,a.revision)).text_match;
 assert(b.visible&&b.after.includes("東京"));
 assert.equal((await seek("Alpha Beta",3,a.revision)).text_match.found,false);
 assert.equal((await seek("Alpha Beta",1,undefined,true)).text_match.total,1);
 assert.equal((await seek("[20]*")).text_match.total,1);
 assert((await seek("Shadow City")).text_match.visible);
 assert((await seek("nested text")).text_match.visible);
 assert(!(await seek("clipped target")).text_match.visible);
 assert(!(await seek("Collapsed words")).text_match.found);
 assert((await seek("Closed section")).text_match.visible);
 assert(!(await seek("Completely masked")).text_match.visible);
 assert((await seek("Horizontal match")).text_match.visible);
 await assert.rejects(seek("nested text",1,a.revision));
 await p.evaluate(()=>document.body.append(" new text"));
 await assert.rejects(seek("Alpha Beta",2,a.revision));
 const stable=(await seek("Alpha Beta")).text_match;
 await p.reload();
 await assert.rejects(seek("Alpha Beta",1,stable.revision));
 assert.equal(await p.evaluate(()=>getSelection().toString()),"");
 console.log("Rendered text, visibility, inline, shadow, stale and nested scroll passed");
}
run().catch(e=>{console.error(e);process.exitCode=1;}).finally(stop);
