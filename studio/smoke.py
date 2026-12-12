"""Offline Windows runner smoke test. Never contacts a console or a remote server."""
import ctypes as C
import http.client
from pathlib import Path
from urllib.parse import urlsplit
root = Path(__file__).resolve().parent
sdl = C.CDLL(str(root / 'SDL3.dll'))
assert sdl.SDL_GetVersion() >= 3004000
dll = C.CDLL(str(root / 'VeyraLink.dll'))
dll.VeyraStart.argtypes = [C.c_char_p, C.c_int]
dll.VeyraPanel.argtypes = [C.c_int]
dll.VeyraPanel.restype = None
buf = C.create_string_buffer(256)
assert dll.VeyraStart(buf, len(buf)) == 1
ui, port, xbox = buf.value.decode().splitlines()
where = urlsplit(ui)
assert where.hostname == '127.0.0.1' and int(port) == where.port and xbox != where.fragment
def post(token):
    c = http.client.HTTPConnection('127.0.0.1', int(port), timeout=4)
    c.request('POST','/status',headers={'Origin':'http://'+where.netloc,'X-VC':token})
    r = c.getresponse()
    return r.status, r.read()
dll.VeyraPanel(1)
assert post('x')[0] == 403
assert post(where.fragment) == (200,b'launched')
dll.VeyraPanel(0)
assert post(where.fragment) == (200,b'end')
print('Windows bridge OK')
