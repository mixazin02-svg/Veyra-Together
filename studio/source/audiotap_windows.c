// SPDX-License-Identifier: GPL-3.0-only
// 11.4: the owner hears nothing, the friend hears the game.
//
// Muting Veyra in the Windows volume mixer also silences the process loopback
// capture that sends its sound to the friend, so the sound is taken before it
// reaches Windows instead. VeyraLink runs inside the Veyra process, which
// renders through WASAPI: the shared vtables of IAudioClient and
// IAudioRenderClient are patched once so every buffer Veyra hands to Windows
// is copied here (as 48 kHz stereo s16) and, while the owner chose not to
// hear the game, marked silent for the speakers. Nothing else changes: with
// the tap off the hooks only pass the calls on.
#define COBJMACROS
#define CINTERFACE
#include <windows.h>
#include <initguid.h>
#include <mmdeviceapi.h>
#include <audioclient.h>
#include <string.h>

DEFINE_GUID(VT_CLSID_MMDeviceEnumerator, 0xBCDE0395, 0xE52F, 0x467C, 0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E);
DEFINE_GUID(VT_IID_IMMDeviceEnumerator, 0xA95664D2, 0x9614, 0x4F35, 0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6);
DEFINE_GUID(VT_IID_IAudioClient, 0x1CB9AD4C, 0xDBFA, 0x4C32, 0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2);
DEFINE_GUID(VT_IID_IAudioRenderClient, 0xF294ACFC, 0x3146, 0x4483, 0xA7, 0xBF, 0xAD, 0xDC, 0xA7, 0xC2, 0x60, 0xE2);

typedef HRESULT (STDMETHODCALLTYPE *InitFn)(IAudioClient *, AUDCLNT_SHAREMODE, DWORD, REFERENCE_TIME, REFERENCE_TIME, const WAVEFORMATEX *, LPCGUID);
typedef HRESULT (STDMETHODCALLTYPE *ServiceFn)(IAudioClient *, REFIID, void **);
typedef HRESULT (STDMETHODCALLTYPE *GetBufFn)(IAudioRenderClient *, UINT32, BYTE **);
typedef HRESULT (STDMETHODCALLTYPE *RelBufFn)(IAudioRenderClient *, UINT32, DWORD);

static InitFn origInit;
static ServiceFn origService;
static GetBufFn origGet;
static RelBufFn origRel;

typedef struct { int channels, bits, isFloat, rate; } Fmt;
typedef struct { void *key; Fmt f; } ClientSlot;
typedef struct { void *key; Fmt f; BYTE *data; DWORD last; } RenderSlot;

#define SLOTS 32
static ClientSlot clients[SLOTS];
static RenderSlot renders[SLOTS];
static int nextClient, nextRender;
static CRITICAL_SECTION cs;
static volatile LONG installed; // 0 no, 1 yes, -1 failed
static volatile LONG muted;     // the speakers get silence
static volatile LONG tapping;   // copy buffers for the friend
static void *tapKey;            // the render client being copied
static DWORD tapLast;           // when it delivered frames

// 2 s of 48 kHz stereo s16
#define RING 96000
static short ring[RING * 2];
static int ringHead, ringFill;

static int parseFormat(const WAVEFORMATEX *w, Fmt *f) {
    if (!w || w->nChannels == 0) return 0;
    f->channels = w->nChannels;
    f->bits = w->wBitsPerSample;
    f->rate = (int)w->nSamplesPerSec;
    WORD tag = w->wFormatTag;
    if (tag == WAVE_FORMAT_EXTENSIBLE && w->cbSize >= 22) {
        const WAVEFORMATEXTENSIBLE *x = (const WAVEFORMATEXTENSIBLE *)w;
        tag = (WORD)x->SubFormat.Data1; // KSDATAFORMAT_SUBTYPE_PCM = 1, IEEE_FLOAT = 3
    }
    if (tag == 3 && f->bits == 32) { f->isFloat = 1; return 1; }
    if (tag == 1 && (f->bits == 16 || f->bits == 32)) { f->isFloat = 0; return 1; }
    return 0;
}

