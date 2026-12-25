"""How long Veyra takes to open its window, and which part of it is Together.

startup.py WORK VARIANT=FOLDER...   run by startup-lab.yml on Windows.
For every folder: the first start after an update (no compiled QML, nothing in
memory), a start on another day (nothing in memory) and a start right after.
"""
import ctypes, os, re, shutil, subprocess, sys, threading, time
from concurrent.futures import ThreadPoolExecutor
from ctypes import wintypes
from datetime import datetime, timezone
from pathlib import Path

def purge():
    """Forget the files Windows keeps in memory: as after a restart of the PC."""
    adv, ntdll, k = ctypes.WinDLL('advapi32', use_last_error=True), ctypes.WinDLL('ntdll'), ctypes.WinDLL('kernel32')
    k.GetCurrentProcess.restype = wintypes.HANDLE
    tok = wintypes.HANDLE()
    adv.OpenProcessToken(wintypes.HANDLE(k.GetCurrentProcess()), 0x28, ctypes.byref(tok))
    class TP(ctypes.Structure): _fields_ = [('n', wintypes.DWORD), ('luid', ctypes.c_int64), ('attr', wintypes.DWORD)]; _pack_ = 4
    tp = TP(1, 0, 2); luid = ctypes.c_int64()
    adv.LookupPrivilegeValueW(None, 'SeProfileSingleProcessPrivilege', ctypes.byref(luid)); tp.luid = luid.value
    adv.AdjustTokenPrivileges(tok, False, ctypes.byref(tp), 0, None, None)
    for what in (2, 3, 4):  # empty the working sets, write the modified pages, drop the standby list
        v = ctypes.c_int(what); r = ntdll.NtSetSystemInformation(80, ctypes.byref(v), 4)
        if r: print('  purge', what, hex(r & 0xffffffff))
    time.sleep(1.5)

def reads(root):
    """what a start needs, in the order of how much it helps"""
    a = root / 'app'
    small = [p for p in (a / 'qml').rglob('*') if p.is_file()]
    return [p for p in a.glob('*') if p.suffix in ('.dll', '.exe')] + small + [p for d in ('platforms', 'imageformats', 'styles', 'tls') for p in (a / d).glob('*')]

def start(root, name, ahead=False, ms='2500'):
    logs = root / 'logs'
    shutil.rmtree(logs, ignore_errors=True)
    env = dict(os.environ)
    t0 = datetime.now(timezone.utc).replace(tzinfo=None)
    if ahead:
        done = []; files = reads(root); t = time.perf_counter()
        def one(f):
            with open(f, 'rb', buffering=0) as h:
                while h.read(1 << 20): pass
        ex = ThreadPoolExecutor(8); fs = [ex.submit(one, f) for f in files]
        threading.Thread(target=lambda: ([f.result() for f in fs], done.append(time.perf_counter() - t))).start()
    p = subprocess.run([str(root / 'Veyra.exe'), '--exit-after', ms], cwd=root, env=env, timeout=120)
    if ahead: print('   read ahead %d files in %.2f s' % (len(files), done[0] if done else -1))
    text = ''.join(f.read_text('utf8', 'replace') for f in sorted(logs.glob('veyra-qml*.log')))
    at = {}
    for l in text.splitlines():
        m = re.match(r'(\S+)Z t=\d+ \[\w+ *\] \[startup\] stage=(\S+)', l)
        if m and m[2] not in at: at[m[2]] = (datetime.fromisoformat(m[1]) - t0).total_seconds()
        if 'Together lab' in l: print('      ', l.split('Together lab ')[1])
    order = sorted(at.items(), key=lambda x: x[1])
    keep = [k for k in order if k[0] in ('log-ready', 'qapplication-ready', 'bridge-ready', 'qml-load-start', 'qml-window-ready') or k[0].startswith('lab-')]
    print('%-34s window %6.2f s   qml %5.2f s   | %s' % (name, at.get('qml-window-ready', -1), at.get('qml-window-ready', 0) - at.get('qml-load-start', 0),
          '  '.join('%s %.2f' % k for k in keep)), 'exit', p.returncode, flush=True)
    for l in text.splitlines():
        if '[ERROR]' in l or ('qml-cache' in l and 'after' in name): print('      ', l[25:200])
    return at.get('qml-window-ready', -1)

def cache():
    for d in (Path(os.environ['LOCALAPPDATA']) / 'Veyra' / 'Veyra' / 'cache').glob('qmlcache-*'): shutil.rmtree(d, ignore_errors=True)

def dll(root):
    """The library alone: how long Windows needs to load it and Go to start."""
    code = ("import ctypes,time,sys,os\nos.add_dll_directory(sys.argv[1])\nt=time.perf_counter()\nd=ctypes.CDLL(sys.argv[1]+'/VeyraLink.dll')\na=time.perf_counter()\n"
            "b=ctypes.create_string_buffer(256)\nr=d.VeyraStart(b,256)\nc=time.perf_counter()\nprint('load %.2f s, VeyraStart %.2f s'%(a-t,c-a),r,flush=True)\nos._exit(0)")
    if not (root / 'app/VeyraLink.dll').exists(): return
    for how in ('cold', 'again'):
        if how == 'cold': purge()
        r = subprocess.run([sys.executable, '-c', code, str(root / 'app')], capture_output=True, text=True, timeout=60)
        print('   dll', how, r.stdout.strip(), r.stderr.strip()[-300:], flush=True)

def written():
    d = Path(os.environ['LOCALAPPDATA']) / 'Veyra' / 'Veyra' / 'cache'
    return sum(1 for p in d.glob('qmlcache-*/*'))

for item in sys.argv[2:]:
    name, folder = item.split('=', 1); root = Path(folder).resolve(); ahead = name.endswith('+read')
    print('====', name, flush=True)
    if 'tour' in name:
        cache(); purge(); start(root, name + ', after an update', ms='15000')
        purge(); start(root, name + ', another day', ms='15000')
        continue
    cache(); purge()
    start(root, name + ', after an update', ahead); print('   files written by Qt:', written())
    for i in range(2): purge(); start(root, name + ', another day', ahead)
    start(root, name + ', once more', ahead)
