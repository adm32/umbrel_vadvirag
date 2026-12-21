import numpy as np, scipy.io.wavfile as w
from scipy.signal import butter, sosfilt
_,v=w.read('/tmp/vid/out/v_stem.wav'); sr,m=w.read('/tmp/vid/out/m_stem.wav')
v=v.astype(np.float32).mean(1); m=m.astype(np.float32).mean(1)
sos=butter(4,[300,4000],btype='band',fs=sr,output='sos'); vb,mb=sosfilt(sos,v),sosfilt(sos,m)
def db(x): return 20*np.log10(np.sqrt((x**2).mean())+1e-9)
for a,b,lab in [(0.4,1.8,'hook'),(7.5,10.5,'bejgli'),(15,17,'búcsúztassuk'),(22,24.5,'slágerek'),(27.5,29.5,'phone')]:
    i,j=int(a*sr),int(b*sr); print(f'{lab:12s} full-band {db(v[i:j])-db(m[i:j]):5.1f} dB   speech band {db(vb[i:j])-db(mb[i:j]):5.1f} dB')
i,j=int(14.0*sr),int(14.7*sr); print('music-only level', round(db(m[i:j]),1))
