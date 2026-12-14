// Single-use, anonymous ES delivery estimates. All browser traffic goes through
// the public HTTPS proxy. Only cart operations are enabled in this worker.
const hook = key => '[data-hook="' + key + '"]';
const unavailable = reason => ({state:"pending", reason});
const blocked = reason => ({state:"unavailable", reason});
const euros = n => Number.isSafeInteger(n) && n >= 0;
const validCents = v => euros(v) || (typeof v==="string" && /^\d+$/.test(v) && euros(Number(v)));
const pickup = /pick.?up|punto (?:de )?(?:entrega|recogida|retiro)|ponto (?:de )?(?:entrega|recolha)|afhaal|locker|parcel.?shop|punto pack|recogida|recolha|afhalen|abholung|levantar|retiro/i;
function amount(s) {
  const match = String(s).replace(/\s/g,"").match(/^(?:€)?(\d+)(?:[.,](\d{2}))?(?:€|EUR)?$/);
  return match ? Number(match[1])*100 + Number(match[2]||0) : NaN;
}
function total(item, shipping, fees, sum, method) {
  if (![item,shipping,fees,sum].every(euros) || !item || item+shipping+fees!==sum ||
      !method || pickup.test(method)) return unavailable("unverified_total");
  return {state:"quoted",currency:"EUR",price:item/100,shipping:shipping/100,fees:fees/100,total:sum/100,method:method.slice(0,160)};
}
function permitted(req,origin) {
  const u=new URL(req.url());
  if(u.protocol!=="https:" || u.origin!==origin) return false;
  if (u.hostname.endsWith(".amazon.es") && u.pathname==="/portal-migration/hz/glow/address-change") return req.method()==="POST";
  if(u.search)return false;
  if(req.method()==="PATCH") return u.pathname==="/_api/cart-v2/v2/carts/current";
  return req.method()==="POST" && [
    "/cart/add.js","/wp-json/wc/store/v1/cart/add-item","/wp-json/wc/store/v1/cart/update-customer",
    "/_api/cart-v2/v2/carts/current/add-line-items","/_api/cart-v2/v2/carts/current/estimate",
    "/_api/delivery-rates/v1/get-delivery-solutions"
  ].includes(u.pathname);
}
async function request(page,path,body,nonce) {
  const data=await page.evaluate(async ({path,body,nonce})=>{
    const r=await fetch(location.origin+path,{method:body?"POST":"GET",redirect:"error",
      headers:{"Content-Type":"application/json",...(nonce?{Nonce:nonce}:{})},
      body:body?JSON.stringify(body):undefined});
    return {ok:r.ok,status:r.status,nonce:r.headers.get("Nonce"),value:r.ok?await r.json():null};
  },{path,body,nonce});
  if(!data.ok) throw Error("cart_http_"+data.status);
  return data;
}
async function shopify(page,r,info) {
  info.platform="shopify";
  const {value:product}=await request(page,new URL(page.url()).pathname.replace(/\/$/,"")+".js");
  info.title=product.title;
  info.description=(product.description||"").replace(/<[^>]*>/g," ").replace(/\s+/g," ").slice(0,500);
  const variants=product.variants||[];
  info.variants=variants.slice(0,60).map(v=>({id:String(v.id),name:v.title,available:v.available}));
  const selected=r.variant || new URL(r.url).searchParams.get("variant");
  const chosen=selected?variants.find(v=>String(v.id)===selected):variants.length===1?variants[0]:null;
  if(!chosen) return variants.length && variants.every(v=>v.available===false)?blocked("sold_out"):unavailable("select_variant");
  info.variant=String(chosen.id);
  if(chosen.available===false) return blocked("sold_out");
  if(chosen.available!==true)return unavailable("unknown_stock");
  const {value:line}=await request(page,"/cart/add.js",{id:chosen.id,quantity:1});
  const {value:cart}=await request(page,"/cart.js");
  if(cart.currency!=="EUR" || !(cart.taxes_included ?? /impostos incluídos|impuestos incluidos|tax included|inkl\. mwst|iva inclu[ií]do/i.test(await page.locator("main").innerText())) || cart.item_count!==1 ||
      String(cart.items[0].variant_id)!==info.variant || cart.total_price!==line.final_line_price)
    return unavailable("check_currency_tax_or_cart");
  const q=new URLSearchParams({"shipping_address[zip]":r.postcode,"shipping_address[country]":"Spain",
    "shipping_address[province]":r.province||""});
  const {value:rates}=await request(page,"/cart/shipping_rates.json?"+q);
  const choices=(rates.shipping_rates||[]).filter(x=>x.currency==="EUR" && x.name && !pickup.test(x.name)
    && euros(amount(x.price))).sort((a,b)=>amount(a.price)-amount(b.price));
  if(!choices.length) return unavailable("no_home_rate");
  const fee=amount(choices[0].price);
  return total(cart.total_price,fee,0,cart.total_price+fee,choices[0].name);
}

