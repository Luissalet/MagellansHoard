// Runs in the public page. Do not copy form values, hidden inputs, arbitrary
// schema properties, HTML or script bodies. Every field is an untrusted claim.
function structuredPage() {
  const clean = (x, n=180) => typeof x === "string" || typeof x === "number"
    ? String(x).trim().replace(/\s+/g," ").slice(0,n) : "";
  const array = x => Array.isArray(x) ? x.slice(0,60) : x == null ? [] : [x];
  const typeNames = o => array(o?.["@type"]).map(t=>clean(t).replace(/^https?:\/\/schema\.org\//,""));
  const text = x => array(x).map(v=>clean(v?.name ?? v)).filter(Boolean).join(", ").slice(0,240);
  const sparse = fields => Object.fromEntries(Object.entries(fields).filter(([,v])=>v!=="" && v!==undefined));
  const link = value => {
    if(typeof value !== "string" || !value.trim() || value.length>1500) return "";
    try {
      const u=new URL(value,location.href);
      if(u.protocol==="https:" && !u.username && !u.password) return u.href;
    } catch {}
    return "";
  };
  const declared = (key,n=260) => clean(document.querySelector('meta[name="'+key+'"],meta[property="'+key+'"]')?.content,n);
  const metadata=sparse({
    canonical:link(document.querySelector('link[rel~="canonical"]')?.href),
    language:clean(document.documentElement.lang,35),
    title:declared("og:title")||declared("citation_title")||clean(document.title),
    description:declared("description",450)||declared("og:description",450),
    author:declared("author")||declared("citation_author"),
    published:declared("article:published_time")||declared("citation_publication_date")||declared("citation_date"),
    arxiv:declared("citation_arxiv_id"),
    doi:declared("citation_doi"), pdf:link(declared("citation_pdf_url",1500)),
    image:link(declared("og:image",1500))
  });
  const citations=Array.from(document.querySelectorAll('meta[name="citation_author"]'));
  if(citations.length)metadata.authors=citations.slice(0,40).map(n=>clean(n.content,140)).filter(Boolean);
  const dates=[];
  const clocks=document.querySelectorAll("time[datetime]");
  for(const [index,n] of Array.from(clocks).slice(0,60).entries()){
    if(!n.getClientRects().length || getComputedStyle(n).visibility==="hidden")continue;
    const container=n.closest("li,article,tr,[itemtype]");
    const heading=container?.querySelector("h1,h2,h3,h4,[itemprop=name],.event-title,th");
    const anchor=heading?.closest("a")||heading?.querySelector("a");
    const location=container?.querySelector('[itemprop=location],.event-location,.p-location');
    dates.push(sparse({index,datetime:clean(n.dateTime),text:clean(n.innerText),
      heading:clean(heading?.innerText),url:link(anchor?.href),location:clean(location?.innerText)}));
    if(dates.length===24)break;
  }
  const forms=[];
  let formsCut=false;
  const formProp=(form,key)=>Object.getOwnPropertyDescriptor(HTMLFormElement.prototype,key).get.call(form);
  function visibleLabel(label){
    if (!label)return "";
    const walker=document.createTreeWalker(label,NodeFilter.SHOW_TEXT);
    const range=document.createRange(), parts=[];
    for (let i=0, n; (n=walker.nextNode()); i++){
      if (i>=100){formsCut=true;break;}
      const parent=n.parentElement;
      if (!parent || parent.closest('input,textarea,select,button,script,style,[hidden],[contenteditable],[aria-hidden="true"]')) continue;
      if (!parent.checkVisibility({opacityProperty:true,visibilityProperty:true,contentVisibilityAuto:true}))continue;
      range.selectNodeContents(n);
      if (range.getClientRects().length)parts.push(clean(n.data,100));
    }
    return clean(parts.join(" "),100);
  }
  for(const [index,f] of Array.from(document.forms).slice(0,12).entries()){
    const fields=[];
    const elements=formProp(f,"elements");
    if (elements.length>80) formsCut=true;
    for(let i=0;i<Math.min(80,elements.length);i++){
      const node=elements[i];
      if(!["INPUT","TEXTAREA","SELECT"].includes(node.tagName) ||
          ["hidden","file","password","submit","button","image","reset"].includes(node.type) ||
          node.disabled || !node.getClientRects().length || getComputedStyle(node).visibility!=="visible")continue;
      const label=visibleLabel(node.labels?.[0]);
      fields.push(sparse({type:clean(node.type,40),required:node.required,
        label:clean(node.getAttribute("aria-label")||label||node.placeholder||node.name,100),
        choices:node.options?.length}));
      if(fields.length===24)break;
    }
    if(fields.length) forms.push({index,method:formProp(f,"method"),fields});
  }
  const products=[],entities=[],errors=[];
  let visited=0, bytes=0, truncated=false;
  function walk(o,path,depth=0){
    if (!o || typeof o !== "object")return;
    if(depth>7 || ++visited>600){truncated=true;return;}
    if(Array.isArray(o)){
      if(o.length>60)truncated=true;
      o.slice(0,60).forEach((v,i)=>walk(v,path+"["+i+"]",depth+1));
      return;
    }
    const types=typeNames(o);
    const type=types.find(t=>/^(?:WebSite|WebPage|\w*Article|BlogPosting|Book|Recipe|Course|VideoObject|Dataset|JobPosting|Movie|MusicRecording|Report|HowTo|FAQPage|Question|Answer|Restaurant|Hotel|Place|Organization|ProductGroup|\w*Business|\w*Store|\w*Event)$/.test(t));
    const name=clean(o.name)||clean(o.headline);
    const address=o.location?.address??o.address;
    const where=typeof address==="string"?clean(address):[address?.streetAddress,address?.addressLocality,address?.postalCode,address?.addressCountry].map(text).filter(Boolean).join(", ").slice(0,260);
    if(type && entities.length<20){
      entities.push(sparse({type,path,name,url:link(o.url),author:text(o.author),publisher:text(o.publisher),
        description:clean(o.description||o.text,320),published:clean(o.datePublished||o.datePosted),modified:clean(o.dateModified),
        identifier:text(o.identifier?.value??o.identifier),isbn:clean(o.isbn),language:text(o.inLanguage),
        start:clean(o.startDate),end:clean(o.endDate),status:clean(o.eventStatus),location:text(o.location??o.jobLocation),
        address:where,hours:text(o.openingHours),duration:clean(o.duration??o.totalTime),
        latitude:clean(o.geo?.latitude),longitude:clean(o.geo?.longitude)}));
    }else if(type)truncated=true;
    if(types.includes("Product")){
      if(products.length<20){
        const offers=array(o.offers).filter(a=>a&&typeof a==="object").slice(0,5).map(a=>({
          price:clean(a.price??a.lowPrice??a.priceSpecification?.price),currency:clean(a.priceCurrency??a.priceSpecification?.priceCurrency),
          availability:clean(a.availability),...sparse({type:typeNames(a)[0],price_kind:a.price!=null?"price":a.lowPrice!=null?"lowPrice":a.priceSpecification?"priceSpecification":undefined,
          high_price:clean(a.highPrice),seller:text(a.seller),condition:clean(a.itemCondition),url:link(a.url),until:clean(a.priceValidUntil)})
        }));
        products.push({name,sku:clean(o.sku),offers,path,...sparse({url:link(o.url),brand:text(o.brand),gtin:clean(o.gtin??o.gtin13??o.gtin14??o.gtin12??o.gtin8),mpn:clean(o.mpn),color:text(o.color),size:text(o.size)})});
        if(Array.isArray(o.offers)&&o.offers.length>5)truncated=true;
      }else truncated=true;
    }
    for(const key of ["@graph","mainEntity","itemListElement","item","acceptedAnswer","hasVariant","subjectOf"])
      if(o[key])walk(o[key],path+"."+key,depth+1);
  }
  const sources=document.querySelectorAll('script[type="application/ld+json"]');
  for(const [i,node] of Array.from(sources).slice(0,30).entries()){
    const raw=node.textContent;
    if(raw.length>=800000 || bytes+raw.length>2400000){truncated=true;continue;}
    bytes+=raw.length;
    try{walk(JSON.parse(raw),"jsonld["+i+"]");}catch{errors.push(i);}
  }
  return {metadata,products,entities,forms,dates,structured:{scripts:sources.length,invalid:errors,
    truncated:truncated||formsCut||sources.length>30||citations.length>40||clocks.length>60||dates.length===24||document.forms.length>12||forms.some(f=>f.fields.length===24)}};
}
module.exports={structuredPage};
