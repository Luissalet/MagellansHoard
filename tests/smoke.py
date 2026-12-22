"""Exercise the compiled app and native MCP with temporary settings and no live user data."""
import asyncio
from urllib.parse import quote
import json
import os
from pathlib import Path
import socket
import subprocess
import tempfile
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import httpx
from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client
from playwright.sync_api import sync_playwright, expect


BODY = "Atlas de prueba.\n" + "🧭 Índice de rutas. " * 180 + "La cartografía abisal mide profundidades."


ROUTE=[dict(op="click",role="button",name="Activar modo",expect="Modo activo 1"),
       dict(op="click",role="button",name="Mostrar catálogo anterior",expect="Catálogo ampliado 1"),
       dict(op="checkpoint",value="Completa el paso",expect="Lista recibida"),
       dict(op="wait",value="Modo activo 1")]


class Source(BaseHTTPRequestHandler):
    def answer(self, data):
        self.send_response(200)
        self.send_header("Content-Type","application/json")
        self.end_headers()
        self.wfile.write(json.dumps(data).encode())

    def do_GET(self):
        self.answer({"results":[{"url":"https://example.org/map","title":"Cartografía de los océanos",
                                 "content":"Atlas ilustrado y rutas de navegación.", "engine":"demo"}]})

    def do_POST(self):
        body=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        if self.path=="/api/link/chat":
            prompt=body["messages"][0]["content"]
            if "Elige el siguiente control" in prompt:
                req=json.loads(body["messages"][1]["content"])
                key=next(i["id"] for i in req["controls"] if i["name"]=="Activar modo")
                if req["goal"]=="inexistente":key=999
                if req["goal"]=="imagen":assert body["images"] and body["capability"]=="vision"
                self.answer({"ok":True,"model":"test","json":{"id":key,"action":"click","reason":"Activa el modo indicado."}})
            elif "plan de búsquedas" in prompt:
                self.answer({"ok":True,"model":"test","json":{"title":"Medir profundidades","queries":["cartografía abisal","profundidades"],"schema":[{"name":"Medición","type":"text"}],"languages":["es-ES","en"],"channels":["web"]}})
            elif "Extrae datos" in prompt:
                req=json.loads(body["messages"][1]["content"])
                if any("Precio 20 EUR" in q["text"] for q in req["excerpts"]):
                    idx=next(q["id"] for q in req["excerpts"] if "Precio 20 EUR" in q["text"])
                    self.answer({"ok":True,"model":"test","json":{"cells":[{"field":1,"id":idx,"literal":"20 EUR","quote":"Precio 20 EUR"}]}})
                    return
                idx=next(q["id"] for q in req["excerpts"] if "cartografía abisal mide profundidades" in q["text"])
                self.answer({"ok":True,"model":"test","json":{"cells":[{"field":1,"id":idx,"literal":"profundidades","quote":"cartografía abisal mide profundidades"}]}})
            elif body["capability"]=="vision":
                assert body["images"]
                self.answer({"ok":True,"model":"test","json":{"status":"insufficient","explanation":"No hay gráfico."}})
            else:
                self.answer({"ok":True,"model":"test","json":{"status":"single","explanation":"Medición documentada.","citations":[{"id":1,"quote":"cartografía abisal mide profundidades"}]}})
            return
        assert self.path=="/api/web/fetch" and body["profile"]=="public"
        if "/delayed/" in body["url"]:
            time.sleep(1.4)
            try:self.answer({"ok":True,"status":200,"final_url":body["url"],"extract":{"title":"Demora","text":BODY}})
            except (BrokenPipeError,ConnectionResetError,ConnectionAbortedError): pass
            return
        if body["url"].endswith("/release"):
            extra="Distribución "+body["url"].split("/")[2]
            text=extra+"\n"+" ".join(f"palabra{n}" for n in range(160))+"\nPrecio 20 EUR\n"+extra
            self.answer({"ok":True,"status":200,"final_url":body["url"],"tier":body["tier"],"extract":{"title":extra,"text":text}})
            return
        links='<a href="/docs/start">Documentación</a>' if body["url"].endswith("/map") else '<a href="/docs/detail">Océanos</a>'
        self.answer({"ok":True,"status":200,"final_url":body["url"],"tier":body["tier"],"text":links,
                     "extract":{"title":"Cartografía de los océanos","text":BODY}})