const provinces="VI AB A AL AV BA PM B BU CC CA CS CR CO C CU GI GR GU SS H HU J LE L LO LU M MA MU NA OR O P GC PO SA TF S SG SE SO T TE TO V VA BI ZA Z CE ML".split(" ");
async function woo(page,r,info) {
  info.platform="woocommerce";
  const button=page.locator("form.cart button[name=add-to-cart]");
  if(await button.count()!==1 || !await button.isEnabled())return unavailable("select_variant");
  const id=Number(await button.getAttribute("value"));
  if(!Number.isSafeInteger(id)||id<1)return unavailable("missing_id");
  const root="/wp-json/wc/store/v1/cart";
  const a=await request(page,root);
  if(!a.nonce||a.value.items.length)return unavailable("cart_not_empty");
  const b=await request(page,root+"/add-item",{id,quantity:1},a.nonce);
  const {value:c}=await request(page,root+"/update-customer",{shipping_address:{
    country:"ES",state:provinces[Number(r.postcode.slice(0,2))-1],postcode:r.postcode,city:r.city||""}},b.nonce||a.nonce);
  const t=c.totals;
  const cents=["total_items","total_items_tax","total_shipping","total_shipping_tax","total_fees","total_fees_tax","total_price"];
  if(!t || !cents.every(k=>validCents(t[k])))return unavailable("missing_charges");
  if(c.items.length!==1||c.items[0].id!==id||c.items[0].quantity!==1||t.currency_code!=="EUR"||
     t.currency_minor_unit!==2||c.shipping_address.country!=="ES"||c.shipping_address.postcode!==r.postcode||
     c.shipping_rates.length!==1)return unavailable("check_cart_or_destination");
  info.title=c.items[0].name;
  const rate=c.shipping_rates[0].shipping_rates.find(x=>x.selected);
  if(!rate||pickup.test(rate.method_id))return unavailable("no_home_rate");
  return total(+t.total_items + +t.total_items_tax,+t.total_shipping + +t.total_shipping_tax,
    +t.total_fees + +t.total_fees_tax,+t.total_price,rate.name);
}

