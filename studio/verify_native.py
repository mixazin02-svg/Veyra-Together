"""Smoke-test the actual packaged Windows DLL and its authenticated UI."""
import ctypes as C
from pathlib import Path
from urllib.request import build_opener, ProxyHandler, Request
from urllib.error import HTTPError
import sys,json
app=Path(sys.argv[1]).resolve()/'app'
dll=C.CDLL(str(app/'VeyraLink.dll'))
out=C.create_string_buffer(256)
assert dll.VeyraStart(out,len(out))==1
origin,key=out.value.decode().splitlines()[0].split('/#')
client=build_opener(ProxyHandler({}))
def request(path,auth=None):
    req=Request(origin+'/'+path)
    if auth is not None:
        req.add_header('Origin',origin)
        req.add_header('X-VC',auth)
        req.data=b'{}'
    return client.open(req,timeout=5).read()
assert b'nativeOptions' in request('')
assert b'renderFeed' in request('') and b'answerRTP' in request('native6.js')
assert b'live8' in request('') and b'player8' in request('')
assert b'native-preview' in request('native6.js')
assert isinstance(json.loads(request('native-windows',key)),list)
for path,auth,status in [('native-windows','wrong',403),('native-preview',key,400)]:
    try:
        request(path,auth)
    except HTTPError as e:
        assert e.code==status,e.code
    else:
        raise AssertionError('unexpected access')
dll.VeyraPanel(0)
print('Packaged native bridge and capture guards OK')
