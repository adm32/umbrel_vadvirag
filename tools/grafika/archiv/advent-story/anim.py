#!/usr/bin/env python3
"""Adventi naptár TikTok-story: 8 mp, 1080x1920, 30 fps."""
import json, math, os, subprocess
import numpy as np, cv2

W, H, FPS, DUR = 1080, 1920, 30, 15.0
BOX = json.load(open('/tmp/story/boxes.json'))
LAY = {k: cv2.imread(f'/tmp/story/{k}.png', cv2.IMREAD_UNCHANGED) for k in BOX}

src = cv2.imread('/mnt/user-data/uploads/9bcd111e-image.jpg')
BG = cv2.resize(src, (W, H), interpolation=cv2.INTER_LANCZOS4)

# sötétítés a szövegek mögé (fent és alul), egyszer kiszámolva
y = np.arange(H, dtype=np.float32)[:, None]
top = np.clip(1 - y / 900, 0, 1) ** 1.6 * 0.62
bot = np.clip((y - 1450) / 470, 0, 1) ** 1.4 * 0.5
SHADE = np.clip(top + bot, 0, 0.7)[..., None]
SHADE_COL = np.array([14, 6, 30], np.float32)  # BGR: mély bordó

DOOR = (537.0, 1123.0)     # a 16-os ajtó közepe
ZC = (540.0, 1250.0)       # a ráközelítés középpontja


def ease_io(t): return t * t * (3 - 2 * t)
def ease_out(t): return 1 - (1 - t) ** 3
def back(t, s=1.4): t -= 1; return t * t * ((s + 1) * t + s) + 1
def clamp(t): return max(0.0, min(1.0, t))
def prog(t, a, b): return clamp((t - a) / (b - a))


def over(dst, lay, x, y, alpha=1.0, scale=1.0):
    if alpha <= 0.003: return
    if scale != 1.0:
        h0, w0 = lay.shape[:2]
        lay = cv2.resize(lay, (max(1, int(w0 * scale)), max(1, int(h0 * scale))), interpolation=cv2.INTER_AREA if scale < 1 else cv2.INTER_LINEAR)
        x += (w0 - lay.shape[1]) / 2; y += (h0 - lay.shape[0]) / 2
    x, y = int(round(x)), int(round(y))
    h, w = lay.shape[:2]
    x0, y0, x1, y1 = max(0, x), max(0, y), min(W, x + w), min(H, y + h)
    if x1 <= x0 or y1 <= y0: return
    l = lay[y0 - y:y1 - y, x0 - x:x1 - x].astype(np.float32)
    a = l[..., 3:4] / 255 * alpha
    d = dst[y0:y1, x0:x1]
    d[:] = d * (1 - a) + l[..., :3] * a


# hópelyhek
rng = np.random.default_rng(7)
N = 90
FL = np.column_stack([rng.uniform(0, W, N), rng.uniform(-H, H, N), rng.uniform(1.6, 5.2, N), rng.uniform(40, 120, N), rng.uniform(0, 6.28, N), rng.uniform(0.35, 0.85, N)])

# csillanások az ajtó körül
SP = [(DOOR[0] + dx, DOOR[1] + dy, s, ph) for dx, dy, s, ph in
      [(-92, -70, 26, 0.0), (88, -84, 20, 1.1), (104, 30, 16, 2.3), (-104, 50, 18, 3.0), (10, -118, 14, 4.2), (-40, 96, 12, 5.0), (70, 92, 15, 0.6), (-130, -10, 11, 1.8)]]


def star(img, cx, cy, r, a):
    if a <= 0.02 or r < 1: return
    lay = np.zeros_like(img)
    col = (170, 232, 255)
    pts = np.array([(cx, cy - r), (cx + r * .18, cy - r * .18), (cx + r, cy), (cx + r * .18, cy + r * .18), (cx, cy + r), (cx - r * .18, cy + r * .18), (cx - r, cy), (cx - r * .18, cy - r * .18)], np.int32)
    cv2.fillPoly(lay, [pts], col, lineType=cv2.LINE_AA)
    cv2.circle(lay, (int(cx), int(cy)), int(r * .22) + 1, (235, 250, 255), -1, cv2.LINE_AA)
    img[:] = np.maximum(img, lay * a)