function fold(value) {
  return String(value).normalize("NFD").replace(/\p{M}/gu,"").toLowerCase().replace(/\s+/g," ").trim();
}
async function wix(page,r,info) {
  info.platform="wix";
  const get=key=>page.locator(hook(key)).first();
  const read=async key=>(await get(key).innerText()).trim();
  const button=get("add-to-cart");
  if(!await button.isEnabled())return unavailable("variant_or_stock");
  const cart=page.locator('a[href$="/cart-page"]').first();
  const path=await cart.getAttribute("href",{timeout:1900}).catch(()=>new URL(page.url()).pathname.replace(/\/product-page\/.+$/,"/cart-page"));
  const url=new URL(path,page.url());
  if(url.origin!==new URL(page.url()).origin)return unavailable("wrong_cart");
  await page.waitForTimeout(1000);
  const added=page.waitForResponse(res=>res.url().endsWith("/carts/current/add-line-items")&&res.ok(),{timeout:7500}).catch(()=>null);
  await button.click();
  if(!await added)return unavailable("no_cart_confirmation");
  await page.goto(url.href,{waitUntil:"domcontentloaded"});
  await get("DestinationPicker.Button").waitFor({timeout:6500});
  const name=await read("CartItemDataHook.name");
  if(await page.locator(hook("CartItemsDataHook.item")).count()!==1 || fold(name)!==fold(info.title) ||
    await page.locator('input[type="number"]').first().inputValue()!=="1")return unavailable("check_cart");
  await get("DestinationPicker.Button").click();
  async function choose(key,test){
    const select=get("InlineAddressForm."+key+"Dropdown");
    if(test.test(fold(await select.innerText())))return;
    await select.locator("button").first().click();
    const options=page.locator('[role="option"]:visible, [data-hook="dropdown-option"]:visible');
    await options.first().waitFor();
    for(const opt of await options.all()){
      if(test.test(fold(await opt.innerText()))){await opt.click();return;}
    }
    throw Error("destination");
  }
  await choose("Country",/^(?:country |pais )?(spain|espana|espanha)$/);
  const region=fold(r.province).replace(/[^a-z ]/g,"");
  if(!region)return unavailable("province_required");
  await choose("Subdivision",new RegExp("\\b"+region+"\\b"));
  await page.locator('input'+hook("InlineAddressForm.PostalCodeField")).fill(r.postcode);
  const update=page.waitForResponse(res=>res.request().method()==="PATCH" && res.url().endsWith("/carts/current") &&
    res.request().postData()?.includes(r.postcode)&&res.ok(),{timeout:6500}).catch(()=>null);
  await get("InlineAddressForm.Action").click();
  if(!await update)return unavailable("postcode_not_confirmed");
  await get("InlineAddressForm.Action").waitFor({state:"hidden"});
  await page.waitForTimeout(1150);
  const dest=fold(await read("DestinationPicker.Button"));
  if(!dest.includes(region)||!/(spain|espana|espanha)/.test(dest))return unavailable("wrong_destination");
  const sum=await read("Total.Value");
  if(!sum.includes("€")||!await get("CartDisclaimers.TaxIncluded").isVisible())return unavailable("check_currency_tax");
  const result=total(amount(await read("SubTotals.Value")),amount(await read("TotalShipping.Value")),0,amount(sum),await read("DeliveryMethod.Root"));
  // A language badge is only usable on a card linking to the exact product.
  if (/elite trainer box|\betb\b/i.test(info.title) && /\/product-page\//.test(new URL(r.url).pathname)) {
    const category=new URL(r.url);
    category.pathname=category.pathname.replace(/\/product-page\/.*$/, "/etb");
    category.search=category.hash="";
    try {
      await page.goto(category.href,{waitUntil:"domcontentloaded",timeout:5200});
      const card=await page.locator("li a[href]").evaluateAll((nodes,path)=>{
        const link=nodes.find(a=>new URL(a.href).pathname===path);
        return link?.closest("li")?.innerText||"";
      },new URL(r.url).pathname);
      const badge=card.split("\n").find(x=>/^(ENG|ESP|ES|EN|FR|DE|IT|JP|PT)$/i.test(x.trim()));
      if(badge && fold(card).includes(fold(name))) {
        info.language_badge=badge.trim();
        info.language_source=category.href;
      }
    } catch { /* Missing category evidence does not invalidate a cart quote. */ }
  }
  return result;
}

