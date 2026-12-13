const {total,amount,permitted}=require("../quote.cjs");
const assert=require("node:assert/strict");
assert.equal(amount("€10.56"),1056);
assert.equal(amount("3,04 €"),304);
assert(Number.isNaN(amount("from 2.00")));
assert.equal(total(100,50,1,151,"Home").total,1.51);
for(const result of [total(100,50,1,150,"Home"),total(100,NaN,0,100,"Home"),total(100,0,0,100,"Store pickup")])
  assert.equal(result.state,"pending");
const origin="https://shop.example";
const allow=(path,method="POST")=>permitted({method:()=>method,url:()=>new URL(path,origin).href},origin);
assert(allow("/cart/add.js"));
assert(allow("/_api/cart-v2/v2/carts/current","PATCH"));
for(const path of ["/checkout","/wp-json/wc/store/v1/checkout","/pay","https://other.example/cart/add.js","/cart/add.js?checkout=1"])
  assert(!allow(path));