def frame(t):
    z = 1.0 + 0.07 * ease_io(t / DUR)
    M = np.float32([[z, 0, ZC[0] * (1 - z)], [0, z, ZC[1] * (1 - z)]])
    img = cv2.warpAffine(BG, M, (W, H), flags=cv2.INTER_LINEAR, borderMode=cv2.BORDER_REFLECT).astype(np.float32)
    dx, dy = ZC[0] + (DOOR[0] - ZC[0]) * z, ZC[1] + (DOOR[1] - ZC[1]) * z

    # aranyfény a 16-os ajtón (bekapcsol, aztán lélegzik)
    on = ease_out(prog(t, 0.8, 1.6))
    pulse = 0.72 + 0.28 * math.sin((t - 1.6) * 2 * math.pi / 1.8)
    g = on * pulse
    if g > 0:
        gl = np.zeros((H, W, 3), np.float32)
        cv2.ellipse(gl, (int(dx), int(dy)), (int(135 * z), int(145 * z)), 0, 0, 360, (90, 190, 255), -1, cv2.LINE_AA)
        gl = cv2.GaussianBlur(gl, (0, 0), 55 * z)
        img = 255 - (255 - img) * (1 - gl / 255 * 1.15 * g)   # screen

    # sötétítés a szövegek mögött
    img = img * (1 - SHADE) + SHADE_COL * SHADE

    # hó
    snow = np.zeros((H, W), np.float32)
    for x0, y0, r, sp, ph, a in FL:
        yy = (y0 + sp * t * 1.0 + 0) % (2 * H) - H * 0.0
        yy = (y0 + sp * t) % (H + 40) - 20
        xx = x0 + 18 * math.sin(t * 0.9 + ph)
        cv2.circle(snow, (int(xx), int(yy)), int(r), a, -1, cv2.LINE_AA)
    snow = cv2.GaussianBlur(snow, (0, 0), 1.6)[..., None]
    img = img * (1 - snow * 0.8) + 250 * snow * 0.8

    # csillanások
    sp_lay = np.zeros((H, W, 3), np.float32)
    for (sx, sy, s, ph) in SP:
        a = on * max(0.0, math.sin(t * 2.6 + ph)) ** 2
        star(sp_lay, ZC[0] + (sx - ZC[0]) * z, ZC[1] + (sy - ZC[1]) * z, s * (0.7 + 0.3 * a), a)
    img = 255 - (255 - img) * (1 - sp_lay / 255)

    # szövegek
    p = ease_out(prog(t, 0.10, 0.50)); x, y, *_ = BOX['pill']; over(img, LAY['pill'], x, y - 30 * (1 - p), p)
    for k, a0 in (('h1a', 0.25), ('h1b', 0.42)):
        q = prog(t, a0, a0 + 0.55); x, y, *_ = BOX[k]
        over(img, LAY[k], x, y + 60 * (1 - back(q, 1.2)), ease_out(q))
    q = prog(t, 1.25, 1.85); x, y, *_ = BOX['card']
    over(img, LAY['card'], x, y + 70 * (1 - back(q, 1.1)), ease_out(q))
    q = prog(t, 1.95, 2.40); x, y, *_ = BOX['cta']
    sc = 0.75 + 0.25 * back(q, 2.2) if q < 1 else 1.0
    for tp in (4.3, 7.0, 9.7, 12.4):  # egy-egy "rúgás", hogy odanézzenek
        u = prog(t, tp, tp + 0.45)
        if 0 < u < 1: sc *= 1 + 0.06 * math.sin(u * math.pi)
    over(img, LAY['cta'], x, y, ease_out(q), sc)
    q = ease_out(prog(t, 2.25, 2.70)); x, y, *_ = BOX['url']; over(img, LAY['url'], x, y + 16 * (1 - q), q)
    return np.clip(img, 0, 255).astype(np.uint8)


if __name__ == '__main__':
    import sys
    if sys.argv[1:] and sys.argv[1] == 'stills':
        for t in (0.6, 1.4, 2.2, 5.0, 7.9):
            cv2.imwrite(f'/tmp/story/s_{t}.jpg', frame(t), [cv2.IMWRITE_JPEG_QUALITY, 90])
        raise SystemExit
    out = '/tmp/story/vadvirag-adventi-story.mp4'
    enc = subprocess.Popen(['ffmpeg', '-v', 'error', '-y', '-f', 'rawvideo', '-pix_fmt', 'bgr24', '-s', f'{W}x{H}', '-r', str(FPS), '-i', '-',
                            '-c:v', 'libx264', '-preset', 'veryfast', '-crf', '17', '-pix_fmt', 'yuv420p', '-movflags', '+faststart', out + '.tmp.mp4'],
                           stdin=subprocess.PIPE)
    n = int(DUR * FPS)
    for i in range(n):
        enc.stdin.write(frame(i / FPS).tobytes())
    enc.stdin.close(); enc.wait()
    assert enc.returncode == 0
    os.replace(out + '.tmp.mp4', out)
    cv2.imwrite('/tmp/story/vadvirag-adventi-story.jpg', frame(14.9), [cv2.IMWRITE_JPEG_QUALITY, 93])
    print('kész', n)
