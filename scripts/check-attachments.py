"""Offline MCP schema check. Supply a path to the compiled server."""
import subprocess, json, sys
p=subprocess.Popen([sys.argv[1]], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
def call(method, params, i=None):
    obj=dict(jsonrpc="2.0",method=method,params=params)
    if i: obj["id"]=i
    print(json.dumps(obj),file=p.stdin,flush=True)
    if i: return json.loads(p.stdout.readline())["result"]
try:
    call("initialize",dict(protocolVersion="2025-06-18",capabilities={},clientInfo=dict(name="check",version="1")),1)
    call("notifications/initialized",{})
    tools=call("tools/list",{},2)["tools"]
    for tool in ("miro_create_connector","miro_update_connector"):
        schema=next(t["inputSchema"] for t in tools if t["name"]==tool)
        for field in ("start_snap_to","end_snap_to","start_position","end_position"):
            if field not in schema["properties"] or field in schema.get("required",[]): raise ValueError((tool,field))
        print(tool, "OK")
finally:
    p.stdin.close()
    p.wait(timeout=5)