// A delivery message is a listing observation, never a cart quote.
function advertisedOffer(data,postcode){
  const money=s=>{
    const v=String(s).replace(/\s/g,"");
    if(!/^(?:\d{1,6}|\d{1,3}(?:\.\d{3})+),\d{2}€$/.test(v))return NaN;
    return amount(v.replace(/\./g,""));
  };
  if(!/^[0-9]{5}$/.test(postcode)||!new RegExp("\\b"+postcode+"\\b").test(data.destination||""))
    return unavailable("postcode_not_confirmed");
  const missing=[];
  if(!/^en stock\b/i.test(data.stock))missing.push("stock");
  if(data.quantity!=="1")missing.push("one_unit");
  if(!data.seller)missing.push("seller");
  const price=money(data.price);
  if(!euros(price)||!price)missing.push("price");
  if(missing.length)return {...unavailable("check_seller_shipping"),missing};
  const advertised={postcode,currency:"EUR",price:price/100,seller:data.seller.slice(0,140),
    availability:data.stock.slice(0,100),delivery:data.delivery.slice(0,240)};
  if(data.singlePurchase)advertised.purchase_mode="one_time";
  const shipping=data.charge==="GRATIS"?0:money(data.charge);
  const primary=data.delivery.trim();
  const amountText=primary.match(/^Entrega\s+(GRATIS|(?:\d{1,3}(?:\.\d{3})*|\d+),\d{2}\s*€)(?:\s|$)/i);
  const dateOnly=/^Entrega\s+(?:GRATIS|[\d.]+,\d{2}\s*€)\s+(?:el\s+)?(?:(?:lunes|martes|miércoles|jueves|viernes|sábado|domingo),?\s+)?\d{1,2}\s+de\s+(?:enero|febrero|marzo|abril|mayo|junio|julio|agosto|septiembre|octubre|noviembre|diciembre)\.?(?:\s+Ver detalles)?$/i;
  if(dateOnly.test(primary)&&euros(shipping)&&amountText&&amountText[1].replace(/\s/g,"")===data.charge.replace(/\s/g,"")
      && !pickup.test(primary)){
    advertised.shipping=shipping/100;
    advertised.subtotal=(price+shipping)/100;
  }
  return {...unavailable("listing_only"),advertised};
}

function amazonFields(root){
  const visible=n=>!!n?.getClientRects().length&&n.checkVisibility({opacityProperty:true,visibilityProperty:true});
  const one=(selector,container=root)=>{
    const els=Array.from(container.querySelectorAll(selector)).filter(visible);
    return els.length===1?els[0]:null;
  };
  const txt=n=>n?.innerText.trim()||"";
  const destination=txt(one("#contextualIngressPtLabel_deliveryShortLine"));
  const headers=[...root.querySelectorAll("#buyBoxAccordion .accordion-header")].filter(visible);
  let singlePurchase=false;
  if(root.querySelector("#buyBoxAccordion,.a-accordion-row-container,.accordion-header")){
    const active=headers.filter(n=>n.getAttribute("aria-expanded")==="true");
    const header=active[0];
    const panel=root.ownerDocument.getElementById(header?.getAttribute("aria-controls")||"");
    const row=header?.closest(".a-accordion-row-container");
    if(active.length!==1||!row||!visible(row)||!panel||!visible(panel)||!row.contains(panel)||
        !/^Compra única(?:\n|$)/i.test(txt(header))||row.querySelectorAll(".accordion-header").length!==1)
      return {destination,ambiguous:true};
    root=row;
    singlePurchase=true;
  }
  const primary=one("#mir-layout-DELIVERY_BLOCK-slot-PRIMARY_DELIVERY_MESSAGE_LARGE");
  const charge=primary && one("[data-csa-c-delivery-price]",primary);
  const price=one("#corePrice_feature_div .a-price:not(.a-text-price)");
  const prices=price?.querySelectorAll(".a-offscreen");
  const seller=txt(one("#offer-display-features")).match(/(?:^|\n)(?:Remitente\s*\/\s*Vendedor|Vendido por|Vendedor)\s*\n([^\n]+)/i);
  const quantity=one("select#quantity");
  const prompt=one("#selectQuantity .a-dropdown-prompt");
  return {price:prices?.length===1&&!price.closest("#subscriptionPrice,#sns-base-price")?prices[0].textContent:"",stock:txt(one("#availability")),
    seller:seller?.[1]?.trim()||"",destination,singlePurchase,
    quantity:quantity&&(!prompt||txt(prompt)===quantity.value)?quantity.value:"",
    delivery:txt(primary),charge:charge?.getAttribute("data-csa-c-delivery-price")?.trim()||""};
}

