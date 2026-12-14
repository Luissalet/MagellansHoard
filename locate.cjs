// Read rendered text nodes without changing the selection, focus or markup.
// Return a range handle to the worker. Only bounded context goes to callers.
function textRanges({query,exact,index}) {
  const pattern=new RegExp(query.replace(/[.*+?^${}()|[\]\\]/g,"\\$&").replace(/\s+/g,"\\s+"),exact?"gu":"giu");
  const blocks=[];
  let nodes=[], length=0, visited=0, count=0, target=null;
  function flush() {
    if(!nodes.length) return;
    const text=nodes.map(n=>n.data).join("");
    if(text.trim()){
      blocks.push(text);
      pattern.lastIndex=0;
      for(let hit; (hit=pattern.exec(text));){
        count++;
        if(count!==index)continue;
        const range=document.createRange(), start=hit.index, end=pattern.lastIndex;
        let pos=0;
        for(const node of nodes){
          const next=pos+node.length;
          if(pos<=start&&start<next)range.setStart(node,start-pos);
          if(pos<end&&end<=next){range.setEnd(node,end-pos);break;}
          pos=next;
        }
        const trim=s=>s.replace(/\s+/g," ");
        target={
          range,
          context:{
            before:trim(Array.from(text.slice(0,start)).slice(-180).join("")),
            match:trim(hit[0]),
            after:trim(Array.from(text.slice(end,end+370)).slice(0,180).join("")),
          },
        };
      }
    }
    nodes=[];
  }
  function visit(node,depth) {
    if(++visited>60000||depth>256)throw Error("Large document. Search the accessibility tree instead.");
    if(node.nodeType===3){
      length+=node.length;
      if(length>1200000)throw Error("Large document. Search the accessibility tree instead.");
      if(node.length)nodes.push(node);
      return;
    }
    if(node.nodeType!==1)return;
    const tag=node.localName;
    if(["script","style","noscript","template","input","textarea","select","iframe","canvas","svg"].includes(tag)||node.isContentEditable){
      flush();return;
    }
    const style=getComputedStyle(node);
    if(style.display==="none"||style.visibility!=="visible"||style.opacity==="0"||style.contentVisibility==="hidden")return;
    const stop=tag==="br"||!["inline","contents"].includes(style.display);
    if(stop)flush();
    if(node.shadowRoot){
      flush();
      for(const child of node.shadowRoot.childNodes)visit(child,depth+1);
      flush();
    }else if(tag==="slot"&&node.assignedNodes().length){
      flush();
      for(const child of node.assignedNodes()){
        visit(child,depth+1);
        flush();
      }
    }else{
      for(const child of node.childNodes)visit(child,depth+1);
    }
    if(stop)flush();
  }
  if(document.body)visit(document.body,0);
  flush();
  return {blocks,target,count};
}

async function locateText(r,frame,hash,observe) {
  const query=(r.query||"").trim(), index=r.index||1;
  if(!query||query.length>480||index<1||index>1000000)
    throw Error("Indica una frase y un número de aparición válido.");
  const params={query,index,exact:!!r.exact};
  const scan=async()=>{
    const handle=await frame.evaluateHandle(textRanges,params);
    try{
      const data=await handle.evaluate(t=>({blocks:t.blocks,count:t.count}));
      const revision=hash(JSON.stringify([frame.url(),query,params.exact,data.blocks]));
      return {handle,total:data.count,revision};
    }catch(error){await handle.dispose();throw error;}
  };
  const changed=()=>Error("El texto ha cambiado. Repite la búsqueda.");
  const first=await scan();
  try{
    if(r.revision&&r.revision!==first.revision)throw changed();
    if(index<=first.total){
      await first.handle.evaluate(({target})=>{
        const el=target.range.startContainer.parentElement;
        if(!el?.isConnected)throw Error("Text detached");
        el.scrollIntoView({block:"center",inline:"nearest",behavior:"instant"});
        // An entire paragraph may extend over several viewports.
        for(let node=el;node;node=node.parentElement||node.getRootNode()?.host){
          if(node===document.scrollingElement||node.scrollHeight<=node.clientHeight||
              !/auto|scroll/.test(getComputedStyle(node).overflowY))continue;
          const pos=target.range.getClientRects()[0];
          if(pos)node.scrollBy({top:pos.top-node.getBoundingClientRect().top-node.clientHeight/2,behavior:"instant"});
        }
        const box=target.range.getClientRects()[0];
        if(box)window.scrollBy({top:box.top-innerHeight/2,behavior:"instant"});
      });
      await frame.waitForTimeout(150);
    }
  }finally{await first.handle.dispose();}
  const view=await observe({...r,query:"",offset:0,text_offset:0,delta:false});
  const last=await scan();
  try{
    if(first.revision!==last.revision)throw changed();
    const result={query,exact:params.exact,index,total:last.total,revision:last.revision,found:index<=last.total};
    if(result.found)Object.assign(result,await last.handle.evaluate(({target})=>{
      const rects=[...target.range.getClientRects()].filter(b=>b.width>0&&b.height>0);
      const boxes=rects.slice(0,40).map(b=>[b.x,b.y,b.width,b.height].map(Math.round));
      const visible=rects.some(b=>{
        const x=b.x+b.width/2, y=b.y+b.height/2;
        if(x<0||y<0||x>=innerWidth||y>=innerHeight)return false;
        let el=document.elementFromPoint(x,y);
        while(el?.shadowRoot){
          const child=el.shadowRoot.elementFromPoint(x,y);
          if(!child||el===child)break;
          el=child;
        }
        return !!el&&target.range.intersectsNode(el);
      });
      return {...target.context,boxes,visible};
    }));
    return {...view,text_match:result};
  }finally{await last.handle.dispose();}
}
module.exports={locateText};