static ClientSlot *findClient(void *key) {
    for (int i = 0; i < SLOTS; i++) if (clients[i].key == key) return &clients[i];
    return NULL;
}
static RenderSlot *findRender(void *key) {
    for (int i = 0; i < SLOTS; i++) if (renders[i].key == key) return &renders[i];
    return NULL;
}

static HRESULT STDMETHODCALLTYPE hookInit(IAudioClient *c, AUDCLNT_SHAREMODE mode, DWORD flags, REFERENCE_TIME dur, REFERENCE_TIME period, const WAVEFORMATEX *w, LPCGUID session) {
    HRESULT hr = origInit(c, mode, flags, dur, period, w, session);
    Fmt f;
    if (SUCCEEDED(hr) && !(flags & AUDCLNT_STREAMFLAGS_LOOPBACK) && parseFormat(w, &f)) {
        EnterCriticalSection(&cs);
        ClientSlot *s = findClient(c);
        if (!s) { s = &clients[nextClient]; nextClient = (nextClient + 1) % SLOTS; }
        s->key = c; s->f = f;
        LeaveCriticalSection(&cs);
    }
    return hr;
}

static HRESULT STDMETHODCALLTYPE hookService(IAudioClient *c, REFIID riid, void **out) {
    HRESULT hr = origService(c, riid, out);
    if (SUCCEEDED(hr) && out && *out && IsEqualGUID(riid, &VT_IID_IAudioRenderClient)) {
        EnterCriticalSection(&cs);
        ClientSlot *s = findClient(c);
        if (s) {
            RenderSlot *r = findRender(*out);
            if (!r) { r = &renders[nextRender]; nextRender = (nextRender + 1) % SLOTS; }
            r->key = *out; r->f = s->f; r->data = NULL; r->last = 0;
        }
        LeaveCriticalSection(&cs);
    }
    return hr;
}

static HRESULT STDMETHODCALLTYPE hookGet(IAudioRenderClient *r, UINT32 frames, BYTE **data) {
    HRESULT hr = origGet(r, frames, data);
    if (tapping || muted) {
        EnterCriticalSection(&cs);
        RenderSlot *s = findRender(r);
        if (s) s->data = SUCCEEDED(hr) && data ? *data : NULL;
        LeaveCriticalSection(&cs);
    }
    return hr;
}

static short clip16(float v) {
    if (v > 1.0f) v = 1.0f;
    if (v < -1.0f) v = -1.0f;
    return (short)(v * 32767.0f);
}

// push copies frames of one render buffer into the ring (cs held)
static void push(const RenderSlot *s, UINT32 frames, int silent) {
    const int ch = s->f.channels, step = s->f.bits / 8;
    for (UINT32 i = 0; i < frames; i++) {
        short l = 0, rr = 0;
        if (!silent) {
            const BYTE *p = s->data + (size_t)i * ch * step;
            if (s->f.isFloat) {
                const float *v = (const float *)p;
                l = clip16(v[0]); rr = ch > 1 ? clip16(v[1]) : l;
            } else if (step == 2) {
                const short *v = (const short *)p;
                l = v[0]; rr = ch > 1 ? v[1] : l;
            } else {
                const int *v = (const int *)p;
                l = (short)(v[0] >> 16); rr = ch > 1 ? (short)(v[1] >> 16) : l;
            }
        }
        int at = (ringHead + ringFill) % RING;
        ring[at * 2] = l; ring[at * 2 + 1] = rr;
        if (ringFill < RING) ringFill++;
        else ringHead = (ringHead + 1) % RING; // full: the oldest goes
    }
}

static HRESULT STDMETHODCALLTYPE hookRel(IAudioRenderClient *r, UINT32 frames, DWORD flags) {
    if (tapping || muted) {
        EnterCriticalSection(&cs);
        RenderSlot *s = findRender(r);
        const DWORD now = GetTickCount();
        if (s && frames && s->data && s->f.rate == 48000) {
            s->last = now;
            // one stream at a time: keep the one that plays, take over a quiet one
            if (tapKey != r && (tapKey == NULL || now - tapLast > 400)) tapKey = r;
            if (tapKey == r) {
                tapLast = now;
                if (tapping) push(s, frames, (flags & AUDCLNT_BUFFERFLAGS_SILENT) != 0);
            }
        }
        if (s) s->data = NULL;
        LeaveCriticalSection(&cs);
        if (muted && s) flags |= AUDCLNT_BUFFERFLAGS_SILENT;
    }
    return origRel(r, frames, flags);
}

