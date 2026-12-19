from pathlib import Path
import subprocess as sp,sys,struct
root=Path(sys.argv[1]).resolve()
ffmpeg=Path(sys.argv[2]).resolve()
# 11.1: 8 = new bitrate, 0 = the guest asks for a keyframe (both read at frame 12)
encoded=sp.check_output([root/'VTEncode.exe','test','720','60','16','h264'],input=bytes([8,0]),timeout=25)
pos=0
frames=[]
rates=[]
while pos<len(encoded):
    size,delay,mb=struct.unpack_from('<III',encoded,pos)
    pos+=12
    assert 0<size<=len(encoded)-pos
    frames.append(encoded[pos:pos+size])
    rates.append(mb)
    pos+=size
assert rates==[16]*12+[8]*12,rates
def types(f):
    return {n[0]&0x1f for n in f.replace(b'\x00\x00\x00\x01',b'\x00\x00\x01').split(b'\x00\x00\x01')[1:] if n}
# The first frame and the requested one are IDR (NAL 5); none in between (planned keyframes every 4 s).
idr=[i for i,f in enumerate(frames) if 5 in types(f)]
assert idr==[0,12],idr
ts=sp.run([ffmpeg,'-loglevel','error','-f','h264','-i','pipe:0','-c:v','copy','-f','mpegts','pipe:1'],input=b''.join(frames),stdout=sp.PIPE,check=True,timeout=20)
sp.run([root/'VTPlay.exe','check'],input=ts.stdout,check=True,timeout=20)
# 9.3.1 Native RTP: raw Annex-B, every frame closed by an AUD as rtpguest.go writes it.
aud=bytes([0,0,0,1,9,0xf0])
def clean(f):
    out=b''
    for n in f.replace(b'\x00\x00\x00\x01',b'\x00\x00\x01').split(b'\x00\x00\x01'):
        n=n.rstrip(b'\x00')
        if n and n[0]&0x1f!=9: out+=b'\x00\x00\x00\x01'+n
    return out
sp.run([root/'VTPlay.exe','check','h264'],input=b''.join(clean(f)+aud for f in frames),check=True,timeout=20)
# 11.9: H.265 the same way (libx265 in test mode): requested keyframes are IRAP
# pictures (types 16-21), every frame closed by an H.265 AUD (type 35) as
# rtpguest.go writes it, and VTPlay decodes raw H.265.
encoded=sp.check_output([root/'VTEncode.exe','test','720','60','16','hevc'],input=bytes([8,0]),timeout=40)
pos=0
frames=[]
rates=[]
while pos<len(encoded):
    size,delay,mb=struct.unpack_from('<III',encoded,pos)
    pos+=12
    assert 0<size<=len(encoded)-pos
    frames.append(encoded[pos:pos+size])
    rates.append(mb)
    pos+=size
assert rates==[16]*12+[8]*12,rates
def htypes(f):
    return {n[0]>>1&0x3f for n in f.replace(b'\x00\x00\x00\x01',b'\x00\x00\x01').split(b'\x00\x00\x01')[1:] if n}
irap=[i for i,f in enumerate(frames) if htypes(f)&set(range(16,22))]
assert irap==[0,12],irap
haud=bytes([0,0,0,1,0x46,0x01,0x50])
def hclean(f):
    out=b''
    for n in f.replace(b'\x00\x00\x00\x01',b'\x00\x00\x01').split(b'\x00\x00\x01'):
        n=n.rstrip(b'\x00')
        if len(n)>1 and n[0]>>1&0x3f!=35: out+=b'\x00\x00\x00\x01'+n
    return out
sp.run([root/'VTPlay.exe','check','hevc'],input=b''.join(hclean(f)+haud for f in frames),check=True,timeout=20)
print('Video8 test source, bitrate commands, H264 transport native player, raw H264 and raw H265 (RTP) input passed')

# 12: exercise the OBU input path on a runner without a GPU.
av1=sp.check_output([ffmpeg,'-hide_banner','-loglevel','error','-f','lavfi','-i','testsrc2=size=320x180:rate=30','-frames:v','32','-c:v','libaom-av1','-cpu-used','8','-threads','2','-lag-in-frames','0','-f','obu','pipe:1'],timeout=45)
sp.run([root/'VTPlay.exe','check','av1'],input=av1,check=True,timeout=25)
print("AV1 OBU playback OK")
