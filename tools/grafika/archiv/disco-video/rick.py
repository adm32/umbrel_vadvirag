#!/usr/bin/env python3
"""Mr. Rick: a régi fotó helyére az új (zöld háttér kivágva, a videó színeihez igazítva)."""
import numpy as np, cv2, subprocess, sys

W, H = 1080, 1920
SRC = '/mnt/user-data/uploads/ffec46a8-482db65345c348739d4f7210929dacf8.mov'
N0, N1 = 555, 668            # ezekben a képkockákban dolgozunk
BOX = (10, 640, 1070, 1270)  # a klip-doboz (660. kockától van a képen)

# --- kivágás és színezés (egyszer) ---
ph = cv2.imread('/mnt/user-data/uploads/0d56820d-image.jpg')[:, :, ::-1].astype(np.float32)
r, g, b = ph[..., 0], ph[..., 1], ph[..., 2]
k = g - np.maximum(r, b)
a = np.clip((80 - k) / 55, 0, 1)
a = cv2.GaussianBlur(cv2.erode(a, np.ones((3, 3), np.uint8)), (0, 0), 1.2)
g2 = np.minimum(g, np.maximum(r, b) + 4)            # zöld fény le a széleken
ph = np.dstack([r, g2, b])

S = 0.57                                            # méret
hat_top = 262                                       # a kalap teteje a fotón
Y0 = 650 - hat_top * S                              # kalap teteje a cím alatt
pw, phh = int(ph.shape[1] * S), int(ph.shape[0] * S)
X0 = (W - pw) // 2
ph = cv2.resize(ph, (pw, phh), interpolation=cv2.INTER_AREA)
a = cv2.resize(a, (pw, phh), interpolation=cv2.INTER_AREA)

# alsó elúsztatás, mint az eredeti plakáton
yy = np.arange(phh)[:, None] + Y0
a *= np.clip((1660 - yy) / 170, 0, 1)

# színkorrekció: kicsit sötétebb, lila-magenta árnyékok, meleg csúcsfények, kevesebb telítettség
x = ph / 255
lum = (x * [0.3, 0.59, 0.11]).sum(2, keepdims=True)
x = lum + (x - lum) * 0.88
x = np.clip((x - 0.5) * 1.06 + 0.5 - 0.05, 0, 1)
sh = np.clip(1 - lum * 1.8, 0, 1)
x = x + sh * np.array([0.07, 0.015, 0.06])           # árnyékba magenta
hi = np.clip((lum - 0.55) * 2, 0, 1)
x = x + hi * np.array([0.03, 0.0, -0.025])           # csúcsfény melegebb
x = np.clip(x, 0, 1)
# kontúrfény (rim) rózsaszínben, ahogy a fények hátulról érik
inner = cv2.erode((a > 0.5).astype(np.uint8), np.ones((7, 7), np.uint8)).astype(np.float32)
rim = np.clip(a - cv2.GaussianBlur(inner, (0, 0), 4), 0, 1)
rim = cv2.GaussianBlur(rim, (0, 0), 1.5)[..., None]
x = 1 - (1 - x) * (1 - rim * np.array([0.42, 0.12, 0.30]))
FIG = (x * 255).astype(np.float32)
ALPHA = a

# --- a régi fotó helye (bővebb maszk) ---
old = np.zeros((H, W), np.uint8)
cv2.ellipse(old, (525, 780), (125, 150), 0, 0, 360, 255, -1)
cv2.fillPoly(old, [np.array([(370, 870), (690, 870), (890, 975), (915, 1250), (910, 1660), (165, 1660), (160, 1250), (190, 985)])], 255)
old = cv2.dilate(old, np.ones((25, 25), np.uint8))
OLD = cv2.GaussianBlur(cv2.dilate(old, np.ones((31, 31), np.uint8)).astype(np.float32) / 255, (0, 0), 28)
_by = np.arange(H, dtype=np.float32)[:, None]
OLD *= np.clip((1700 - _by) / 190, 0, 1)            # alul az eredeti is elúszik
KEEP = 1 - cv2.dilate(old, np.ones((61, 61), np.uint8)).astype(np.float32) / 255   # ebből számolunk hátteret

# háttérfény mögé
gy, gx = np.mgrid[0:H, 0:W]
ramp = np.clip((gy - 660) / 220, 0, 1); ramp = ramp * ramp * (3 - 2 * ramp)
GLOW = (np.exp(-(((gx - 540) / 470) ** 2 + ((gy - 1120) / 520) ** 2)) * ramp)[..., None] * np.array([0.42, 0.10, 0.30], np.float32)

boxm = np.zeros((H, W), np.float32)
boxm[BOX[1]:BOX[3], BOX[0]:BOX[2]] = 1
boxm = cv2.GaussianBlur(boxm, (0, 0), 1.5)

# a régi fotó láthatósága és a fehér villanás képkockánként
FILL_A = {555: 0.3, 556: 0.6, 557: 0.9, 666: 0.6, 667: 0.3, 668: 0.1}
FIG_A = {557: 0.15, 558: 0.4, 559: 0.7, 560: 0.9, 662: 0.85, 663: 0.65, 664: 0.45, 665: 0.28, 666: 0.15, 667: 0.06, 668: 0.0}


