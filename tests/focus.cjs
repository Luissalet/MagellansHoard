const assert=require("node:assert/strict");
const {start,act,stop}=require("../browser.cjs");
async function run(){
 const ctx=await start({proxy:"http://127.0.0.1:9",key:"test"});
 const body=`<button id="other">Back</button>
 <div role="treeitem" tabindex="0" aria-expanded="true">Parent<ul role="group"><li role="treeitem">Child</li></ul></div>
 <div role="slider" aria-label="Red" tabindex="0" aria-valuenow="50" aria-valuemin="0" aria-valuemax="100">Red</div>
 <table role="grid"><tr><td tabindex="0">Date</td></tr></table>
 ${"<button>Extra</button>".repeat(50)}
 <input aria-label="Pick" role="combobox" tabindex="0" aria-controls="choices" aria-activedescendant="first">
 <ul id="choices" role="listbox"><li id="first" role="option">Apple</li><li id="next" role="option">Pear</li></ul>
 <div id="host" role="button"></div>
 <script>document.getElementById("host").attachShadow({mode:"open"}).innerHTML="<button>Inner</button>"</script>
 <span id="unrelated">Secret</span>`;
 await ctx.route("https://form.example.org/**",r=>r.fulfill({contentType:"text/html",body}));
 const v=await act({op:"open",url:"https://form.example.org/"});
 const p=ctx.pages().find(p=>p.url().startsWith("https://form.example.org"));
 const focus=()=>act({op:"observe",value:"focus"});
 assert.equal(v.items.find(i=>i.role==="treeitem").name,"Parent");
 assert.equal(v.items.find(i=>i.role==="gridcell").name,"Date");
 assert(!v.items.some(i=>i.role==="combobox"));
 const box=p.locator("[role=combobox]");
 await box.focus();
 const q=await focus();
 assert.equal(q.total,1);
 assert.equal(q.items[0].active_descendant,"Apple");
 assert(q.items[0].focused);
 await p.locator("#next").evaluate(el=>el.innerText="Apple");
 await box.evaluate(el=>el.setAttribute("aria-activedescendant","next"));
 await assert.rejects(act({op:"key",ref:q.items[0].ref,value:"Enter"}),/changed/);
 await assert.rejects(act({op:"enter",ref:q.items[0].ref}),/changed/);
 const changed=await act({op:"observe",value:"focus",delta:true,revision:q.revision});
 assert(!changed.unchanged);
 await p.locator("#next").evaluate(el=>el.replaceWith(el.cloneNode(true)));
 await assert.rejects(act({op:"key",ref:changed.items[0].ref,value:"Enter"}),/changed/);
 await box.evaluate(el=>el.setAttribute("aria-activedescendant","unrelated"));
 assert.equal((await focus()).items[0].active_descendant,undefined);
 await p.locator("[role=slider]").focus();
 const {items:[s]}=await focus();
 assert.equal(s.value_now,"50");
 await p.locator("#other").focus();
 await assert.rejects(act({op:"key",ref:s.ref,value:"ArrowRight"}),/changed/);
 await p.getByText("Inner",{exact:true}).focus();
 const deep=await focus();
 assert.equal(deep.total,1);
 assert.equal(deep.items[0].name,"Inner");
 console.log("Focus, windows, keyboard state and stale references OK");
}
run().catch(e=>{console.error(e);process.exitCode=1;}).finally(()=>stop());