static int patch(void **slot, void *hook, void **orig) {
    DWORD old;
    if (!VirtualProtect(slot, sizeof(void *), PAGE_EXECUTE_READWRITE, &old)) return 0;
    if (*slot != hook) {
        *orig = *slot;
        InterlockedExchangePointer(slot, hook);
    }
    VirtualProtect(slot, sizeof(void *), old, &old);
    return 1;
}

// vt_tap_install patches the vtables once; 1 when the hooks are in place.
int vt_tap_install(void) {
    if (installed) return installed > 0;
    InitializeCriticalSection(&cs);
    HRESULT co = CoInitializeEx(NULL, COINIT_MULTITHREADED);
    IMMDeviceEnumerator *e = NULL;
    IMMDevice *dev = NULL;
    IAudioClient *c = NULL;
    IAudioRenderClient *r = NULL;
    WAVEFORMATEX *mix = NULL;
    int ok = 0;
    if (FAILED(CoCreateInstance(&VT_CLSID_MMDeviceEnumerator, NULL, CLSCTX_ALL, &VT_IID_IMMDeviceEnumerator, (void **)&e))) goto done;
    if (FAILED(IMMDeviceEnumerator_GetDefaultAudioEndpoint(e, eRender, eConsole, &dev))) goto done;
    if (FAILED(IMMDevice_Activate(dev, &VT_IID_IAudioClient, CLSCTX_ALL, NULL, (void **)&c))) goto done;
    void **cv = *(void ***)c;
    if (!patch(&cv[3], (void *)hookInit, (void **)&origInit) || !patch(&cv[14], (void *)hookService, (void **)&origService)) goto done;
    if (FAILED(IAudioClient_GetMixFormat(c, &mix))) goto done;
    if (FAILED(IAudioClient_Initialize(c, AUDCLNT_SHAREMODE_SHARED, 0, 10000000, 0, mix, NULL))) goto done;
    if (FAILED(IAudioClient_GetService(c, &VT_IID_IAudioRenderClient, (void **)&r))) goto done;
    void **rv = *(void ***)r;
    if (!patch(&rv[3], (void *)hookGet, (void **)&origGet) || !patch(&rv[4], (void *)hookRel, (void **)&origRel)) goto done;
    ok = 1;
done:
    if (mix) CoTaskMemFree(mix);
    if (r) IAudioRenderClient_Release(r);
    if (c) IAudioClient_Release(c);
    if (dev) IMMDevice_Release(dev);
    if (e) IMMDeviceEnumerator_Release(e);
    if (SUCCEEDED(co)) CoUninitialize();
    // a half-patched IAudioClient still only passes calls on; the render
    // hooks are what mute and copy
    InterlockedExchange(&installed, ok && origGet && origRel ? 1 : -1);
    return installed > 0;
}

// vt_tap_set: tap copies Veyra's sound for the friend, mute silences the speakers.
void vt_tap_set(int tap, int mute) {
    if (installed <= 0) return;
    EnterCriticalSection(&cs);
    if (tap && !tapping) { ringHead = ringFill = 0; }
    tapping = tap;
    muted = mute;
    LeaveCriticalSection(&cs);
}

// vt_tap_read takes up to max stereo frames; the number taken.
int vt_tap_read(short *out, int max) {
    if (installed <= 0) return 0;
    EnterCriticalSection(&cs);
    int n = ringFill < max ? ringFill : max;
    for (int i = 0; i < n; i++) {
        int at = (ringHead + i) % RING;
        out[i * 2] = ring[at * 2]; out[i * 2 + 1] = ring[at * 2 + 1];
    }
    ringHead = (ringHead + n) % RING;
    ringFill -= n;
    LeaveCriticalSection(&cs);
    return n;
}

// vt_tap_age_ms: how long ago Veyra's stream gave frames (-1 never).
int vt_tap_age_ms(void) {
    if (installed <= 0) return -1;
    EnterCriticalSection(&cs);
    int age = tapKey ? (int)(GetTickCount() - tapLast) : -1;
    LeaveCriticalSection(&cs);
    return age;
}
