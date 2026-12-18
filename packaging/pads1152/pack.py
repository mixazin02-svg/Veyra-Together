import hashlib, zipfile
from pathlib import Path
out=Path('Veyra-Together-11.5.2-Alpha-NVIDIA-win64-portable-with-pads.zip')
def checksum():
 h=hashlib.sha256()
 with out.open('rb') as f:
  for b in iter(lambda:f.read(1<<20),b''): h.update(b)
 return h.hexdigest()
assert checksum()=='ae586cf24b529888caef9251023820a16754ad77350f9754f877f02c55e02e5f'
with zipfile.ZipFile(out) as base:
 old={i.filename:(i.file_size,i.CRC) for i in base.infolist()}
 root,=[n[:-9] for n in old if n.endswith('/Veyra.exe')]
 print(root,len(old),flush=True)
 assert root+'app/qml/Veyra/together/pad3d/PadParts.qml' in old
 assert not any(n.startswith(root+'my-pads/') for n in old)
with zipfile.ZipFile('my-pads.zip',metadata_encoding='utf-8') as pads:
 names=[n for n in pads.namelist() if not n.endswith('/')]
 assert set(names)=={'my-pads/'+n for n in ['Pad_ps5.qml','ps5.js','Pad_ps4.qml','ps4.js','Pad_series.qml','series.js','ПРОЧТИ.txt']}
 with zipfile.ZipFile(out,'a',zipfile.ZIP_DEFLATED) as z:
  for n in names:z.writestr(root+n,pads.read(n))
 with zipfile.ZipFile(out) as z:
  assert all(z.read(root+n)==pads.read(n) for n in names)
  assert all(old[k]==(z.getinfo(k).file_size,z.getinfo(k).CRC) for k in old)
  assert len(z.infolist())==len(old)+7
  assert z.testzip() is None
print(checksum(),out.stat().st_size)
