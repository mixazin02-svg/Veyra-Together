"""14.2: the packaged VTBell.exe on Windows: it stays away until asked, runs
once, is silent while Veyra is open, outlives Veyra and goes when told to.
Everything happens in a data folder of its own."""
import ctypes as C
import json,os,subprocess,sys,tempfile,time
from pathlib import Path
root=Path(sys.argv[1]).resolve()
exe=root/'app/VTBell.exe'
k=C.WinDLL('kernel32',use_last_error=True)
for f in ('OpenMutexW','OpenEventW'):
    getattr(k,f).restype=C.c_void_p
    getattr(k,f).argtypes=[C.c_uint32,C.c_int,C.c_wchar_p]
k.CreateMutexW.restype=C.c_void_p
k.CreateMutexW.argtypes=[C.c_void_p,C.c_int,C.c_wchar_p]
k.CloseHandle.argtypes=[C.c_void_p]
k.SetEvent.argtypes=[C.c_void_p]
k.WaitForSingleObject.argtypes=[C.c_void_p,C.c_uint32]
u=C.WinDLL('user32')
u.FindWindowW.restype=C.c_void_p
u.FindWindowW.argtypes=[C.c_wchar_p,C.c_wchar_p]
NAME='Local\\VeyraTogether'
def there(name):
    h=k.OpenMutexW(0x100000,0,NAME+name)
    if h: k.CloseHandle(h)
    return bool(h)
def event(name,set_=False):
    h=k.OpenEventW(0x100002,0,NAME+name)
    if not h: return None
    try: return bool(k.SetEvent(h)) if set_ else k.WaitForSingleObject(h,0)==0
    finally: k.CloseHandle(h)
def until(what,ok,seconds):
    begin=time.monotonic()
    while not ok():
        assert time.monotonic()-begin<seconds,'timed out: '+what
        time.sleep(.05)
    print('%-46s %.1f s'%(what,time.monotonic()-begin),flush=True)
assert exe.read_bytes()[:2]==b'MZ'
with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
    data=Path(tmp)/'VeyraTogether'
    data.mkdir()
    env=dict(os.environ,LOCALAPPDATA=tmp)
    choose=lambda mode:(data/'bell.json').write_text(json.dumps({'mode':mode}))
    info=lambda:json.loads((data/'bell-run.json').read_text())
    # nobody asked for it
    assert subprocess.run([str(exe)],env=env,timeout=20).returncode==0
    assert not (data/'bell-run.json').exists() and not there('Bell')
    print('Without the choice it does not stay')
    choose('on')
    (data/'friends-v10.json').write_text(json.dumps({'code':'K7QM4XHT','friends':[]}))
    p=subprocess.Popen([str(exe)],env=env)
    try:
        until('the bell runs',lambda:there('Bell') and (data/'bell-run.json').exists(),15)
        until('its window is there',lambda:bool(u.FindWindowW('VeyraTogetherBell',None)),5)
        until('it listens',lambda:event('BellQuiet') is False,5)
        run=info()
        assert run['pid']==p.pid and Path(run['exe'])==exe and run['version'],run
        assert subprocess.run([str(exe)],env=env,timeout=20).returncode==0 and p.poll() is None
        print('A second one leaves at once')
        veyra=k.CreateMutexW(None,0,NAME+'Open')
        until('silent while Veyra is open',lambda:event('BellQuiet'),4)
        k.CloseHandle(veyra)
        until('listens again',lambda:event('BellQuiet') is False,4)
        choose('quiet')
        until('silent: do not disturb',lambda:event('BellQuiet'),6)
        assert p.poll() is None
        assert event('BellQuit',True)
        until('goes when told to',lambda:p.poll() is not None,6)
        assert p.returncode==0 and not there('Bell') and not (data/'bell-run.json').exists(),p.returncode
        log=(data/'bell-log.txt').read_text('utf8')
        assert 'bell: listens' in log and 'bell: closed' in log,log
        print(log)
    finally:
        if p.poll() is None: p.kill()
    # the packaged Veyra starts it, and it stays when Veyra closes
    choose('on')
    v=subprocess.Popen([str(root/'Veyra.exe'),'--exit-after','12000'],cwd=root,env=env)
    try:
        until('Veyra says it is open',lambda:there('Open'),60)
        until('Veyra started the bell',lambda:there('Bell') and (data/'bell-run.json').exists(),15)
        until('it is silent',lambda:event('BellQuiet'),4)
        until('Veyra closes',lambda:v.poll() is not None,60)
        until('the bell listens now',lambda:event('BellQuiet') is False,6)
        run=info()
        assert Path(run['exe'])==exe,run
    finally:
        if v.poll() is None: subprocess.run(['taskkill','/f','/t','/pid',str(v.pid)])
        event('BellQuit',True)
    until('and goes',lambda:not there('Bell'),6)
print('Calls while Veyra is closed: OK')
