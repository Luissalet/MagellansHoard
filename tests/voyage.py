"""Public-site acceptance through an isolated Magellan service and real MCP."""
import asyncio
import json
import os
from pathlib import Path
import socket
import subprocess
import tempfile
import time
import httpx
from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client

async def run(binary,env):
    params=StdioServerParameters(command=str(binary), args=["mcp"], env=env)
    async with stdio_client(params) as (r,w):
        async with ClientSession(r,w) as s:
            await s.initialize()
            async def act(op,**args):
                v=await s.call_tool("magellan_browser",{"op":op,**args})
                assert not v.isError,v.content[0].text[:200]
                return v.structuredContent
            url="https://docs.python.org/3/library/operator.html"
            b=await act("open",url=url)
            sid=b["session"]
            try:
                d=await act("observe",session=sid,delta=True,revision=b["revision"])
                print("delta",len(json.dumps(b)),len(json.dumps(d)))
                assert d.get("unchanged") and d["revision"]==b["revision"]
                v=await act("extract",session=sid)
                t=v["data"]["table_info"][0]
                print("rows",t["rows"],len(v["data"]["tables"][0]))
                assert t["rows"]>15
                rows=await act("table",table=0,row=15,revision=t["revision"],session=sid)
                assert rows["data"]["tables"][0]==v["data"]["tables"][0][15:]
                old=await s.call_tool("magellan_browser",dict(op="table",session=sid,revision="old"))
                assert old.isError
                p=await act("capture",session=sid,query="truth")
                assert p["capture"]["passages"]
                full=await act("capture",session=sid,image=True)
                snap=full["capture"]
                assert snap["image_sha256"]==full["image_sha256"]
                case=await s.call_tool("magellan_case",dict(op="start",urls=[snap["url"]],revision=snap["snapshot"]))
                assert not case.isError
                gone=await s.call_tool("magellan_case",dict(op="get",id=case.structuredContent["id"]))
                src=gone.structuredContent["sources"][0]
                assert src["image_sha256"]==snap["image_sha256"]
                await act("tab",session=sid,url="https://go.dev/doc/effective_go")
                m=await act("compare",session=sid,fields=["operator","Go"])
                assert len(m["comparison"])==2
                pages=(await act("bundle",session=sid))["captures"]
                assert len(pages)==2
                case=await s.call_tool("magellan_case",dict(op="start",urls=[p["url"] for p in pages],revisions=[p["snapshot"] for p in pages],fields=["operator","Go"]))
                assert not case.isError
                restored=await s.call_tool("magellan_case",dict(op="get",id=case.structuredContent["id"]))
                assert [v["text_sha256"] for v in restored.structuredContent["sources"]]==[p["text_sha256"] for p in pages]
                result=await act("perform",session=sid,steps=[dict(op="wait",value="Effective Go"),dict(op="click",name="absent5674")])
                assert result["steps"][0]["state"]=="verified" and result["stopped_at"]==1,result.get("reason")
                take=await act("handoff",session=sid)
                assert take["manual"]
                for op in ("scroll","release","close"):
                    blocked=await s.call_tool("magellan_browser",{"op":op,"session":sid})
                    assert blocked.isError
                port=json.loads(Path(env["MAGELLAN_DATA_DIR"],"settings.json").read_text())["port"]
                origin=f"http://127.0.0.1:{port}"
                async with httpx.AsyncClient(timeout=20) as client:
                    for op in ("scroll","release"):
                        response=await client.post(origin+"/api/ui/call",json={"name":"magellan_browser","arguments":{"session":sid,"op":op}},headers={"Origin":origin})
                        assert response.is_success and response.json()["manual"]==(op=="scroll")
                async with httpx.AsyncClient(timeout=28) as client:
                    async def ui(op,**kw):
                        response=await client.post(origin+"/api/ui/call",json={"name":"magellan_browser","arguments":{"op":op,**kw}},headers={"Origin":origin})
                        assert response.is_success,response.text[:150]
                        return response.json()
                    private=await ui("personal",url=url)
                    owner=private["session"]
                    try:
                        assert "text" not in private and "image" not in private
                        assert (await s.call_tool("magellan_browser",{"op":"observe","session":owner})).isError
                        page=private["documents"][0]
                        def share():
                            return ui("share",session=owner,value=page["id"],expect=page["origin"])
                        key=(await share())["code"]
                        observed=await act("observe",session=key,image=True)
                        assert observed["personal"] and observed["text"] and "items" not in observed and "image" not in observed and "url" not in observed
                        assert (await act("extract",session=key))["data"]["table_count"]
                        for op in ("close","capture","click","tab","bundle","release"):
                            assert (await s.call_tool("magellan_browser",{"op":op,"session":key})).isError
                        await ui("revoke",session=owner)
                        assert (await s.call_tool("magellan_browser",{"op":"observe","session":key})).isError
                        new=(await share())["code"]
                        assert new!=key and (await act("handoff",session=new))["released"]
                        assert (await s.call_tool("magellan_browser",{"op":"observe","session":new})).isError
                    finally:await ui("close",session=owner)
                diag=await act("diagnose",session=sid)
                assert diag["diagnostics"]["history"]
            finally:
                await act("close",session=sid)

if __name__=="__main__":
    binary=Path(__file__).resolve().parents[1]/("magellan.exe" if os.name=="nt" else "magellan")
    with tempfile.TemporaryDirectory() as tmp:
        with socket.socket() as sock:
            sock.bind(("127.0.0.1",0))
            port=sock.getsockname()[1]
        Path(tmp,"settings.json").write_text(json.dumps({"port":port}))
        env=dict(os.environ,MAGELLAN_DATA_DIR=tmp,MAGELLAN_TEST_HEADLESS="1")
        proc=subprocess.Popen([str(binary),"serve"],env=env)
        try:
            for _ in range(50):
                try:
                    if httpx.get(f"http://127.0.0.1:{port}/api/health").status_code==200: break
                except httpx.HTTPError:time.sleep(.1)
            asyncio.run(run(binary,env))
        finally:
            proc.terminate()
            proc.wait(timeout=10)