def vis(n):  # a háttérkitöltés erőssége
    return FILL_A.get(n, 1.0 if N0 <= n <= N1 else 0.0)


def fvis(n):  # az új fotó erőssége (követi a régi be- és kiúszását)
    if n < 557: return 0.0
    return FIG_A.get(n, 1.0)


KS = cv2.resize(KEEP, (W // 4, H // 4), interpolation=cv2.INTER_AREA)


def fill(frame):
    # a környező háttér átlaga (a régi fotót kihagyva), két léptékben, hogy maradjon benne fényfolt
    small = cv2.resize(frame, (W // 4, H // 4), interpolation=cv2.INTER_AREA).astype(np.float32)
    outs = []
    for sg in (9, 22):
        num = cv2.GaussianBlur(small * KS[..., None], (0, 0), sg)
        den = cv2.GaussianBlur(KS, (0, 0), sg)[..., None] + 1e-4
        outs.append(num / den)
    sm = outs[0] * 0.55 + outs[1] * 0.45
    big = cv2.resize(sm, (W, H), interpolation=cv2.INTER_CUBIC).astype(np.float32)
    big += np.random.default_rng(1).normal(0, 2.2, big.shape).astype(np.float32)
    return big


BASE = None  # nyugalmi háttérfényesség a villanás méréséhez


def process(n, frame):
    global BASE
    v = vis(n)
    if v <= 0:
        return frame
    f = frame.astype(np.float32)
    lvl = f[1700:1900, 40:1040].mean()
    if BASE is None and 562 <= n:
        BASE = lvl
    flash = 0.0 if BASE is None else float(np.clip((lvl - BASE) / (255 - BASE), 0, 1))
    cut = boxm if n >= 660 else 0
    m = (OLD * v * (1 - cut))[..., None]
    plate = fill(frame) * 1.06
    plate = plate * (1 - flash) + 255 * flash if n >= 660 else plate
    out = f * (1 - m) + plate * m
    g = GLOW * fvis(n) * (1 - flash) * (1 - (cut[..., None] if n >= 660 else 0))
    out = 255 - (255 - out) * (1 - g)                  # derengő fény mögötte (screen)
    # figura
    fa = np.zeros((H, W), np.float32)
    fig = np.zeros((H, W, 3), np.float32)
    ys, ye = int(Y0), int(Y0) + phh
    y0c, y1c = max(0, ys), min(H, ye)
    fa[y0c:y1c, X0:X0 + pw] = ALPHA[y0c - ys:y1c - ys]
    fig[y0c:y1c, X0:X0 + pw] = FIG[y0c - ys:y1c - ys]
    # fényátszivárgás a szélekre a háttérből
    bg = cv2.GaussianBlur(out, (0, 0), 18)
    edge = np.clip(fa - cv2.GaussianBlur(cv2.erode(fa, np.ones((9, 9), np.uint8)), (0, 0), 4), 0, 1)[..., None]
    fig = fig * (1 - edge * 0.45) + bg * edge * 0.45
    fig = fig * (1 - flash) + 255 * flash
    fa = (fa * fvis(n) * (1 - cut))[..., None]
    out = out * (1 - fa) + fig * fa
    return np.clip(out, 0, 255).astype(np.uint8)


if __name__ == '__main__':
    if sys.argv[1:] == ['test']:
        fr = np.load('/tmp/vid/ref620.npy')
        BASE = fr[1700:1900, 40:1040].astype(np.float32).mean()
        cv2.imwrite('/tmp/vid/rick_test.png', process(620, fr)[:, :, ::-1])
        raise SystemExit
    dec = subprocess.Popen(['ffmpeg', '-v', 'error', '-i', SRC, '-vsync', '0',
                            '-f', 'rawvideo', '-pix_fmt', 'rgb24', '-'], stdout=subprocess.PIPE)
    enc = subprocess.Popen(['ffmpeg', '-v', 'error', '-y', '-f', 'rawvideo', '-pix_fmt', 'rgb24', '-s', f'{W}x{H}', '-r', '30',
                            '-i', '-', '-c:v', 'libx264', '-preset', 'veryfast', '-crf', '14', '-pix_fmt', 'yuv420p',
                            '/tmp/vid/out/base_tmp.mp4'], stdin=subprocess.PIPE)
    fr0 = np.load('/tmp/vid/ref620.npy'); BASE = fr0[1700:1900, 40:1040].astype(np.float32).mean()
    n = 0
    while True:
        b = dec.stdout.read(W * H * 3)
        if len(b) < W * H * 3:
            break
        fr = np.frombuffer(b, np.uint8).reshape(H, W, 3)
        enc.stdin.write((process(n, fr) if N0 <= n <= N1 else fr).tobytes())
        n += 1
    enc.stdin.close(); enc.wait()
    assert enc.returncode == 0 and n == 968, n
    import os; os.replace('/tmp/vid/out/base_tmp.mp4', '/tmp/vid/out/base.mp4')
    print('alap videó kész', n, 'kocka')
