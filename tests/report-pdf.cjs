const assert=require("node:assert/strict");
const {html,render}=require("../report-pdf.cjs");
const text='<img src="https://invalid.example/test"><a href="file:///example">text</a>';
const report={title:text,version:2,status:"partial",notice:text,issues:[text],
  rows:[{question:text,group_count:1,status:"matched",leads:[0],citations:[
    {source:0,group:1,also:[1],quote:text,ref:"hoard://magellan/evidence/test.2.hash.20.57"}]}],
  urls:['https://example.org/a?x=1&b=2','javascript:alert(1)'],
  context:{questions:[{selected:1,available:2}],used_chars:37,limit_chars:50,omitted:1},
  deltas:[{field:text,url:'https://example.org/',before:"a",after:text}]};
const markup=html(report);
assert(!markup.includes('<img'));
assert(!markup.includes('href="file:')&&!markup.includes('href="javascript:'));
assert(markup.includes("https://example.org/a?x=1&amp;b=2"));
assert(markup.includes("Citas incluidas 1 de 2")&&markup.includes("[20, 57)"));
assert(markup.includes("Citas omitidas · 1")&&markup.includes("Cambios"));
render(report).then(data=>{
 assert(data.subarray(0,5).toString()==="%PDF-");
 console.log("PDF output, source links, quote budget and escaped data OK");
}).catch(e=>{console.error(e);process.exitCode=1;});
