import os
import numpy as np, cv2
def screen(a, b): return 255 - (255 - a) * (255 - b) / 255
def seq_bg(W, H, seed, out, glow=(.5, .5), calm=None):
    """Sötét lila-fekete flitteres háttér átlós, csillogó sávokkal (a régi Mr. Rick-plakát hangulata)."""
    rng = np.random.default_rng(seed)
    yy, xx = np.mgrid[0:H, 0:W].astype(np.float32)
    img = np.zeros((H, W, 3), np.float32) + np.array([13, 8, 14.])            # BGR, sötét szilva
    d = 17 * max(W, H) / 1920 + 4; r = d * .58
    th = np.radians(-38); per = d * 30
    noise = cv2.resize(rng.random((8, 8)).astype(np.float32), (W, H), interpolation=cv2.INTER_CUBIC)
    rows = int(H / (d * .866)) + 2
    for j in range(rows):
        y = j * d * .866; off = (d / 2) if j % 2 else 0
        for i in range(int(W / d) + 2):
            x = i * d + off - d / 2
            u = (x * np.cos(th) + y * np.sin(th)) / per + .18 * np.sin(y / H * 5.5 + seed) + .1 * np.sin(x / W * 4)
            band = .5 + .5 * np.sin(u * 2 * np.pi + seed)
            band = np.clip((band - .42) / .5, 0, 1) ** 1.8 * (.55 + .7 * noise[min(H - 1, int(y)), min(W - 1, max(0, int(x)))])
            k = band * rng.uniform(.55, 1.15)
            c = np.array([30, 18, 36.]) + np.array([88, 72, 128.]) * k        # sötét lila → rózsás levendula
            if rng.random() < .006 * (band + .1): c = np.array([150, 205, 245.])  # egy-egy villanó flitter
            cv2.circle(img, (int(x), int(y)), int(r), (c * (.35 + .65 * band)).tolist(), -1, cv2.LINE_AA)
            cv2.circle(img, (int(x), int(y)), int(r), (c * .25).tolist(), 1, cv2.LINE_AA)
            ang = rng.uniform(0, 6.28); cv2.circle(img, (int(x + np.cos(ang) * r * .3), int(y + np.sin(ang) * r * .3)), max(1, int(r * .26)), (c * (.4 + 1.1 * band * rng.uniform(.3, 1.2))).clip(0, 255).tolist(), -1, cv2.LINE_AA)
            cv2.circle(img, (int(x), int(y)), max(1, int(r * .16)), (10, 4, 10), -1, cv2.LINE_AA)
    img = cv2.GaussianBlur(img, (0, 0), .6)
    # magenta fény a fellépő mögött
    gx, gy = W * glow[0], H * glow[1]
    g = np.exp(-(((xx - gx) / (W * .38)) ** 2 + ((yy - gy) / (H * .42)) ** 2))[..., None]
    img = screen(img, g * np.array([62, 16, 100.]))
    # puha bokeh rózsaszín és arany pöttyökkel
    L = np.zeros((H, W, 3), np.float32)
    for _ in range(int(60 * max(W, H) / 1920)):
        x, y, rr = rng.uniform(0, W), rng.uniform(0, H), rng.uniform(6, 26) * max(W, H) / 1920
        c = np.array([(170, 120, 255), (90, 190, 255), (200, 150, 230)][rng.integers(3)], np.float32) * rng.uniform(.15, .45)
        cv2.circle(L, (int(x), int(y)), int(rr), c.tolist(), -1, cv2.LINE_AA)
    img = screen(img, cv2.GaussianBlur(L, (0, 0), 3))
    if calm:
        x0, y0, x1, y1 = calm; m = np.zeros((H, W), np.float32); m[int(y0):int(y1), int(x0):int(x1)] = 1
        img = img * (1 - .45 * cv2.GaussianBlur(m, (0, 0), 70))[..., None]
    v = 1 - .55 * np.clip(np.hypot((xx - W / 2) / (W * .6), (yy - H / 2) / (H * .6)) - .5, 0, 1)
    cv2.imwrite(out, (img * v[..., None]).clip(0, 255).astype(np.uint8))
if __name__ == '__main__':
    os.chdir(os.path.dirname(os.path.abspath(__file__)))
    seq_bg(1080, 1350, 3, 'bgr-p.png', glow=(.5, .55), calm=(60, 180, 1020, 520))
    seq_bg(1920, 1005, 5, 'bgr-l.png', glow=(.78, .45), calm=(220, 140, 1180, 900))