async def tools(binary,env):
    params=StdioServerParameters(command=str(binary), args=["mcp"], env=env)
    async with stdio_client(params) as (read,write):
        async with ClientSession(read,write) as session:
            await session.initialize()
            assert "magellan_browser" in [t.name for t in (await session.list_tools()).tools]
            async def invoke(name, **args):
                result=await session.call_tool("magellan_"+name,args)
                assert not result.isError,result.content[0].text[:200]
                return result.structuredContent
            job=await invoke("case",op="start",queries=["cartografía abisal","unknown"],scope="demo",budget=2)
            for _ in range(60):
                row=await invoke("case",op="get",id=job["id"],scope="demo")
                if row["status"]!="running":break
                await asyncio.sleep(.2)
            assert row["status"]=="partial" and row["sources"][0]["snapshot"] and len(row["searches"])==3,(row["status"],row.get("searches"),row.get("issues"))
            check=await invoke("analyze",op="contrast",scope="demo",id=job["id"],query="cartografía abisal")
            assert check["result"]["status"]=="single"
            assert (await invoke("analyze",op="list",scope="demo",id=job["id"]))["items"][0]["revision"]==check["revision"]
            plan=(await invoke("plan",query="¿Qué mide la cartografía?"))["plan"]
            assert plan["queries"] and plan["schema"]
            typed=await invoke("analyze",op="extract",scope="demo",id=job["id"],index=0,schema=plan["schema"])
            cell=typed["result"]["cells"][0]
            assert cell["value"]=="profundidades"
            evidence=await invoke("evidence",ref=cell["ref"])
            assert evidence["quote"]==cell["citation"]["text"]
            timed=await invoke("case",op="start",scope="timed",urls=["https://example.org/delayed/one","https://example.org/fast","https://example.org/last"],budget=2,time_budget_s=1)
            async def checkpoint():
                for _ in range(60):
                    state=await invoke("case",op="brief",scope="timed",id=timed["id"])
                    if state["status"]!="running":return state
                    await asyncio.sleep(.2)
                raise AssertionError("case did not stop")
            part=await checkpoint()
            assert part["read"]==1 and part["pending"]==2 and part["stop_reason"]=="time_budget",part
            await invoke("case",op="resume",scope="timed",id=timed["id"],version=1,time_budget_s=15)
            part=await checkpoint()
            assert part["read"]==2 and part["stop_reason"]=="budget",part
            await invoke("case",op="extend",scope="timed",id=timed["id"],version=1,budget=3)
            part=await checkpoint()
            assert part["read"]==3 and part["timing"]["runs"]==3 and part["pending"]==0 and part["version"]==1
            survey=await invoke("case",op="start",scope="sources",urls=[f"https://diario{i}.org/release" for i in range(5)],fields=["Precio","Entrega"])
            for _ in range(60):
                edition=await invoke("case",op="get",id=survey["id"],scope="sources")
                if edition["status"]!="running":break
                await asyncio.sleep(.2)
            compare=dict(op="matrix",id=survey["id"],scope="sources",version=1,query="Precio y envío",indices=[1,0],schema=[dict(name="Precio",type="text"),dict(name="Envío",type="text")])
            first=await invoke("analyze",**compare)
            assert first["result"]["pending"]==1
            matrix=await invoke("analyze",**compare)
            assert matrix["revision"]==first["revision"] and matrix["result"]["missing"]==2
            assert not matrix["result"].get("pending")
            for row,i in zip(matrix["result"]["rows"],[1,0],strict=True):
                field,missing=row["cells"]
                assert field["citation"]["source"]==row["index"]==i and missing["value"] is None
                assert (await invoke("evidence",ref=field["ref"]))["quote"]=="Precio 20 EUR"
            report=await invoke("case",op="report",id=survey["id"],scope="sources",version=1)
            restricted=await invoke("case",op="report",id=survey["id"],scope="sources",context_chars=5)
            assert restricted["context"]["omitted"]==1 and not restricted["rows"][0]["citations"]
            concise=await invoke("research",queries=["cartografía abisal","otro planeta"],limit=1,context_chars=480)
            assert concise["context"]["selected"]==1 and concise["context"]["used_chars"]<=480
            assert not concise["pages"][0]["text"] and not concise["hits"][0]["snippet"]
            price,missing=report["rows"]
            assert price["group_count"]==1 and price["citations"][0]["also"]==[1,2,3,4],report
            assert missing["status"]=="missing" and not missing["citations"]
            assert (await invoke("evidence",ref=price["citations"][0]["ref"]))["quote"]=="Precio 20 EUR"
            print("Case vs grouped report (UTF-8)",*[len(json.dumps(v,ensure_ascii=False,separators=(",",":")).encode()) for v in (edition,report)])
            merged=await invoke("search",query="océanos",languages=["es-ES","en"],prefer=["example.org"])
            assert merged["hits"][0]["preferred"] and len(merged["hits"][0]["routes"])==2
            root="https://example.org/map"
            index=await invoke("map",url=root,query="océanos",depth=1,budget=2,limit=1)
            assert index["links"][0]["via"]==1 and index["more"] and index["total"]==2
            window=await invoke("map",url=root,offset=1,revision=index["revision"])
            assert window["links"][0]["via"]==0 and not window["more"]
            fresh=await invoke("map",op="refresh",url=root,revision=index["revision"])
            assert fresh["changes"]["not_seen"]["count"]==0
            rec=await invoke("recipe",op="save",title="Map",url="https://example.org",steps=[dict(op="wait",value="Learn more")])
            assert (await invoke("recipe",op="list"))["items"][0]["id"]==rec["id"]
            if os.getenv("MAGELLAN_LIVE_BROWSER"):
                site=await invoke("browser",op="open",url="https://catalog.example.org/")
                sid=site["session"]
                try:
                    vp=await invoke("browser",op="viewport",session=sid,x=390,y=844)
                    assert vp["viewport"]["width"]==390
                    assert (await invoke("browser",op="profile",session=sid,value="start"))["profiling"]["state"]=="sampling"
                    await invoke("browser",op="trace",session=sid,value="start")
                    await invoke("browser",op="reload",session=sid)
                    diag=await invoke("browser",op="diagnose",session=sid)
                    assert diag["diagnostics"]["vitals"]["FCP"]["value"]>=0
                    assert any("elapsed_ms" in x for x in diag["diagnostics"]["trace"])
                    cpu=await session.call_tool("magellan_browser",dict(op="profile",session=sid,value="stop"))
                    assert cpu.structuredContent["cpu"]["samples"]>0 and cpu.content[1].resource.mimeType=="application/json"
                    await invoke("browser",op="trace",session=sid,value="clear")
                    await invoke("browser",op="record",session=sid)
                    await invoke("browser",op="accessibility",session=sid)
                    code=(await invoke("browser",op="share_view",session=sid))["code"]
                    view=await session.call_tool("magellan_browser",dict(op="live",session=code))
                    assert not view.isError and view.content[1].type=="image" and "session" not in view.structuredContent
                    assert (await invoke("browser",op="live",session=code,index=2))["unchanged"]
                    for op in ("close","handoff","record","share_view","observe","replay","erase"):
                        assert (await session.call_tool("magellan_browser",dict(op=op,session=code))).isError
                    armed=await invoke("browser",op="dialog",session=sid,expect="Confirm test")
                    button=next(i for i in armed["items"] if i["name"]=="Prompt")
                    click=await invoke("browser",op="click",ref=button["ref"],session=sid)
                    assert "Confirmed" in click["text"]
                    tree=await invoke("browser",op="accessibility",session=sid)
                    assert "Catálogo público" in tree["accessibility"]
                    assert (await invoke("browser",op="live",session=code))["sample"]["index"]==5
                    diff=await invoke("browser",op="diff",session=sid,index=2,offset=5)
                    assert diff["tree_changed"] and any("Confirmed" in line for line in diff["tree_added"]) and any("Prompt" in line for line in diff["tree_removed"])
                    await invoke("browser",op="viewport",session=sid,x=1280,y=840)
                    await invoke("browser",op="accessibility",session=sid)
                    resized=await invoke("browser",op="diff",session=sid,index=2,offset=7)
                    assert resized["pixel_comparison"]=="different_dimensions" and "changed_pixels" not in resized and "image" not in resized
                    assert resized["tree_changed"] and any("Confirmed" in line for line in resized["tree_added"])
                    await invoke("browser",op="viewport",session=sid,x=390,y=844)
                    await invoke("browser",op="pause_recording",session=sid)
                    assert (await session.call_tool("magellan_browser",dict(op="live",session=code))).isError
                    await invoke("browser",op="erase",session=sid)
                    d=await invoke("browser",op="tools",session=sid)
                    ref=next(x["ref"] for x in d["site_tools"]["items"] if x["name"]=="lookup")
                    result=await invoke("browser",op="invoke",session=sid,ref=ref,revision=d["revision"],input={"topic":"Atlas"})
                    assert result["invocation"]["output"]["content"][0]["text"]=="Atlas"
                    file=next(i for i in result["items"] if i["role"]=="file")
                    attached=await invoke("browser",op="attach",session=sid,ref=file["ref"],value="one,two",title="demo.csv",revision=result["revision"])
                    link=next(i for i in attached["items"] if i.get("name")=="Datos")
                    got=await session.call_tool("magellan_browser",dict(op="download",ref=link["ref"],session=sid,revision=attached["revision"]))
                    assert not got.isError and got.content[1].type=="resource" and got.content[1].resource.mimeType=="text/csv"
                    assert "base64" not in got.structuredContent["file"]
                    async def action(op,**args):
                        return await invoke("browser",op=op,session=sid,**args)
                    async def group(op,**args):
                        return await invoke("workspace",op=op,session=sid,scope="test-workspace",title="Datos",**args)
                    def ref(view,name):
                        return next(i["ref"] for i in view["items"] if i["name"]==name)
                    assert (await session.call_tool("magellan_browser",dict(op="guide",query="inexistente",session=sid))).isError
                    guide=await action("guide",query="imagen",target="vision")
                    pick=guide["suggestion"]
                    assert "image" not in guide and pick["name"]=="Activar modo" and "Modo activo 1" not in guide["text"]
                    args=dict(op="apply",session=sid,value=pick["action"],ref=pick["ref"],revision=pick["revision"],expect="Modo activo 1")
                    result=await invoke("browser",**args)
                    assert result["applied"]["status"]=="verified" and "Modo activo 1" in result["text"]
                    assert (await session.call_tool("magellan_browser",args)).isError
                    found=await action("find",query="Cat[aá]logo",value="regex")
                    assert found["found"]["total"]>0 and "search_tree" not in found
                    loc=await action("locator",ref=ref(found,"Tema"))
                    assert loc["locator"]["unique"] and loc["locator"]["name"]=="Tema"
                    view=await action("observe",image=True)
                    crop=await session.call_tool("magellan_browser",dict(op="screenshot",session=sid,revision=view["revision"],region=[10,20,280,180]))
                    assert not crop.isError and crop.content[1].resource.mimeType=="image/jpeg"
                    view=await action("observe")
                    result=await action("fill_form",steps=[dict(op="fill",ref=ref(view,"Editor"),value="Ocean"),dict(op="fill",ref=ref(view,"Tema"),value="archivos"),dict(op="check",ref=ref(view,"Abierto"),value="true")])
                    assert result["verified"]
                    check=await action("assert",ref=ref(result,"Tema"),value="value",expect="archivos")
                    assert check["verified"]
                    check=await action("assert",ref=ref(check,"Tema"),value="checked",expect="false")
                    assert not check["verified"]
                    check=await action("assert",ref=ref(check,"Continentes"),value="list",expect="Asia")
                    assert check["verified"]
                    assert (await action("storage",value="save"))["storage"]["saved"]
                    await action("tab",url="https://catalog.example.org/results")
                    preview=await group("preview")
                    assert len(preview["tabs"])==2 and preview["tabs"][0]["width"]==390
                    saved=await group("save",revision=preview["revision"])
                    restored=await group("restore",id=saved["id"])
                    try:
                        assert [tab["state"] for tab in restored["restored"]]==["changed","matched"],restored["restored"]
                        assert restored["url"].endswith("/results")
                        assert len(restored["tabs"])==2
                    finally:await invoke("browser",op="close",session=restored["session"])
                    await group("delete",id=saved["id"])
                    await action("switch",value="1")
                    v=await action("network",value="mock",url="https://catalog.example.org/probe",index=503,input={"message":"fixture"})
                    result=await action("click",ref=ref(v,"Probar red"),expect="HTTP 503")
                    assert result["verified"] and result["network"]["rules"][0]["hits"]==1
                    await action("network",value="clear")
                    assert (await action("network",value="offline"))["network"]["offline"]
                    assert (await action("network",value="online"))["testing"]
                    for name,args in [("browser",{"op":"capture"}),("workspace",{"op":"preview","title":"test"})]:
                        result=await session.call_tool("magellan_"+name,dict(session=sid,**args))
                        assert result.isError
                finally:await invoke("browser",op="close",session=sid)
                async def play(plan):
                    test=await invoke("recipe",op="save",scope="routes",url="https://catalog.example.org/",title="Journey",steps=plan)
                    key=dict(id=test["id"],scope="routes")
                    v=await invoke("recipe",op="run",**key)
                    sid=v["session"]
                    key["session"]=sid
                    try:
                        if plan==ROUTE:
                            assert v["stopped_at"]==1 and v["recovery"]["mode"]=="replace",v
                            args=dict(op="resume",ref=ref(v,"Mostrar catálogo nuevo"),revision=v["revision"],value="replace",**key)
                            v=await invoke("recipe",**args)
                            assert v["stopped_at"]==2 and v["recovery"]["mode"]=="verify"
                            assert (await session.call_tool("magellan_recipe",args)).isError
                        else:
                            assert v["stopped_at"]==0 and v["recovery"]["attempted"]
                            assert v["recovery"]["mode"]=="verify" and "Solicitudes 1" in v["text"]
                        old=v["revision"]
                        assert (await session.call_tool("magellan_recipe",dict(op="resume",revision=old,value="verify",**key))).isError
                        await invoke("browser",session=sid,op="click",ref=ref(v,"Confirmar lista"))
                        v=await invoke("recipe",op="inspect",**key)
                        v=await invoke("recipe",op="resume",revision=v["revision"],value="verify",**key)
                        assert len(v["steps"])==len(plan)
                        if plan==ROUTE:
                            assert "Modo activo 1" in v["text"] and "Catálogo ampliado 1" in v["text"]
                            assert v["revised_steps"][1]["name"]=="Mostrar catálogo nuevo"
                        else:assert "Solicitudes 1" in v["text"] and "Solicitudes 2" not in v["text"]
                    finally:await invoke("browser",op="close",session=sid)
                await play(ROUTE)
                await play([dict(op="click",role="button",name="Solicitar lista",expect="Lista recibida")])
                res=await invoke("recipe",op="run",id=rec["id"])
                assert res["steps"] and res["steps"][0]["state"]=="verified",res.get("reason")
                await invoke("browser",op="close",session=res["session"])
                result=await session.call_tool("magellan_browser",{"op":"open","url":"https://example.org","image":True})
                assert not result.isError and result.content[1].type=="image",result.content[0].text[:200]
                sid=result.structuredContent["session"]
                try:
                    ref=result.structuredContent["items"][0]["ref"]
                    visit=await session.call_tool("magellan_browser",{"op":"click","session":sid,"ref":ref})
                    assert not visit.isError and visit.structuredContent["url"]!=result.structuredContent["url"]
                    stale=await session.call_tool("magellan_browser",{"op":"click","session":sid,"ref":ref})
                    assert stale.isError
                finally:
                    await session.call_tool("magellan_browser",{"op":"close","session":sid})
            for name,args in [("search",{"query":"maps"}),("research",{"queries":["maps","cartografia abisal"]}),
                              ("read",{"url":"https://example.org/map"}),("library",{"action":"list","scope":"demo"}),
                              ("status",{})]:
                r=await session.call_tool("magellan_"+name,args)
                assert not r.isError, r.content
                if name=="research":
                    page = r.structuredContent["pages"][0]
                    passage = page["passages"][0]
                    assert passage["query_index"] == 2 and passage["start"] > 2400
                    assert "abisal" in passage["text"] == BODY[passage["start"]:passage["end"]]
                    assert "abisal" not in page["text"]
                    focused = await session.call_tool("magellan_read", {"url":page["url"], "query":"cartografia abisal"})
                    assert focused.structuredContent["passages"][0]["text"] == passage["text"]
                    assert not focused.structuredContent["text"]
                if name=="read":
                    import hashlib
                    assert page["text_sha256"] == r.structuredContent["text_sha256"] == hashlib.sha256(BODY.encode()).hexdigest()
                if name=="library": assert r.structuredContent["items"][0]["minutes"]==60


