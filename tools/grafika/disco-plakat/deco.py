import random, math
def fireworks(bursts, seed=1):
    """Arany tűzijáték-robbanások SVG-ben: (cx, cy, r) listából."""
    rnd = random.Random(seed); out = []
    for cx, cy, r in bursts:
        n = rnd.randint(34, 46); g = []
        for i in range(n):
            a = 2 * math.pi * i / n + rnd.uniform(-.05, .05); L = r * rnd.uniform(.55, 1)
            x1, y1 = cx + math.cos(a) * r * .14, cy + math.sin(a) * r * .14
            x2, y2 = cx + math.cos(a) * L, cy + math.sin(a) * L
            c = rnd.choice(['#ffe3a0', '#ffd06a', '#fff4d6', '#ffb347'])
            g.append(f'<line x1="{x1:.1f}" y1="{y1:.1f}" x2="{x2:.1f}" y2="{y2:.1f}" stroke="{c}" stroke-width="{rnd.uniform(1.4, 3):.1f}" stroke-linecap="round" opacity="{rnd.uniform(.45, .9):.2f}"/>')
            g.append(f'<circle cx="{x2:.1f}" cy="{y2:.1f}" r="{rnd.uniform(2, 4.5):.1f}" fill="#fff3d0"/>')
            if rnd.random() < .5:
                xm, ym = cx + math.cos(a) * L * 1.12, cy + math.sin(a) * L * 1.12
                g.append(f'<circle cx="{xm:.1f}" cy="{ym:.1f}" r="{rnd.uniform(1.2, 2.6):.1f}" fill="#ffd06a" opacity=".8"/>')
        out.append(f'<g filter="url(#fwGlow)" style="mix-blend-mode:screen">{"".join(g)}<circle cx="{cx}" cy="{cy}" r="{r*.1:.1f}" fill="#fff1c8" opacity=".55" filter="url(#soft)"/></g>')
    return ''.join(out)
def streamer(x0, y0, x1, y1, turns, rad, width, seed):
    """Csavarodó arany szalag: a szélessége és a fénye a fordulással változik."""
    rnd = random.Random(seed); N = int(turns * 40); pts = []
    L = math.hypot(x1 - x0, y1 - y0); ux, uy = (x1 - x0) / L, (y1 - y0) / L; px, py = -uy, ux
    for i in range(N + 1):
        t = i / N; ang = t * turns * 2 * math.pi + seed
        r = rad * (0.75 + 0.25 * math.sin(t * math.pi * 1.3 + seed))
        bx, by = x0 + (x1 - x0) * t, y0 + (y1 - y0) * t
        x = bx + px * math.sin(ang) * r + ux * math.cos(ang) * r * .55
        y = by + py * math.sin(ang) * r + uy * math.cos(ang) * r * .55
        pts.append((x, y, ang))
    g = []
    for (xa, ya, aa), (xb, yb, ab) in zip(pts, pts[1:]):
        f = abs(math.cos(aa)); w = width * (0.22 + 0.78 * f)
        lum = 0.5 + 0.5 * math.sin(aa)
        c1 = (255, int(205 + 45 * lum), int(110 + 120 * lum)); c0 = (int(150 + 60 * lum), int(95 + 60 * lum), int(20 + 30 * lum))
        col = tuple(int(c0[k] + (c1[k] - c0[k]) * f) for k in range(3))
        g.append(f'<line x1="{xa:.1f}" y1="{ya:.1f}" x2="{xb:.1f}" y2="{yb:.1f}" stroke="rgb{col}" stroke-width="{w:.1f}" stroke-linecap="round"/>')
    return f'<g filter="url(#stSh)">{"".join(g)}</g>'
def confetti(n, box, seed, blur=False, cols=None, avoid=()):
    rnd = random.Random(seed); x0, y0, x1, y1 = box; g = []
    for _ in range(n):
        x, y = rnd.uniform(x0, x1), rnd.uniform(y0, y1); w, h = rnd.uniform(6, 12), rnd.uniform(12, 24)
        if any(a <= x <= c and b <= y <= d for a, b, c, d in avoid): continue
        c = rnd.choice(cols or ['url(#goldS)', 'url(#goldS)', '#f4f1ea', '#e4313b', '#ffd06a'])
        g.append(f'<rect x="{-w/2:.1f}" y="{-h/2:.1f}" width="{w:.1f}" height="{h:.1f}" rx="1.5" fill="{c}" transform="translate({x:.0f},{y:.0f}) rotate({rnd.uniform(0,180):.0f}) skewX({rnd.uniform(-30,30):.0f})" opacity="{rnd.uniform(.7,1):.2f}"/>')
    return f'<g{" filter=\"url(#cblur)\"" if blur else ""}>{"".join(g)}</g>'

def sparkle(x, y, r):
    """Kis négyágú arany csillanás."""
    k = r * .22
    d = f"M{x},{y-r} Q{x+k},{y-k} {x+r},{y} Q{x+k},{y+k} {x},{y+r} Q{x-k},{y+k} {x-r},{y} Q{x-k},{y-k} {x},{y-r}Z"
    return f'<path d="{d}" fill="#fff1c4" filter="url(#spk)"/>'
