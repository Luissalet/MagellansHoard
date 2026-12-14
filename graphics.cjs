// Returned handles live only in the worker for the current observation.
// The inventory identifies nodes and their labels, not the pixels of a canvas.
function graphics(){
  const roots=[document], nodes=[], summaries=[], sources=[];
  const clean=s=>(s||"").replace(/\s+/g," ").trim();
  const ids=(el,name)=>(el.getAttribute(name)||"").split(/\s+/).slice(0,8)
    .map(id=>id&&el.getRootNode().getElementById(id)?.textContent||"").join(" ");
  const hidden=el=>{
    if(!el.getClientRects().length||getComputedStyle(el).visibility!=="visible") return true;
    for(let n=el;n;n=n.assignedSlot||n.parentElement||n.getRootNode()?.host){
      if(n.matches('[hidden],[aria-hidden="true"]')||getComputedStyle(n).opacity==="0") return true;
    }
    return false;
  };
  let truncated=false;
  for(const root of roots){
    for(const node of root.querySelectorAll("*")){
      if(node.shadowRoot) roots.push(node.shadowRoot);
      if(!node.matches("svg,canvas,img,[role=img],[role=graphics-document]")||hidden(node)) continue;
      const rect=node.getBoundingClientRect();
      if(rect.width<120||rect.height<80) continue;
      if(!node.matches("svg,canvas,img")&&node.querySelector("canvas,svg,img")) continue;
      if(node.parentElement?.closest("svg")) continue;
      if(nodes.length===40){truncated=true;break;}
      const parent=node.parentElement?.closest('[role=graphics-document],[role=img]');
      const caption=node.closest("figure")?.querySelector("figcaption");
      const title=clean(ids(node,"aria-labelledby"))||clean(node.getAttribute("aria-label"))||
        clean(node.getAttribute("alt"))||clean(node.querySelector(":scope > title")?.textContent)||
        clean(parent?.getAttribute("aria-label"))||clean(node.getAttribute("title"));
      const description=clean(ids(node,"aria-describedby"))||clean(node.querySelector(":scope > desc")?.textContent);
      const note=caption&&!hidden(caption)?clean(caption.innerText):"";
      const texts=[title,description,note].filter(Boolean);
      let cut=texts.some(s=>s.length>480);
      const labels=[];
      for(const entry of node.querySelectorAll("[aria-label],text")){
        if(hidden(entry)) continue;
        const s=clean(entry.getAttribute("aria-label")||entry.textContent);
        if(!s||labels.includes(s.slice(0,240))) continue;
        if(labels.length>=80){cut=true;break;}
        if(s.length>240) cut=true;
        labels.push(s.slice(0,240));
      }
      const item={index:nodes.length,kind:node.localName,width:Math.round(rect.width),height:Math.round(rect.height),
        title:title.slice(0,480),description:description.slice(0,480),caption:note.slice(0,480),
        labels,truncated:cut};
      summaries.push(item);
      // Keep these inside the page. Resource URLs and SVG markup may
      // contain unrelated data that must not be sent to a tool consumer.
      sources.push(node.localName==="img"?JSON.stringify([node.currentSrc,node.src,node.srcset]):
        node.localName==="svg"?node.outerHTML:null);
      nodes.push(node);
    }
    if(truncated) break;
  }
  return {nodes,summaries,truncated,sources};
}

async function inventory(frame){
  const list=await frame.evaluateHandle(graphics);
  try{
    const preview=await list.evaluate(({summaries,truncated})=>({
      figures:summaries.map(({labels,...item})=>({...item,label_count:labels.length})),
      figures_truncated:truncated,
    }));
    return {list,preview,url:frame.url(),frame};
  }catch(e){await list.dispose().catch(()=>{});throw e;}
}

async function captureFigure(view,index,valid){
  const {frame,list,url}=view;
  const verify=async()=>{
    if(!valid()||frame.url()!==url) throw Error("Page changed. Extract figures again.");
    const fresh=await frame.evaluateHandle(graphics);
    try{
      const same=await fresh.evaluate((now,{initial,i})=>
        now.nodes[i]===initial.nodes[i]&&now.sources[i]===initial.sources[i]&&
        JSON.stringify(now.summaries[i])===JSON.stringify(initial.summaries[i]),
        {initial:list,i:index});
      if(!same) throw Error("Figure changed. Extract figures again.");
    }finally{await fresh.dispose().catch(()=>{});}
  };
  if(!url.startsWith("https://")||!Number.isInteger(index)||!view.preview.figures[index])
    throw Error("Choose a public figure from the last extraction.");
  const item=await list.evaluate((x,i)=>x.summaries[i],index);
  if(item.width>2400||item.height>2400||item.width*item.height>3000000)
    throw Error("Figure too large. Capture a smaller region.");
  const element=await list.evaluateHandle((x,i)=>x.nodes[i],index);
  try{
    await verify();
    await element.scrollIntoViewIfNeeded({timeout:3000});
    await verify();
    const shot=()=>element.screenshot({type:"jpeg",quality:90,timeout:4500});
    const bytes=await shot();
    if(bytes.length>3*1024*1024) throw Error("Figure too large.");
    await new Promise(resolve=>setTimeout(resolve,200));
    await verify();
    if(!bytes.equals(await shot())) throw Error("Figure is changing. Wait and extract again.");
    await verify();
    const text=[item.title,item.caption,item.description,...item.labels].filter(Boolean).join("\n");
    return {figure:item,title:item.title||item.caption||await frame.title(),image:bytes.toString("base64"),
      image_sha256:require("node:crypto").createHash("sha256").update(bytes).digest("hex"),
      capture:{url,text,truncated:item.truncated}};
  }finally{await element.dispose().catch(()=>{});}
}
module.exports={inventory,captureFigure};
