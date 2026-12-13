const {start,act,stop}=require("../browser.cjs");
const assert=require("node:assert/strict");
async function run(){
 const ctx=await start({proxy:"http://127.0.0.1:9",key:"test"});
 const body=`<!doctype html><title>Typing</title>
 <label>City<input required id="city" onkeyup="document.querySelector('output').textContent+=event.key"></label><output></output>
 <span id="region">Region</span><span id="hint">name</span>
 <input aria-labelledby="region hint" placeholder="State" aria-invalid="true">
 <label>Fixed<input readonly></label>
 <input aria-readonly="true" aria-label="Fixed ARIA">
 <fieldset disabled><input aria-label="Inherited"></fieldset>
 <label>Fruit<select><option value="1">Apple</option><option value="2">Pear</option></select></label>
 <input type="password" aria-label="Password">
 <label>Next<input id="next"></label>
 <input aria-label="Lost focus" onkeyup="document.querySelector('#next').focus()">`;
 await ctx.route("https://form.example.org/**",r=>r.fulfill({contentType:"text/html",body}));
 let v=await act({op:"open",url:"https://form.example.org/"});
 const item=name=>v.items.find(i=>i.name===name);
 assert.equal(item("Inherited"),undefined);
 assert.ok(item("City").required);
 assert.ok(item("Region name").invalid);
 assert.equal(item("Region name").legacy_name,"State");
 assert.ok(!item("Password").editable);
 for(const name of ["Fixed","Fixed ARIA"]){
  assert.ok(item(name).read_only && !item(name).editable);
  await assert.rejects(act({op:"type",ref:item(name).ref,value:"no"}));
  v=await act({op:"observe"});
 }
 v=await act({op:"type",ref:item("City").ref,value:"Cal"});
 assert.ok(v.text.includes("Cal"));
 v=await act({op:"fill_form",steps:[{op:"type",ref:item("City").ref,value:"NY"},{op:"select",ref:item("Fruit").ref,value:"2"}]});
 assert.ok(v.verified);
 assert.equal(item("Fruit").selected,"Pear");
 assert.match(v.text,/Cal.*NY/s);
 const page=ctx.pages()[0];
 await page.locator("#city").evaluate(el=>el.readOnly=true);
 await assert.rejects(act({op:"type",ref:item("City").ref,value:"bad"}),/Control changed/);
 v=await act({op:"observe"});
 await assert.rejects(act({op:"type",ref:item("Lost focus").ref,value:"bad"}),/Typing interrupted/);
 assert.equal(await page.locator("#next").inputValue(),"");
 console.log("Field state, exact names, keyboard events and focus checks passed");
}
run().catch(e=>{console.error(e);process.exitCode=1;}).finally(stop);
