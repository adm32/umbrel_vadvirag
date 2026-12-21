import os
import numpy as np, cv2, sys
LOOKS = {   # BGR szorzók: árnyék / csúcsfény
    'rony': dict(sh=(.9, .86, 1.03), hi=(.97, 1.0, 1.015)),
    'rick': dict(sh=(1.06, .87, .99), hi=(.97, 1.0, 1.015)),
}
def grade(src, dst, look, seed):
    rng = np.random.default_rng(seed)
    im = cv2.imread(src).astype(np.float32) / 255; H, W = im.shape[:2]; s = max(W, H) / 1920
    L = lambda x: x @ np.array([.114, .587, .299], np.float32)
    # 1) fénydiffúzió a világos részeken (arany, króm, fények, bőr)
    hi = np.clip((L(im) - .6) / .4, 0, 1)[..., None] * im
    bloom = cv2.GaussianBlur(hi, (0, 0), 14 * s) * .14 + cv2.GaussianBlur(hi, (0, 0), 55 * s) * .5
    im = 1 - (1 - im) * (1 - bloom * .32)
    # 2) lágy „orton” fény: a grafika és a fotó szélei összeolvadnak
    bl = cv2.GaussianBlur(im, (0, 0), 5 * s)
    soft = np.where(bl < .5, 2 * im * bl + im * im * (1 - 2 * bl), 2 * im * (1 - bl) + np.sqrt(np.clip(im, 0, 1)) * (2 * bl - 1))
    im = im * .92 + soft * .08
    # 3) színkorrekció: osztott tónusozás és enyhe S-görbe
    lum = L(im)[..., None]; lk = LOOKS[look]
    wsh = (1 - lum) ** 1.6; whi = lum ** 2
    im = im * (1 + (np.array(lk['sh']) - 1) * wsh) * (1 + (np.array(lk['hi']) - 1) * whi)
    ss = im * im * (3 - 2 * im); im = im * .82 + ss * .18; im = np.clip((im - .012) / .988, 0, 1)
    g = L(im)[..., None]; im = g + (im - g) * .97              # egy hajszálnyi telítettség-csökkentés
    # 4) finom vignetta
    yy, xx = np.mgrid[0:H, 0:W].astype(np.float32)
    r = np.hypot((xx - W / 2) / (W / 2), (yy - H / 2) / (H / 2))
    im *= (1 - .16 * np.clip(r - .45, 0, 1) ** 1.5)[..., None]
    # 5) textúra: halvány vászon + filmszemcse (a középtónusokban erősebb)
    small = rng.normal(0, 1, (H // 2 + 1, W // 2 + 1)).astype(np.float32)
    canvas = cv2.resize(cv2.GaussianBlur(small, (0, 0), 1.1), (W, H), interpolation=cv2.INTER_CUBIC)
    canvas /= canvas.std() + 1e-6
    lum0 = L(np.clip(im, 0, 1)); im *= (1 + .006 * canvas * (1 - .6 * lum0))[..., None]
    grain = cv2.GaussianBlur(rng.normal(0, 1, (H, W)).astype(np.float32), (0, 0), .65); grain /= grain.std() + 1e-6
    lum = L(np.clip(im, 0, 1))
    im += (grain * .011 * (.4 + 2.4 * lum * (1 - lum)))[..., None]
    cv2.imwrite(dst, (np.clip(im, 0, 1) * 255 + .5).astype(np.uint8))
if __name__ == '__main__':
    os.chdir(os.path.dirname(os.path.abspath(__file__)))
    for n, look, seed in (('rony-allo', 'rony', 1), ('rony-fekvo', 'rony', 2), ('mr-rick-allo', 'rick', 3), ('mr-rick-fekvo', 'rick', 4)):
        if os.path.exists(f'out-{n}.png'): grade(f'out-{n}.png', f'final-{n}.png', look, seed); print(n)
