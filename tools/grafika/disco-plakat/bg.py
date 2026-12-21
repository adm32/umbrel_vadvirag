import os
import numpy as np, cv2
def screen(a, b): return 255 - (255 - a) * (255 - b) / 255
def make_bg(W, H, seed, out, calm=None, warm=(0.5, 0.42)):
    """Mélypiros, arany bokeh-háttér csillanásokkal. calm: (x0,y0,x1,y1) ahol kevesebb a fény (szöveg mögött)."""
    rng = np.random.default_rng(seed)
    yy, xx = np.mgrid[0:H, 0:W].astype(np.float32)
    d = np.hypot((xx - W * warm[0]) / (W * .7), (yy - H * warm[1]) / (H * .75))
    c0, c1, c2 = np.array([24, 12, 158.]), np.array([10, 3, 88.]), np.array([4, 1, 24.])   # BGR
    t1 = np.clip(d / .55, 0, 1)[..., None]; t2 = np.clip((d - .55) / .6, 0, 1)[..., None]
    img = c0 * (1 - t1) + c1 * t1; img = img * (1 - t2) + c2 * t2
    # néhány meleg, narancsos folt
    for _ in range(5):
        x, y, r = rng.uniform(0, W), rng.uniform(0, H), rng.uniform(.18, .35) * max(W, H)
        g = np.exp(-((xx - x) ** 2 + (yy - y) ** 2) / (2 * r * r))[..., None]
        img = img + g * np.array([6, 16, 70.]) * rng.uniform(.3, .6)
    img = img.clip(0, 255)
    calmm = np.ones((H, W), np.float32)
    if calm:
        x0, y0, x1, y1 = calm; m = np.zeros((H, W), np.float32); m[int(y0):int(y1), int(x0):int(x1)] = 1
        calmm = 1 - .55 * cv2.GaussianBlur(m, (0, 0), 60)
    cols = [(40, 160, 250), (90, 205, 255), (45, 45, 225), (30, 120, 245), (165, 228, 255), (60, 175, 255)]
    def layer(n, rmin, rmax, blur, amin, amax, ring=False):
        L = np.zeros((H, W, 3), np.float32)
        for _ in range(n):
            x, y, r = rng.uniform(-40, W + 40), rng.uniform(-40, H + 40), rng.uniform(rmin, rmax)
            c = np.array(cols[rng.integers(len(cols))], np.float32) * rng.uniform(amin, amax)
            cv2.circle(L, (int(x), int(y)), int(r), (c * .75).tolist(), -1, cv2.LINE_AA)
            if ring: cv2.circle(L, (int(x), int(y)), int(r), c.tolist(), max(1, int(r * .08)), cv2.LINE_AA)
        return cv2.GaussianBlur(L, (0, 0), blur)
    s = max(W, H) / 1920
    for args in ((int(22 * s * s + 12), 50 * s, 120 * s, 16 * s, .07, .2, False), (int(60 * s + 18), 12 * s, 40 * s, 2 * s, .22, .62, True), (int(120 * s + 30), 2 * s, 6 * s, 1.2, .55, 1., False)):
        img = screen(img, layer(*args) * calmm[..., None])
    # csillanások: fénykereszt fénykoronával
    G = np.zeros((H, W, 3), np.float32)
    for _ in range(int(16 * s + 6)):
        x, y = rng.uniform(0, W), rng.uniform(0, H)
        if calm and calm[0] < x < calm[2] and calm[1] < y < calm[3] and rng.random() < .75: continue
        L = rng.uniform(30, 110) * s; c = np.array([175, 230, 255.]) * rng.uniform(.6, 1)
        for ang, ln in ((0, L), (90, L), (45, L * .35), (135, L * .35)):
            dx, dy = np.cos(np.radians(ang)), np.sin(np.radians(ang))
            for k in range(14):
                f = k / 14; seg = ln * (1 - f)
                cv2.line(G, (int(x - dx * seg), int(y - dy * seg)), (int(x + dx * seg), int(y + dy * seg)), (c * (.07 + .05 * f)).tolist(), 1, cv2.LINE_AA)
        cv2.circle(G, (int(x), int(y)), int(3 * s + 1), (c * 1.2).tolist(), -1, cv2.LINE_AA)
    G = G * 1.5 + cv2.GaussianBlur(G, (0, 0), 6 * s) * 3
    img = screen(img, cv2.GaussianBlur(G, (0, 0), .7).clip(0, 255))
    # szélek sötétítése
    v = 1 - .45 * np.clip(np.hypot((xx - W / 2) / (W * .62), (yy - H / 2) / (H * .62)) - .55, 0, 1)
    img = (img * v[..., None]).clip(0, 255).astype(np.uint8)
    cv2.imwrite(out, img)
if __name__ == '__main__':
    os.chdir(os.path.dirname(os.path.abspath(__file__)))
    make_bg(1080, 1350, 3, 'bg-p.png', calm=(60, 120, 1020, 560))
    make_bg(1920, 1005, 5, 'bg-l.png', calm=(240, 120, 1160, 880), warm=(.4, .45))
