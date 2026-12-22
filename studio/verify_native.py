"""Smoke-test the packaged VeyraLink.dll: its socket and the screens' commands."""
import ctypes as C
from pathlib import Path
from urllib.request import build_opener, ProxyHandler, Request
from urllib.error import HTTPError
import sys,json
app=Path(sys.argv[1]).resolve()/'app'
dll=C.CDLL(str(app/'VeyraLink.dll'))
out=C.create_string_buffer(256)
assert dll.VeyraStart(out,len(out))==1
address,port,key=out.value.decode().splitlines()
assert address=='http://127.0.0.1:%s/'%port and len(key)==64
# 13.4: the old panel is gone; only Veyra's Xbox V2 player may connect (/v2).
client=build_opener(ProxyHandler({}))
for path,data in [('',None),('index.html',None),('ng',b'{"op":"state"}'),('view',b'{}'),('arm',b'')]:
    try:
        client.open(Request(address+path,data=data),timeout=5)
    except HTTPError as e:
        assert e.code==403,(path,e.code)
    else:
        raise AssertionError('answered '+path)
def ask(**cmd):
    buf=C.create_string_buffer(65536)
    assert dll.VeyraGuest(json.dumps(cmd).encode(),buf,len(buf))>0,cmd
    return json.loads(buf.value)
assert 'phase' in ask(op='state')
assert 'phase' in ask(op='owner-state')
assert ask(op='owner-pad')['ageMs']==-1
assert ask(op='update')['current']
assert set(ask(op='report-state'))=={'busy','file','error'}
dll.VeyraPanel(0)
print('Packaged native bridge OK, no panel')