async function amazon(page,r,info){
  info.platform="amazon";
  info.title=(await page.locator("#productTitle").first().innerText()).trim();
  await page.locator("#nav-global-location-popover-link").click();
  await page.locator("#GLUXZipUpdateInput").fill(r.postcode);
  await page.locator("#GLUXZipUpdate input").first().click();
  await page.waitForTimeout(1300);
  await page.keyboard.press("Enter");
  await page.waitForTimeout(1800);
  await page.reload({waitUntil:"domcontentloaded"});
  const product=url=>new URL(url).pathname.match(/\/(?:dp|gp\/product)\/([A-Z0-9]{10})(?:\/|$)/)?.[1];
  if(!product(r.url)||product(page.url())!==product(r.url))return unavailable("different_product");
  info.title=(await page.locator("#productTitle").first().innerText()).trim().slice(0,320);
  const target=page.locator("#desktop_buybox");
  const box=await target.innerText();
  if(!box.includes(r.postcode))return unavailable("postcode_not_confirmed");
  if(/no puede enviarse|no se puede enviar|cannot be shipped/i.test(box))return blocked("no_delivery");
  const fields=await target.evaluate(amazonFields);
  if(fields.ambiguous)return unavailable("purchase_mode_unconfirmed");
  return advertisedOffer(fields,r.postcode);
}
async function quote(context,r){
  let origin=new URL(r.url).origin;
  const info={url:r.url,postcode:r.postcode,country:"ES",province:r.province,quantity:1};
  const page=await context.newPage();
  await page.route("**/*",route=>{
    const req=route.request();
    if(req.isNavigationRequest() && req.frame()===page.mainFrame() && new URL(req.url()).origin!==origin){
      const target=new URL(req.url());
      if(page.url()!=="about:blank" || target.protocol!=="https:" || target.port ||
         target.hostname.replace(/^www\./,"")!==new URL(origin).hostname.replace(/^www\./,""))return route.abort();
    }
    return permitted(req,origin)?route.continue():route.fallback();
  });
  try {
    const res=await page.goto(r.url,{waitUntil:"domcontentloaded"});
    const landed=new URL(page.url());
    if(landed.protocol!=="https:" || landed.port || landed.hostname.replace(/^www\./,"")!==new URL(origin).hostname.replace(/^www\./,""))
      return {...info,...unavailable("different_shop")};
    origin=landed.origin;
    if(!res?.ok())return {...info,...unavailable("product_http_"+res?.status())};
    await page.waitForTimeout(950);
    info.title=(await page.locator("h1").first().innerText({timeout:1300}).catch(()=>page.title())).trim().slice(0,320);
    info.description=(await page.locator('meta[name="description"]').first().getAttribute("content",{timeout:350}).catch(()=>"")||"").slice(0,500);
    let result=unavailable("unsupported_store");
    if(r.variant && !(/\/products\/[^/]+\/?$/.test(new URL(page.url()).pathname)&&await page.evaluate(()=>!!window.Shopify))) return {...info,...unavailable("variant_not_supported")};
    if(/(^|\.)amazon\.es$/.test(new URL(origin).hostname))result=await amazon(page,r,info);
    else if(await page.locator(hook("add-to-cart")).count())result=await wix(page,r,info);
    else if(await page.locator("form.cart").count())result=await woo(page,r,info);
    else if(/\/products\/[^/]+\/?$/.test(new URL(page.url()).pathname)&&await page.evaluate(()=>!!window.Shopify))
      result=await shopify(page,r,info);
    return {...info,...result};
  }catch(e){
    return {...info,...unavailable(/^cart_http_\d+$/.test(e.message)?e.message:"incomplete_cart")};
  }
}
module.exports={quote,amount,total,permitted,validCents,advertisedOffer,amazonFields};
