// Load only in the isolated end-to-end test process. Chrome executes the page
// normally, with the three reserved test responses served inside Playwright.
const { chromium } = require("playwright-core");
const launch = chromium.launch.bind(chromium);
const html = `<!doctype html><meta charset="utf-8"><title>Catálogo</title>
<h1>Catálogo público</h1>
<button onclick="this.textContent='Modo activo '+(window.n=(window.n||0)+1)">Activar modo</button>
<button onclick="this.textContent='Catálogo ampliado '+(window.m=(window.m||0)+1)">Mostrar catálogo nuevo</button>
<button onclick="this.textContent='Solicitudes '+(window.k=(window.k||0)+1)">Solicitar lista</button>
<button onclick="this.textContent='Lista recibida'">Confirmar lista</button>
<div aria-label="Editor" contenteditable="true">Sal</div>
<ul aria-label="Continentes"><li>Asia</li><li hidden>Europa</li></ul>
<form action="/results" method="get" toolname="buscar" tooldescription="Buscar en el catálogo">
<label>Tema<input name="topic" type="search" required toolparamdescription="Tema a buscar"></label>
<button>Consultar</button></form>
<input aria-label="Adjunto" type="file">
<label>Abierto<input type="checkbox" name="active"></label>
<button onclick="fetch('/probe').then(r=>document.querySelector('output').textContent='HTTP '+r.status)">Probar red</button>
<a href="/data.csv" download>Datos</a>
<output></output><button onclick="this.textContent=confirm('Confirm test')?'Confirmed':'Dismissed'">Prompt</button>
<script>
console.warn("Aviso de prueba")
function tool(name,ro){
return {name,description:"Consulta de ejemplo",inputSchema:{type:"object",properties:{topic:{type:"string"}},required:["topic"]},annotations:{readOnlyHint:ro},execute:async({topic})=>{
document.querySelector("output").textContent=topic
return {content:[{type:"text",text:topic}]}
}}}
document.modelContext.registerTool(tool("lookup",true))
document.modelContext.registerTool(tool("manual",false))
</script>`;
chromium.launch = async (options) => {
  const browser = await launch(options),
    newContext = browser.newContext.bind(browser);
  browser.newContext = async (opts) => {
    const ctx = await newContext(opts),
      newPage = ctx.newPage.bind(ctx);
    ctx.newPage = async () => {
      const p = await newPage();
      await p.route("https://catalog.example.org/**", (route) => {
        const u = new URL(route.request().url());
        if (u.pathname === "/probe") return route.fallback();
        if (u.pathname === "/data.csv")
          return route.fulfill({ contentType: "text/csv", body: "x,y\n1,2\n" });
        return route.fulfill({
          contentType: "text/html; charset=utf-8",
          body: u.pathname === "/" ? html : "Resultados",
        });
      });
      return p;
    };
    return ctx;
  };
  return browser;
};
