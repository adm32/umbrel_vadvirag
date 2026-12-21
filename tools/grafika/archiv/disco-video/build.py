#!/usr/bin/env python3
"""Vadvirág Disco TikTok: eredeti videó és zene változatlanul, rá a narráció darabjai + feliratok."""
import subprocess, os
from PIL import Image, ImageDraw, ImageFont, ImageFilter

V = '/mnt/user-data/uploads/ffec46a8-482db65345c348739d4f7210929dacf8.mov'
A = '/mnt/user-data/uploads/232940de-hang.wav'
D = '/tmp/vid/out'
os.makedirs(D, exist_ok=True)
FONT = '/usr/share/fonts/truetype/google-fonts/Poppins-Bold.ttf'

# narráció: (eredeti kezdet, vége, sebesség, hova kerül a videóban)
CLIPS = [
    (0.33, 2.27, 1.12, 0.25),   # Karácsony este a tévé előtt ülni?
    (2.67, 3.63, 1.12, 2.02),   # Idén nem.  („nem” a DISCO-logóra esik)
    (4.19, 5.59, 1.12, 2.95),   # Két buli, két sztár!
    (12.71, 13.21, 1.08, 4.70), # Rony!  (a névvel együtt)
    (7.85, 9.52, 1.12, 5.45),   # December huszonötödikén!
    (13.67, 17.99, 1.15, 7.00), # Olyan este lesz … emléked.
    (18.52, 19.65, 1.18, 11.05),# De még nincs vége…
    (20.17, 21.36, 1.15, 12.00),# Szilveszterkor jön…
    (21.78, 22.74, 1.12, 13.07),# Mr. Rick!
    (26.95, 29.71, 1.12, 14.85),# Búcsúztassuk együtt a kétezer-huszonhatot,
    (30.04, 33.65, 1.12, 17.45),# és koccintsunk kétezer-huszonhétre a Vadvirágban!
    (23.01, 26.49, 1.12, 21.55),# Azok a slágerek, amikre annak idején mi is táncoltunk.
    (38.37, 42.95, 1.15, 25.80),# Asztalfoglalás: 06 20 339 5099
    (45.81, 46.86, 1.08, 29.95),# Ott találkozunk!
]

# feliratok: (szöveg, tól, ig, függőleges közép, méret)
CAPS = [
    ('Karácsony este a tévé előtt ülni?', 0.25, 1.98, 300, 56),
    ('IDÉN NEM.', 2.02, 2.95, 300, 104),
    ('Olyan este lesz, hogy idén nem a bejgli marad', 7.00, 9.42, 1420, 52),
    ('a legszebb karácsonyi emléked.', 9.42, 10.78, 1420, 52),
    ('Búcsúztassuk együtt a 2026-ot,', 14.85, 17.30, 1450, 52),
    ('és koccintsunk 2027-re a Vadvirágban!', 17.45, 20.65, 1450, 52),
    ('Azok a slágerek,', 21.55, 22.50, 1480, 52),
    ('amikre annak idején mi is táncoltunk.', 22.50, 24.70, 1480, 52),
    ('Ott találkozunk!', 29.95, 31.20, 1590, 62),
]


def caption_png(i, text, size):
    font = ImageFont.truetype(FONT, size)
    maxw = 820
    words, lines, cur = text.split(), [], ''
    for w in words:
        t = (cur + ' ' + w).strip()
        if font.getlength(t) <= maxw or not cur:
            cur = t
        else:
            lines.append(cur); cur = w
    lines.append(cur)
    for k in range(len(lines) - 1):  # névelő, kötőszó ne maradjon a sor végén
        while True:
            head, _, last = lines[k].rpartition(' ')
            if not head or len(last) > 2:
                break
            lines[k], lines[k + 1] = head, last + ' ' + lines[k + 1]
    lh = int(size * 1.22)
    tw = int(max(font.getlength(l) for l in lines))
    padx, pady = 34, 20
    W, H = tw + padx * 2, lh * len(lines) + pady * 2
    im = Image.new('RGBA', (W + 40, H + 40), (0, 0, 0, 0))
    sh = Image.new('RGBA', im.size, (0, 0, 0, 0))
    ImageDraw.Draw(sh).rounded_rectangle([20, 26, 20 + W, 26 + H], radius=26, fill=(0, 0, 0, 110))
    im = Image.alpha_composite(im, sh.filter(ImageFilter.GaussianBlur(10)))
    d = ImageDraw.Draw(im)
    d.rounded_rectangle([20, 20, 20 + W, 20 + H], radius=26, fill=(34, 6, 30, 178), outline=(232, 192, 120, 150), width=3)
    for k, l in enumerate(lines):
        x = 20 + (W - font.getlength(l)) / 2
        y = 20 + pady + k * lh - size * 0.12
        d.text((x, y + 3), l, font=font, fill=(0, 0, 0, 140))
        d.text((x, y), l, font=font, fill=(255, 248, 240, 255))
    p = f'{D}/cap{i}.png'
    im.save(p)
    return p, im.size


