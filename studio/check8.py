from pathlib import Path
import subprocess as sp,sys,struct
root=Path(sys.argv[1]).resolve()
ffmpeg=Path(sys.argv[2]).resolve()
encoded=sp.check_output([root/'VTEncode.exe','test','720','60','16','h264'],input=bytes([8]),timeout=25)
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
ts=sp.run([ffmpeg,'-loglevel','error','-f','h264','-i','pipe:0','-c:v','copy','-f','mpegts','pipe:1'],input=b''.join(frames),stdout=sp.PIPE,check=True,timeout=20)
sp.run([root/'VTPlay.exe','check'],input=ts.stdout,check=True,timeout=20)
print('Video8 test source, bitrate commands, H264 transport and native player passed')
