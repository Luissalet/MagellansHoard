const { start, act, stop } = require("../browser.cjs");
const { waitForCondition } = require("../wait.cjs");
const assert = require("node:assert/strict");
async function run(){
  const ctx=await start({ proxy:"http://127.0.0.1:9", key:"test" });
  const url="https://top.example.org/";
  await ctx.route(url, route=>route.fulfill({ contentType:"text/html",
    body:'<!doctype html><title>Fixture</title><p>Working</p><button disabled>Open</button><button>Second</button><button>Second</button>'
  }));
  await act({op:"open",url});
  const wait=(condition,value,role,timeout_ms=1600)=>act({op:"wait",condition,value,role,timeout_ms});
  const page=ctx.pages()[0];
  const check=async(condition,value,role)=>{
    const v=await wait(condition,value,role);
    assert.equal(v.wait_result.outcome,"met");
    assert.equal(v.verified,true);
    assert.ok(v.revision);
  };
  await check("url",url);
  await check("visible","Open","button");
  const duplicate=await wait("visible","Second","button",280);
  assert.equal(duplicate.verified,false);
  assert.equal(duplicate.wait_result.matches,2);
  assert.equal(duplicate.wait_result.outcome,"timeout");
  await page.evaluate(()=>setTimeout(()=>document.querySelector("button").disabled=false,200));
  await check("enabled","Open","button");
  await page.evaluate(()=>setTimeout(()=>document.querySelector("p").textContent="Complete",180));
  await check("gone","Working");
  await check("text","Complete");
  await page.evaluate(()=>document.querySelector("button").hidden=true);
  await check("hidden","Open","button");
  assert.equal((await wait("gone","Complete",undefined,270)).verified,false);
  assert.equal((await wait("url",url+"other",undefined,270)).verified,false);
  const changed=await waitForCondition(page.mainFrame(), {condition:"text",value:"Complete"},()=>1,async()=>{
    await page.evaluate(()=>document.querySelector("p").textContent="Updated");
    return {};
  });
  assert.equal(changed.wait_result.outcome,"changed");
  await assert.rejects(wait("visible","Name","unsupported"));
  await assert.rejects(wait("url","https://name@top.example.org/"));
  await assert.rejects(wait("text","Updated",undefined,0));
  await assert.rejects(wait("gone","",undefined,600));
  await assert.rejects(wait("invalid","Updated"));
  assert.ok((await act({op:"wait",value:"Updated"})).revision);
  await page.setContent('<p><span>Visible </span><span hidden>Secret</span></p><div style="opacity:0">Transparent<button>Other</button></div><p>All <b>shown</b></p>');
  for (const exact of [true,false]) {
    for (const value of ["Visible Secret", "Transparent"]) {
      const args={op:"wait", exact, value, timeout_ms:400};
      assert.equal((await act({...args, condition:"text"})).verified,false);
      assert.equal((await act({...args, condition:"gone"})).verified,true);
    }
    for (const value of ["Visible","All shown"])
      assert.equal((await act({op:"wait",condition:"text",exact,value,timeout_ms:500})).verified,true);
  }
  await check("hidden","Other","button");
  console.log("Conditional and legacy waits passed");
}
run().catch(e=>{console.error(e);process.exitCode=1;}).finally(stop);