def run(cmd):
    r = subprocess.run(cmd, capture_output=True, text=True)
    if r.returncode:
        print(r.stderr[-3000:]); raise SystemExit(1)


# 1) hang: narráció darabjai + zene, a zene lehalkul a beszéd alatt
inputs = ['-i', V, '-i', A]
fc = ['[1:a]aformat=sample_rates=48000:channel_layouts=mono,highpass=f=85,equalizer=f=250:t=q:w=1:g=-2,equalizer=f=3200:t=q:w=1.2:g=2,'
      'acompressor=threshold=-20dB:ratio=3:attack=8:release=120:makeup=2,'
      f'asplit={len(CLIPS)}' + ''.join(f'[v{i}]' for i in range(len(CLIPS)))]
for i, (a, b, sp, at) in enumerate(CLIPS):
    fc.append(f'[v{i}]atrim={a}:{b},asetpts=N/SR/TB,atempo={sp},afade=t=in:d=0.02,'
              f'afade=t=out:st={(b-a)/sp-0.03:.3f}:d=0.03,adelay={int(at*1000)}|{int(at*1000)}[n{i}]')
fc.append(''.join(f'[n{i}]' for i in range(len(CLIPS))) +
          f'amix=inputs={len(CLIPS)}:normalize=0,volume=1.0,aformat=channel_layouts=stereo,asplit=5[voice][k1][k2][k3][vchk]')
fc.append('[0:a]aresample=48000,volume=1.0,equalizer=f=300:t=q:w=1:g=-1.5,equalizer=f=1200:t=q:w=0.8:g=-2,equalizer=f=2800:t=q:w=1:g=-3,acrossover=split=250 4500[mlo][mmid][mhi]')
fc.append('[mlo][k1]sidechaincompress=threshold=0.03:ratio=3:attack=25:release=400[dlo]')
fc.append('[mmid][k2]sidechaincompress=threshold=0.03:ratio=4.5:attack=15:release=380[dmid]')
fc.append('[mhi][k3]sidechaincompress=threshold=0.04:ratio=2.5:attack=20:release=380[dhi]')
fc.append('[dlo][dmid][dhi]amix=inputs=3:normalize=0,asplit=2[duck][dchk]')
fc.append('[duck][voice]amix=inputs=2:normalize=0,loudnorm=I=-14:TP=-1.5:LRA=9,aresample=48000,alimiter=limit=0.89:level=0[aout]')
run(['ffmpeg', '-v', 'error', '-y', *inputs, '-filter_complex', ';'.join(fc), '-map', '[aout]',
     '-t', '32.25', '-c:a', 'pcm_s16le', f'{D}/mix.wav', '-map', '[vchk]', '-t', '32.25', f'{D}/v_stem.wav', '-map', '[dchk]', '-t', '32.25', f'{D}/m_stem.wav'])
print('mix ok')

# 2) kép: eredeti videó + feliratok
caps = [caption_png(i, *c[:1], c[4]) for i, c in enumerate(CAPS)]
cin, chain, last = [], [], '[0:v]'
for i, ((p, (w, h)), (t, a, b, yc, s)) in enumerate(zip(caps, CAPS)):
    cin += ['-loop', '1', '-t', '33', '-i', p]
    chain.append(f'[{i+1}:v]format=rgba,fade=t=in:st={a}:d=0.10:alpha=1,fade=t=out:st={b-0.10}:d=0.10:alpha=1[c{i}]')
    nxt = f'[o{i}]'
    chain.append(f"{last}[c{i}]overlay=x={(1080 - w)//2}:y={yc - h//2}:enable='between(t,{a},{b})'{nxt}")
    last = nxt
chain.append(f'{last}format=yuv420p[vout]')
run(['ffmpeg', '-v', 'error', '-y', '-i', f'{D}/base.mp4', *cin, '-i', f'{D}/mix.wav', '-filter_complex', ';'.join(chain),
     '-map', '[vout]', '-map', f'{len(caps)+1}:a', '-c:v', 'libx264', '-preset', 'veryfast', '-crf', '18',
     '-pix_fmt', 'yuv420p', '-r', '30', '-c:a', 'aac', '-b:a', '192k', '-movflags', '+faststart',
     '-t', '32.25', f'{D}/tmp_final.mp4'])
os.replace(f'{D}/tmp_final.mp4', f'{D}/vadvirag-disco-narralt.mp4')
print('kész')