def check():
    binary=Path(__file__).resolve().parents[1]/("magellan.exe" if os.name=="nt" else "magellan")
    with tempfile.TemporaryDirectory() as tmp, ThreadingHTTPServer(("127.0.0.1",0),Source) as mock:
        threading.Thread(target=mock.serve_forever,daemon=True).start()
        endpoint=f"http://127.0.0.1:{mock.server_port}"
        with socket.socket() as sock:
            sock.bind(("127.0.0.1",0))
            port=sock.getsockname()[1]
        settings={"port":port,"hub":endpoint,"searx":endpoint}
        if os.getenv("MAGELLAN_TEST_SSH"):
            settings["ssh"]=os.environ["MAGELLAN_TEST_SSH"]
        Path(tmp,"settings.json").write_text(json.dumps(settings))
        env=dict(os.environ,MAGELLAN_DATA_DIR=tmp,MAGELLAN_TEST_HEADLESS="1")
        if os.getenv("MAGELLAN_LIVE_BROWSER"):
            env["NODE_OPTIONS"]='--require "'+Path(__file__).with_name("site-fixture.cjs").resolve().as_posix()+'"'
        url=f"http://127.0.0.1:{port}"
        proc=subprocess.Popen([str(binary),"serve"],env=env)
        try:
            for _ in range(50):
                try:
                    if httpx.get(url+"/api/health").status_code==200: break
                except httpx.HTTPError: time.sleep(.1)
            if settings.get("ssh"):
                for src in ("web","web","papers","code"):
                    v=httpx.post(url+"/api/ui/call",json={"name":"magellan_search","arguments":{"source":src,"query":"cartography"}},headers={"Origin":url},timeout=22)
                    print(src,v.elapsed.total_seconds(),len(v.json()["hits"]),v.json()["errors"],v.json()["cached"])
                return
            with sync_playwright() as pw:
                browser=pw.chromium.launch(channel=os.getenv("MAGELLAN_BROWSER","chrome"))
                for width in (1440,390):
                    p=browser.new_page(viewport={"width":width,"height":920},color_scheme="light")
                    errors=[]
                    p.on("pageerror",lambda e: errors.append(str(e)))
                    def shot(name):
                        assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
                        if os.getenv("MAGELLAN_SHOTS"):
                            p.screenshot(path=str(Path(os.environ["MAGELLAN_SHOTS"])/f"{name}-{width}.png"))
                    p.goto(url+"/?scope=demo")
                    p.get_by_role("heading",name="¿Qué quieres investigar?").wait_for()
                    p.evaluate("document.fonts.ready")
                    shot("home")
                    p.get_by_role("button",name="Expedientes",exact=True).click()
                    p.locator("summary",has_text="Planificar con el modelo").click()
                    p.get_by_label("Pregunta de investigación").fill("¿Qué mide la cartografía abisal?")
                    p.get_by_role("button",name="Proponer plan").click()
                    p.get_by_role("button",name="Usar plan en el formulario").click()
                    expect(p.locator(".invest textarea[name=queries]")).to_have_value("cartografía abisal\nprofundidades")
                    expect(p.get_by_label("Campo 1",exact=True)).to_have_value("Medición")
                    shot("planner")
                    p.goto(url+f"/?scope=timed{width}")
                    p.get_by_role("button",name="Expedientes",exact=True).click()
                    p.locator(".invest textarea[name=urls]").fill("https://example.org/delayed/one\nhttps://example.org/fast\nhttps://example.org/last")
                    p.get_by_label("Máximo de páginas",exact=True).fill("2")
                    p.get_by_label("Segundos por ejecución",exact=True).fill("1")
                    p.get_by_role("button",name="Iniciar investigación").click()
                    expect(p.get_by_text("Se agotó el tiempo",exact=False)).to_be_visible(timeout=12000)
                    expect(p.locator(".caseClock")).to_contain_text("2 en cola")
                    p.get_by_label("Segundos por ejecución",exact=True).fill("15")
                    p.get_by_role("button",name="Continuar",exact=True).click()
                    expect(p.get_by_label("Nuevo máximo de páginas")).to_have_value("3",timeout=12000)
                    shot("budget")
                    p.get_by_role("button",name="Ampliar y continuar").click()
                    expect(p.locator(".caseClock")).to_contain_text("0 en cola")
                    expect(p.locator(".caseClock")).to_contain_text("3 ejecuciones")
                    p.goto(url+f"/?scope=matrix{width}")
                    p.get_by_role("button",name="Expedientes",exact=True).click()
                    p.locator(".invest textarea[name=urls]").fill("https://diario1.org/release\nhttps://diario2.org/release")
                    p.locator(".invest input[name=fields]").fill("Precio, Envío")
                    p.get_by_role("button",name="Iniciar investigación").click()
                    p.locator("summary",has_text="Extraer datos con citas").click()
                    p.get_by_label("Comparar varias fuentes").check()
                    p.get_by_label("Objeto y condiciones").fill("Precio entregado")
                    p.get_by_role("button",name="Comparar campos").click()
                    expect(p.locator(".comparison tbody tr")).to_have_count(2)
                    expect(p.locator(".comparison")).to_contain_text("Sin confirmar")
                    p.locator(".comparison").scroll_into_view_if_needed()
                    assert p.locator(".comparison").evaluate("el=>el.scrollWidth<=el.clientWidth")
                    expect(p.get_by_role("button",name="Repetir",exact=True)).to_have_count(0)
                    shot("comparison")
                    p.locator(".comparison button").last.click()
                    expect(p.locator(".edition mark")).to_have_text("Precio 20 EUR")
                    p.get_by_role("button",name="Cerrar lectura").click()
                    with p.expect_download() as save:
                        p.get_by_role("button",name="Descargar CSV con citas").click()
                    data=save.value.path().read_text(encoding="utf-8-sig")
                    assert data.count("hoard://magellan/evidence/")==2 and data.count("missing")==2
                    p.goto(url+"/?scope=demo")
                    p.get_by_role("button",name="Contrastar",exact=True).click()
                    p.get_by_label("Consulta",exact=True).fill("cartografia abisal")
                    p.get_by_label("Contexto de lectura").select_option("960")
                    p.get_by_role("button",name="Investigar",exact=True).click()
                    expect(p.locator(".contextBreakdown")).to_contain_text("de 960 caracteres")
                    p.get_by_role("button",name="Abrir lectura guardada").click()
                    expect(p.locator(".story")).to_contain_text("cartografía abisal")
                    expect(p.locator(".passage blockquote")).to_contain_text("mide profundidades")
                    shot("passage")
                    p.locator("summary",has_text="Mapa del sitio").click()
                    expect(p.locator(".mapPanel .mapLink")).to_have_count(1)
                    p.get_by_label("Priorizar enlaces").fill("océanos")
                    p.get_by_role("button",name="Trazar mapa").click()
                    expect(p.locator(".mapPanel .mapLink")).to_have_count(2)
                    p.get_by_role("button",name="Comparar con la web").click()
                    expect(p.locator(".mapPanel")).to_contain_text("0 enlaces nuevos")
                    p.get_by_label("Seleccionar https://example.org/docs/detail").check()
                    p.locator(".mapPanel").scroll_into_view_if_needed()
                    shot("map")
                    p.get_by_role("button",name="Preparar expediente (1/30)").click()
                    expect(p.locator(".invest textarea[name=urls]")).to_have_value("https://example.org/docs/detail")
                    p.goto(url+"/?scope=demo")
                    p.get_by_role("button",name="Contrastar",exact=True).click()
                    p.get_by_label("Consulta",exact=True).fill("cartografia abisal")
                    p.get_by_role("button",name="Investigar",exact=True).click()
                    expect(p.locator(".passage blockquote")).to_contain_text("mide profundidades")
                    p.get_by_label("Buscar en la lectura").fill("cartografía abisal")
                    p.get_by_role("button",name="Localizar").click()
                    expect(p.locator(".passage strong")).to_have_text("cartografía abisal")
                    p.get_by_role("button",name="Guardar en expediente").click()
                    expect(p.locator(".invest textarea[name=urls]")).to_have_value("https://example.org/map")
                    p.locator(".invest input[name=fields]").fill("Índice, Inexistente")
                    shot("new")
                    p.get_by_role("button", name="Iniciar investigación").click()
                    expect(p.locator(".matrix")).to_contain_text("Sin confirmar")
                    p.get_by_role("button",name="Ver contexto").first.click()
                    expect(p.locator(".edition")).to_contain_text("mide profundidades")
                    p.get_by_role("button",name="Cerrar lectura").click()
                    p.get_by_role("button",name="Contrastar citas").click()
                    expect(p.locator(".analysis")).to_contain_text("Medición documentada")
                    p.locator(".analysis button",has_text="Ver contexto").click()
                    expect(p.locator(".edition")).to_contain_text("mide profundidades")
                    p.get_by_role("button",name="Cerrar lectura").click()
                    p.locator("summary",has_text="Extraer datos con citas").click()
                    p.get_by_role("button",name="Extraer campos",exact=True).click()
                    expect(p.locator(".analysis .matrix")).to_contain_text("Sin confirmar")
                    p.locator(".analysis .matrix button").first.click()
                    expect(p.locator(".edition mark")).to_contain_text("mide profundidades")
                    p.get_by_role("button",name="Cerrar lectura").click()
                    shot("typed")
                    p.evaluate("window.scrollTo(0,0)")
                    shot("case")
                    p.get_by_label("Citas del informe").select_option("2400")
                    for label in ("Markdown","JSON"):
                        with p.expect_download() as save:
                            p.get_by_role("button",name="Informe "+label,exact=True).click()
                        data=save.value.path().read_text(encoding="utf-8")
                        assert "hoard://magellan/evidence/" in data and "Inexistente" in data
                        if label=="JSON":assert json.loads(data)["version"]==1 and json.loads(data)["context"]["limit_chars"]==2400
                    p.get_by_role("button",name="Preparar entrega").first.click()
                    p.get_by_role("button",name="Ver entrega").click()
                    expect(p.locator(".invest pre")).to_contain_text("SHA-256")
                    ref=json.loads(p.locator(".invest pre").inner_text())["arguments"]["ref"]
                    p.get_by_role("button",name="Nueva edición").click()
                    expect(p.get_by_label("Edición",exact=True)).to_have_value("2")
                    p.goto(url+"/?evidence="+quote(ref,safe=""))
                    expect(p.locator(".edition mark")).to_contain_text("mide profundidades")
                    assert "scope=demo" in p.url
                    p.get_by_role("button",name="Cerrar lectura").click()
                    expect(p.get_by_label("Edición",exact=True)).to_have_value("1")
                    p.get_by_role("button",name="Ver contexto").first.click()
                    expect(p.locator(".edition")).to_contain_text("mide profundidades")
                    p.get_by_role("button",name="Cerrar lectura").click()
                    p.goto(url+"/?scope=demo")
                    p.get_by_label("Consulta",exact=True).fill("atlas")
                    p.get_by_role("button",name="Buscar",exact=True).click()
                    p.get_by_text("Cartografía de los océanos",exact=True).first.click()
                    expect(p.get_by_text("Página leída",exact=True).first).to_be_visible()
                    if os.getenv("MAGELLAN_LIVE_BROWSER"):
                        p.get_by_role("button",name="Navegar",exact=True).click()
                        expect(p.locator("dialog img")).to_be_visible(timeout=30000)
                        p.get_by_role("button",name="Numerar controles").click()
                        expect(p.get_by_role("button",name="Numerar controles")).to_have_attribute("aria-pressed","true")
                        p.locator("summary",has_text="Dirección").click()
                        assert p.locator(".voyage").evaluate("el=>el.scrollWidth<=el.clientWidth")
                        shot("live")
                        with p.expect_download() as downloading:
                            p.get_by_role("button",name="Descargar PDF").click()
                        assert downloading.value.path().read_bytes().startswith(b"%PDF")
                        p.locator("summary",has_text="Dirección").click()
                        p.locator("summary",has_text="Historial visual").click()
                        p.get_by_role("button",name="Iniciar historial").click()
                        p.get_by_role("button",name="Compartir vista",exact=True).click()
                        code=p.locator(".trail").get_by_label("Código de observación").input_value()
                        guest=browser.new_page(viewport={"width":width,"height":920})
                        guest.goto(url+"/?scope=follow")
                        guest.get_by_role("button",name="Expedientes",exact=True).click()
                        guest.locator("summary",has_text="Seguir una sesión").click()
                        guest.get_by_label("Código de observación").fill(code)
                        guest.get_by_role("button",name="Seguir pasos").click()
                        expect(guest.locator(".viewFeed")).to_contain_text("Paso 1")
                        p.get_by_role("button",name="Observar",exact=True).click()
                        expect(guest.locator(".viewFeed")).to_contain_text("Paso 2")
                        assert guest.locator(".viewFeed img").evaluate("img=>img.naturalWidth>0")
                        p.get_by_role("button",name="Pausar historial").click()
                        expect(guest.locator(".viewFeed")).to_have_count(0)
                        guest.close()
                        p.get_by_role("button",name="Ver diferencias").click()
                        expect(p.locator(".trail figcaption")).to_contain_text("píxeles")
                        shot("history")
                        p.get_by_role("button",name="Borrar historial").click()
                        expect(p.locator(".trail figure")).to_have_count(0)
                        p.locator("summary",has_text="Historial visual").click()
                        p.get_by_role("button",name="Grabar recorrido").click()
                        p.get_by_role("button",name="Bajar").click()
                        p.get_by_placeholder("Nombre del recorrido").fill("Scroll")
                        p.get_by_role("button",name="Guardar recorrido").click()
                        expect(p.locator(".recorder")).to_have_count(0)
                        p.get_by_role("button",name="Cerrar navegación").click()
                    if width==1440:
                        p.get_by_role("button",name="Guardar",exact=True).click()
                        p.get_by_label("Frecuencia").select_option("60")
                    expect(p.get_by_label("Frecuencia")).to_have_value("60")
                    shot("reading")
                    p.get_by_role("button",name="Vigilancia").click()
                    expect(p.get_by_text("Cartografía de los océanos",exact=True).first).to_be_visible()
                    if width==1440 and os.getenv("MAGELLAN_LIVE_BROWSER"):
                        p.get_by_role("button",name="Expedientes",exact=True).click()
                        p.get_by_text("Ventana con cuenta",exact=True).click()
                        p.get_by_label("Dirección HTTPS",exact=True).fill("https://example.org/")
                        p.get_by_role("button",name="Abrir ventana temporal").click()
                        p.get_by_role("button",name="Compartir lectura",exact=True).click(timeout=30000)
                        expect(p.get_by_label("Código de lectura")).to_be_visible(timeout=12000)
                        p.get_by_role("button",name="Dejar de compartir").click()
                        expect(p.get_by_label("Código de lectura")).to_have_count(0)
                        p.get_by_role("button",name="Cerrar ventana temporal").click()
                        p.goto(url+"/?scope=pictures")
                        p.get_by_label("Consulta",exact=True).fill("https://example.org/")
                        p.get_by_role("button",name="Buscar",exact=True).click()
                        p.get_by_role("button",name="Navegar",exact=True).click()
                        p.get_by_role("button",name="Leer fuente").click(timeout=30000)
                        p.get_by_role("button",name="Guardar en expediente").click()
                        p.get_by_role("button",name="Iniciar investigación").click()
                        p.locator(".analysis > form select").select_option("0")
                        img=p.locator(".crop img")
                        expect(img).to_be_visible()
                        img.scroll_into_view_if_needed()
                        box=img.bounding_box()
                        p.mouse.move(box["x"]+50,box["y"]+40)
                        p.mouse.down()
                        p.mouse.move(box["x"]+220,box["y"]+210)
                        p.mouse.up()
                        expect(p.locator(".crop div")).to_be_visible()
                        shot("crop")
                        p.get_by_role("button",name="Interpretar gráfico").click()
                        expect(p.locator(".analysis")).to_contain_text("No se identificó un gráfico legible")
                        p.goto(url+"/?scope=tables")
                        p.get_by_label("Consulta",exact=True).fill("https://docs.python.org/3/library/operator.html")
                        p.get_by_role("button",name="Buscar",exact=True).click()
                        p.get_by_role("button",name="Navegar",exact=True).click()
                        p.get_by_role("button",name="Extraer datos").click(timeout=30000)
                        p.get_by_role("button",name="Guardar tabla",exact=True).first.click()
                        p.get_by_role("button",name="Guardar en expediente").click()
                        p.get_by_role("button",name="Iniciar investigación").click()
                        with p.expect_download() as downloaded:
                            p.get_by_role("button",name="Descargar tabla").click()
                        table=json.loads(downloaded.value.path().read_bytes())
                        assert len(table["rows"])==table["count"]>15
                        p.get_by_role("button",name="Preparar tabla para Nightingale").click()
                        expect(p.get_by_role("button",name=f"Enviar {table['count']} filas a Nightingale")).to_be_visible()
                        shot("table")
                    if os.getenv("MAGELLAN_LIVE_BROWSER"):
                        p.goto(url+"/?scope=tools")
                        p.get_by_label("Consulta",exact=True).fill("https://catalog.example.org/")
                        p.get_by_role("button",name="Buscar",exact=True).click()
                        p.get_by_role("button",name="Navegar",exact=True).click()
                        p.locator("summary",has_text="Dirección").click(timeout=30000)
                        p.get_by_label("Tamaño de la vista").select_option("390x844")
                        p.get_by_role("button",name="Medir CPU").click()
                        p.get_by_role("button",name="Registrar red y consola").click()
                        p.get_by_role("button",name="Recargar").click()
                        p.get_by_role("button",name="Diagnóstico").click()
                        expect(p.locator(".deck pre")).to_contain_text("Aviso de prueba")
                        expect(p.locator(".vitals")).to_contain_text("Primer byte")
                        with p.expect_download() as downloading:
                            p.get_by_role("button",name="Descargar perfil de CPU").click()
                        assert json.loads(downloading.value.path().read_bytes())["samples"]
                        expect(p.locator(".cpuSummary")).to_contain_text("muestras")
                        shot("cpu")
                        p.get_by_role("button",name="Eliminar traza").click()
                        p.locator("summary",has_text="Confirmar un diálogo").click()
                        p.get_by_placeholder("Mensaje exacto").fill("Confirm test")
                        p.get_by_role("button",name="Preparar confirmación").click()
                        p.get_by_role("button",name="Prompt",exact=True).click()
                        expect(p.get_by_role("button",name="Confirmed",exact=True)).to_be_visible()
                        p.locator("summary",has_text="Dirección").click()
                        p.get_by_role("button",name="Herramientas web").click(timeout=30000)
                        p.get_by_label("Herramienta del sitio").select_option(label="WebMCP · lookup")
                        p.get_by_label("Argumentos JSON").fill('{"topic":"Atlántico"}')
                        shot("tools")
                        p.get_by_role("button",name="Consultar herramienta").click()
                        expect(p.locator(".siteTools")).to_contain_text("Atlántico")
                        p.get_by_role("button",name="Accesibilidad",exact=True).click()
                        expect(p.locator(".siteTools pre")).to_contain_text("Catálogo público")
                        p.locator(".fileControl input").set_input_files({"name":"data.csv","mimeType":"text/csv","buffer":b"a,b"})
                        p.get_by_role("button",name="Adjuntar a la página").click()
                        expect(p.locator(".deck")).to_contain_text("Seleccionado")
                        with p.expect_download() as downloaded:
                            p.get_by_role("button",name="Descargar enlace Datos").click()
                        assert downloaded.value.path().read_bytes()==b"x,y\n1,2\n"
                        assert p.locator(".voyage").evaluate("el=>el.scrollWidth<=el.clientWidth")
                        p.locator("summary",has_text="Guardar grupo de pestañas").click()
                        p.get_by_label("Nombre del grupo").fill("Catálogo guardado")
                        p.get_by_role("button",name="Revisar pestañas").click()
                        p.get_by_role("button",name="Confirmar grupo").click()
                        expect(p.locator(".deck")).to_contain_text("Grupo guardado")
                        p.get_by_role("button",name="Cerrar navegación").click()
                        p.get_by_role("button",name="Expedientes",exact=True).click()
                        p.locator("summary",has_text="Grupos de pestañas").click()
                        p.locator("summary",has_text="Catálogo guardado").click()
                        p.get_by_role("button",name="Reabrir pestañas").click()
                        expect(p.locator(".deck")).to_contain_text("Texto modificado",timeout=20000)
                        p.locator("summary",has_text="Comprobar controles").click()
                        p.locator(".publicFields").get_by_label("Tema").fill("mapas")
                        p.get_by_role("button",name="Rellenar y verificar").click()
                        expect(p.locator(".deck")).to_contain_text("Campos verificados")
                        p.get_by_label("Control que se comprobará").select_option(label="Tema")
                        p.get_by_label("Comprobación",exact=True).select_option("value")
                        p.get_by_label("Resultado esperado").fill("mapas")
                        p.get_by_role("button",name="Comprobar",exact=True).click()
                        expect(p.locator(".deck")).to_contain_text("Tema · Comprobado")
                        p.locator("summary",has_text="Navegar por objetivo").click()
                        p.get_by_label("Objetivo de navegación").fill("Activa el modo")
                        p.get_by_role("button",name="Proponer acción").click()
                        p.get_by_label("Resultado de la propuesta").fill("Modo activo 1")
                        shot("guide")
                        p.get_by_role("button",name="Aplicar propuesta").click()
                        expect(p.locator(".deck")).to_contain_text("Resultado comprobado",timeout=9000)
                        p.locator("summary",has_text="Navegar por objetivo").click()
                        p.locator("summary",has_text="Buscar en el árbol").click()
                        p.get_by_label("Texto accesible").fill("Catálogo")
                        p.get_by_role("button",name="Buscar líneas").click()
                        expect(p.locator(".deck mark").first).to_contain_text("Catálogo")
                        shot("accessible")
                        p.locator("summary",has_text="Preferencias de prueba").click()
                        p.get_by_role("button",name="Guardar estado",exact=True).click()
                        expect(p.locator(".deck")).to_contain_text("Copia en memoria")
                        p.locator("summary",has_text="Pruebas de red").click()
                        p.get_by_label("Dirección de prueba").fill("https://catalog.example.org/probe")
                        p.get_by_label("Estado HTTP").select_option("503")
                        p.get_by_role("button",name="Simular respuesta").click()
                        p.get_by_role("button",name="Probar red",exact=True).click()
                        expect(p.locator(".deck")).to_contain_text("HTTP 503 · 1 solicitud")
                        p.get_by_role("button",name="Simular desconexión").click()
                        p.get_by_role("button",name="Reconectar").click()
                        expect(p.locator(".testNotice")).to_contain_text("En línea")
                        expect(p.get_by_role("button",name="Leer fuente")).to_be_disabled()
                        shot("network")
                        p.get_by_role("button",name="Cerrar navegación").click()
                        scope=f"repair-{width}"
                        seed=httpx.post(url+"/api/ui/call",json={"name":"magellan_recipe","arguments":dict(op="save",scope=scope,url="https://catalog.example.org/",title="Viaje de prueba",steps=ROUTE)},headers={"Origin":url})
                        assert seed.is_success
                        p.goto(url+"/?scope="+scope)
                        p.get_by_role("button",name="Expedientes",exact=True).click()
                        p.locator("summary",has_text="Recorridos guardados").click()
                        p.locator("summary",has_text="Viaje de prueba").click()
                        p.get_by_role("button",name="Reproducir",exact=True).click()
                        choices=p.get_by_label("Control de sustitución")
                        choices.select_option(label="Mostrar catálogo nuevo · botón",timeout=12000)
                        shot("repair")
                        p.get_by_role("button",name="Usar y comprobar").click()
                        expect(p.get_by_role("button",name="Comprobar sin repetir")).to_be_visible(timeout=12000)
                        p.get_by_role("button",name="Confirmar lista",exact=True).click()
                        p.get_by_role("button",name="Revisar paso",exact=True).click()
                        p.get_by_role("button",name="Comprobar sin repetir").click()
                        p.get_by_placeholder("Nombre de la copia").fill("Viaje corregido")
                        p.get_by_role("button",name="Guardar como copia").click()
                        expect(p.locator(".deck")).to_contain_text("Copia guardada")
                        p.get_by_role("button",name="Cerrar navegación").click()
                    assert not errors,errors
                    p.close()
                browser.close()
            asyncio.run(tools(binary,env))
            print("Browser and MCP passed")
        finally:
            proc.terminate()
            proc.wait(timeout=10)
            mock.shutdown()


if __name__=="__main__":
    check()
