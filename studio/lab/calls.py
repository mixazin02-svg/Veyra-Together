"""How long the screens wait for VeyraLink.dll: every question they ask, as often
as they ask it. calls.py APP_FOLDER. A question is asked on the thread that draws."""
import ctypes, json, os, sys, time
os.add_dll_directory(sys.argv[1])
t = time.perf_counter(); d = ctypes.CDLL(sys.argv[1] + '/VeyraLink.dll'); a = time.perf_counter()
b = ctypes.create_string_buffer(256); d.VeyraStart(b, 256); c = time.perf_counter()
print('load %.0f ms, VeyraStart %.0f ms' % ((a - t) * 1000, (c - a) * 1000), flush=True)
out = ctypes.create_string_buffer(65536)
def ask(**k):
    raw = json.dumps(k).encode(); t = time.perf_counter(); n = d.VeyraGuest(raw, out, 65536)
    return (time.perf_counter() - t) * 1000, out.raw[:max(n, 0)]
every = {'state': .4, 'owner-state': 1, 'friends': 3, 'pad-view': .033, 'menu': .09, 'bell': 1.5, 'bell-go': 1.5, 'update-state': .5, 'frames': 5, 'motion': 5, 'accent': 5, 'theme': 5, 'lang': 5, 'pads': 1.5, 'turn': 5, 'engine-stream': 5, 'input-rate': 5, 'check-state': .25, 'report-state': 1, 'studio-read': 5}
due = dict.fromkeys(every, 0.0); took = {k: [] for k in every}; first = {}
end = time.perf_counter() + 14; started = False
while (now := time.perf_counter()) < end:
    if not started and now > end - 9: started = True; print('check-start %.0f ms' % ask(op='check-start', code='owner')[0])
    for k, s in every.items():
        if now >= due[k]:
            ms, r = ask(op=k); took[k].append(ms); due[k] = now + s
            if k not in first: first[k] = (ms, len(r))
    time.sleep(.002)
print('op              times   first     mid     p95   worst ms   bytes')
for k, v in sorted(took.items(), key=lambda x: -max(x[1])):
    v = sorted(v); print('%-15s %5d %7.1f %7.2f %7.2f %7.1f   %6d' % (k, len(v), first[k][0], v[len(v) // 2], v[int(len(v) * .95)], v[-1], first[k][1]))
sys.stdout.flush(); os._exit(0)
