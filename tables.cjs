// Runs in the selected document. Preserve native table indices and append
// non-native ARIA grids. Window addresses always use DOM order, never a
// provider's logical index, which may have gaps in virtualized views.
async function extractTables({table,row,column,single,archive,move,revision,expected,collect}) {
  const selector='table,[role="grid"],[role="treegrid"],[role="table"]';
  // Keep old indices in the main tree. Append open roots breadth first.
  const roots=[document], all=[], headers=[];
  const rootName=t=>t.getRootNode()?.host?.localName?.slice(0,90)||"";
  let lightCount=0;
  for(const root of roots){
    for(const t of root.querySelectorAll("table")) all.push(t);
    for(const t of root.querySelectorAll(selector)) if(t.tagName!=="TABLE") all.push(t);
    if(root===document) lightCount=all.length;
    for(const h of root.querySelectorAll("h1,h2,h3")) headers.push(h);
    for(const n of root.querySelectorAll("*")) if(n.shadowRoot) roots.push(n.shadowRoot);
  }
  if(single && !all[table]) throw Error("Table not found");
  if(expected && all[table]!==expected.element) throw Error("Table changed. Extract it again.");
  // Limit navigation to the table or a nearby scroll container, never the document.
  function viewport(t){
    let el=t;
    for(let i=0;i<4&&el&&el!==document.body&&el!==document.documentElement;i++,el=el.parentElement||el.getRootNode()?.host){
      if(el.clientHeight>0 && el.scrollHeight>el.clientHeight+1 &&
         /^(auto|scroll|overlay)$/.test(getComputedStyle(el).overflowY)) return el;
    }
  }
  let target;
  // innerText on a shadow cell can omit all assigned nodes. Read slot
  // assignments in place, keeping fallback content only for empty slots.
  const text=c=>{
    if(!c) return "";
    if(!rootName(c)&&!c.shadowRoot) return c.innerText??c.textContent??"";
    const parts=[], stack=[c];
    while(stack.length){
      const n=stack.pop();
      if(n===null){parts.push(" ");continue;}
      if(n.nodeType===3){parts.push(n.nodeValue);continue;}
      if(n.nodeType!==1||n.matches('script,style,noscript,input,textarea,select,[hidden],[contenteditable],[aria-hidden="true"]')) continue;
      const style=getComputedStyle(n);
      if(style.display==="none"||style.visibility==="hidden"||style.visibility==="collapse") continue;
      if(n.tagName==="BR") parts.push(" ");
      if(["block","flex","grid","list-item","table","table-row","table-cell"].includes(style.display)){
        parts.push(" ");
        stack.push(null);
      }
      let children=n.shadowRoot?.childNodes??n.childNodes;
      if(n.tagName==="SLOT"){
        const assigned=n.assignedNodes({flatten:true});
        if(assigned.length) children=assigned;
      }
      for(let j=children.length-1;j>=0;j--) stack.push(children[j]);
    }
    return parts.join("").replace(/\s+/g," ").trim();
  };
  const data={headings:headers.slice(0,80).map(n=>text(n).slice(0,240)),heading_count:headers.length,
    tables:[],table_info:[],table_count:all.length};
  if(lightCount<all.length){
    data.component_start=lightCount;
    data.component_tables=all.slice(lightCount,lightCount+40).map((t,i)=>({index:lightCount+i,host:rootName(t)}));
  }
  const positive=(node,name)=>{
    const value=Number(node.getAttribute(name));
    return Number.isSafeInteger(value)&&value>0&&value<=2147483647?value:0;
  };
  const declared=(node,name)=>node.getAttribute(name)==="-1"?-1:positive(node,name);
  const ownRows=t=>[...t.querySelectorAll('[role="row"]')].filter(tr=>tr.closest(selector)===t);
  const ownCells=(t,tr)=>[...tr.querySelectorAll('[role="cell"],[role="gridcell"],[role="columnheader"],[role="rowheader"]')]
    .filter(c=>c.closest('[role="row"]')===tr && c.closest(selector)===t);
  for(const [index,t] of all.entries()){
    if(single?index!==table:index>=3) continue;
    const nativeTable=t.tagName==="TABLE";
    const port=viewport(t);
    if(expected&&expected.port!==port) throw Error("Table scroller changed. Extract again.");
    const scroll=port ? {top:port.scrollTop,maximum:port.scrollHeight-port.clientHeight,height:port.clientHeight} : null;
    if(move) target={element:t,port,scroll};
    const role=t.getAttribute("role");
    const kind=["table","grid","treegrid"].includes(role)?role:"";
    const rows=nativeTable?Array.from(t.rows):ownRows(t);
    const cells=rows.map(tr=>nativeTable?Array.from(tr.cells):ownCells(t,tr));
    const cols=cells.reduce((max,line)=>Math.max(max,line.length),0);
    const start=single?row:0, col=single?column:0;
    const end=Math.min(rows.length,start+(single?50:40)), right=Math.min(cols,col+12);
    const spans=[],shortened=[];
    // Some grids expose logical row positions only on cells. Keep all
    // explicit positions in the revision even for conflicting markup.
    const cellRows=cells.map(line=>line.map(c=>positive(c,"aria-rowindex")));
    const explicitRows=rows.map(tr=>positive(tr,"aria-rowindex"));
    const rowIndices=explicitRows.map((n,i)=>{
      const declared=new Set(cellRows[i].filter(Boolean));
      if(n) declared.add(n);
      return declared.size===1?[...declared][0]:0;
    });
    const columnIndices=[];
    let partial=!!t.getAttribute("aria-owns");
    const declaredRows=declared(t,"aria-rowcount"), declaredCols=declared(t,"aria-colcount");
    if((declaredRows && declaredRows!==rows.length)||(declaredCols && declaredCols!==cols)) partial=true;
    const hasCellRows=cellRows.some(line=>line.some(Boolean));
    const rowNumbers=hasCellRows||explicitRows.some(Boolean);
    const values=cells.map((line,i)=>{
      const tr=rows[i];
      if((rowNumbers&&rowIndices[i]!==i+1)||tr.hasAttribute("aria-owns")) partial=true;
      const first=positive(tr,"aria-colindex");
      let expected=1;
      const indices=[];
      const values=line.map((c,j)=>{
        const across=nativeTable?c.colSpan:positive(c,"aria-colspan")||1;
        const down=nativeTable?c.rowSpan:
          c.getAttribute("aria-rowspan")?.trim()==="0"?0:positive(c,"aria-rowspan")||1;
        if(across!==1 || down!==1) spans.push({row:i,column:j,across,down});
        const logical=positive(c,"aria-colindex")||(first?first+expected-1:0);
        if(logical&&logical!==expected) partial=true;
        indices.push(logical);
        expected+=across;
        return text(c);
      });
      if(indices.some(Boolean)&&indices.some(n=>!n)) partial=true;
      if(declaredCols>0&&expected-1<declaredCols) partial=true;
      columnIndices.push(indices);
      return values;
    });
    const caption=text(t.caption) || (t.getAttribute("aria-label")||"").slice(0,500) ||
      (t.getAttribute("aria-labelledby")||"").split(/\s+/).slice(0,8)
        .map(id=>id&&text(t.getRootNode().getElementById(id))||"").join(" ").trim().slice(0,500);
    const meta={};
    if(kind) meta.role=kind;
    if(declaredCols) meta.declared_columns=declaredCols;
    if(rowNumbers) meta.row_indices=rowIndices;
    if(columnIndices.some(line=>line.some(Boolean))) meta.column_indices=columnIndices;
    if(partial) meta.partial=true;
    const header=cells[0]?.length&&cells[0].every(c=>c.tagName==="TH"||c.getAttribute("role")==="columnheader");
    const record={index,caption,count:rows.length,columns:cols,header_rows:t.tHead?.rows.length||(header?1:0),
      foot_rows:t.tFoot?.rows.length||0,declared:declaredRows,spans,rows:values,...meta};
    const hidden=el=>!!el.closest('[hidden],[aria-hidden="true"]')||
      ["hidden","collapse"].includes(getComputedStyle(el).visibility)||!el.getClientRects().length;
    const visibility=scroll&&rowNumbers?rows.map((tr,i)=>hidden(tr)?2:cells[i].some(hidden)?1:0):[];
    const firstColumns=rows.map(tr=>positive(tr,"aria-colindex"));
    const signature=[location.href,record];
    if(visibility.length) signature.push(visibility,firstColumns);
    if(rootName(t)) signature.push(rootName(t));
    if(scroll) signature.push(scroll);
    if(hasCellRows) signature.push(explicitRows,cellRows);
    const bytes=new TextEncoder().encode(JSON.stringify(signature));
    if(archive){
      if(bytes.length>1048576||rows.length*cols>100000) throw Error("Use table windows for a large table");
      if(collect){
        record.external=t.hasAttribute("aria-owns")||rows.some(tr=>tr.hasAttribute("aria-owns"));
        record.footer=!!t.tFoot&&[...t.tFoot.rows].some(tr=>!tr.hidden);
        record.visibility=visibility;
        record.first_columns=firstColumns;
      }
      data.dataset=record;
    }
    const window=values.slice(start,end).map((line,i)=>line.slice(col,right).map((raw,j)=>{
      const value=raw.trim();
      if(value.length>500) shortened.push([i+start,j+col]);
      return value.slice(0,500);
    }));
    if(meta.row_indices) meta.row_indices=rowIndices.slice(start,end);
    if(meta.column_indices) meta.column_indices=columnIndices.slice(start,end).map(line=>line.slice(col,right));
    data.tables.push(window);
    data.table_info.push({index,...(scroll?{scroll}:{}),caption:caption.slice(0,200),rows:rows.length,columns:cols,
      declared_rows:t.getAttribute("aria-rowcount"),row:start,column:col,
      next_row:end<rows.length?end:null,next_column:right<cols?right:null,
      truncated_cells:shortened,spans:spans.length>0,headers:(values[0]||[]).slice(col,right).map(v=>v.slice(0,200)),
      ...meta,revision:crypto.subtle.digest("SHA-256",bytes)});
  }
  for(const info of data.table_info) info.revision=Array.from(new Uint8Array(await info.revision),v=>v.toString(16).padStart(2,"0")).join("");
  if(move){
    const {element,port,scroll}=target;
    if(!revision||revision!==data.table_info[0].revision||!element.isConnected)
      throw Error("Table changed. Extract it again.");
    if(!port||viewport(element)!==port||port.scrollTop!==scroll.top||port.clientHeight!==scroll.height||
       port.scrollHeight-port.clientHeight!==scroll.maximum) throw Error("No stable table scroller. Extract again.");
    const step=Math.max(1,Math.floor(scroll.height*0.75));
    const top=move==="first"?0:move==="last"?scroll.maximum:scroll.top+(move==="next"?step:-step);
    port.scrollTo({top:Math.max(0,Math.min(top,scroll.maximum)),behavior:"instant"});
    return target;
  }
  return data;
}
// Join full, stable windows of a rectangular virtual grid by logical index.
// The result describes a traversal, not an atomic page snapshot.
async function collectTable(frame,table,revision,current){
  const url=frame.url(), options={single:true,table,row:0,column:0};
  if(!url.startsWith("https://")||!Number.isInteger(table)||table<0||!revision)
    throw Error("Extract a public grid and supply its latest revision.");
  const deadline=Date.now()+30000;
  const guard=()=>{
    if(!current()||frame.url()!==url) throw Error("Page changed. Extract again.");
    if(Date.now()>deadline) throw Error("Traversal time limit. Use individual windows.");
  };
  const expected=await frame.evaluateHandle(extractTables,{...options,move:"first",revision});
  try {
    const rows=new Map();
    let schema,signature,previous=new Set(),windows=0,bytes=0;
    for(;windows<36;windows++){
      let sample,latest="",same=0;
      for(let i=0;i<10;i++){
        await new Promise(resolve=>setTimeout(resolve,160));
        guard();
        sample=await frame.evaluate(extractTables,{...options,expected,archive:true,collect:true});
        const rev=sample.table_info[0].revision;
        same=rev===latest?same+1:0;
        latest=rev;
        if(i>=3&&same>=2) break;
      }
      guard();
      if(same<2) throw Error("Grid is still changing. Extract again.");
      const t=sample.dataset, {scroll}=sample.table_info[0];
      if(!t.row_indices||t.spans.length||t.declared<1||t.declared>10000||!t.columns||
         t.columns*t.declared>100000||t.declared_columns!==t.columns||t.footer||
         t.header_rows>1||t.external||!scroll||(!windows&&scroll.top>0.5))
        throw Error("Use a rectangular grid with declared dimensions and logical row numbers.");
      const shape=JSON.stringify([t.role,t.caption,t.declared,t.columns,t.header_rows]);
      if(!windows){schema=t;signature=shape;}
      if(signature!==shape) throw Error("Grid dimensions or headings changed.");
      let overlap=false;
      const seen=new Set();
      for(const [i,line] of t.rows.entries()){
        const n=t.row_indices[i];
        if(t.visibility[i]===2) continue;
        if(t.visibility[i]||t.first_columns[i]>1)
          throw Error("Hidden cells or inconsistent logical columns.");
        if(!n||n>t.declared||seen.has(n)||line.length!==t.columns||
           !line.some(s=>s.trim())||t.header_rows&&((n===1)!==(i===0))||
           (t.column_indices?.[i].some(Boolean)&&t.column_indices[i].some((v,j)=>v!==j+1)))
          throw Error("Missing or inconsistent logical grid positions.");
        seen.add(n);
        const encoded=JSON.stringify(line);
        if(rows.has(n)){
          if(rows.get(n)!==encoded) throw Error("Conflicting values for a logical row. Extract again.");
          if(n>t.header_rows&&previous.has(n)) overlap=true;
        }else{
          bytes+=Buffer.byteLength(encoded);
          if(bytes>1048576) throw Error("Grid exceeds 1 MiB. Use individual windows.");
          rows.set(n,encoded);
        }
      }
      previous=seen;
      if(windows&&!overlap) throw Error("No matching rows between windows. Use individual windows.");
      if(rows.size===t.declared&&scroll.maximum-scroll.top<0.5){
        const row_indices=Array.from({length:t.declared},(_,i)=>i+1);
        const record={index:table,caption:schema.caption,role:schema.role,columns:t.columns,
          count:t.declared,declared:t.declared,declared_columns:t.columns,header_rows:t.header_rows,
          foot_rows:0,windows:windows+1,row_indices,rows:row_indices.map(n=>JSON.parse(rows.get(n)))};
        const {createHash}=require("node:crypto");
        record.revision=createHash("sha256").update(JSON.stringify([url,record])).digest("hex");
        return {url,table:record};
      }
      if(scroll.maximum-scroll.top<0.5) throw Error("Some declared rows are missing. Use individual windows.");
      // Recheck identity, scroll position and revision before advancing.
      const step=await frame.evaluateHandle(extractTables,{...options,expected,move:"next",revision:latest});
      await step.dispose();
    }
    throw Error("Grid exceeds the window limit. Use individual windows.");
  } finally {
    if(current()&&frame.url()===url)
      await expected.evaluate(({element,port,scroll})=>{
        if(element.isConnected&&port.isConnected) port.scrollTo({top:scroll.top,behavior:"instant"});
      }).catch(()=>{});
    await expected.dispose().catch(()=>{});
  }
}
module.exports={extractTables,collectTable};
