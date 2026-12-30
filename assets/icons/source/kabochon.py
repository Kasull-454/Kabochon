# Simbolo dell'icona Kabochon: le finestre squadrate di niri, in colonne affiancate, e dentro di
# loro come un'unica immagine una gemma a cabochon oblunga, un cerchio visto di traverso / un
# occhio inclinato, spezzata dalle fessure tra le finestre.
# Centro 512,512, sta nel quadrato 170–854. Scrive il path del gruppo `glyph` dei modelli Chiyuki.
# Uso: kabochon.py <uscita.path> <variante: negativo|foro|sbirciata> [chiave=valore ...]
import sys
from shapely import affinity
from shapely.geometry import Point, box
from shapely.ops import unary_union

cx = cy = 512
P = dict(gap=26, rx=8, frame=30, inset=22, a=318, b=168, tilt=-30, shine=1)
var = sys.argv[2]
for a in sys.argv[3:]:
    k, v = a.split('='); P[k] = float(v)
g = P['gap']
LO, HI = 170, 854


def win(x0, y0, x1, y1, r=None):
    """Una finestra squadrata: rettangolo con angoli appena smussati."""
    r = P['rx'] if r is None else r
    return box(x0 + r, y0 + r, x1 - r, y1 - r).buffer(r, 16) if r else box(x0, y0, x1, y1)


def columns(widths, stacks, x0=LO, top=LO + 60, bot=HI - 60):
    """Colonne di niri da sinistra a destra: widths in px, stacks = frazioni dove la colonna è
    divisa in finestre impilate (lista vuota = una sola finestra)."""
    out, x = [], x0
    for w, st in zip(widths, stacks):
        cuts = [top] + [top + (bot - top) * f for f in st] + [bot]
        for i in range(len(cuts) - 1):
            ya = cuts[i] + (g / 2 if i else 0)
            yb = cuts[i + 1] - (g / 2 if i < len(cuts) - 2 else 0)
            out.append((x, ya, x + w, yb))
        x += w + g
    return out


def gem(scale=1.0):
    """Il cabochon visto di traverso: un'ellisse inclinata."""
    e = affinity.scale(Point(0, 0).buffer(1, 128), P['a'] * scale, P['b'] * scale)
    return affinity.translate(affinity.rotate(e, P['tilt'], origin=(0, 0)), cx, cy)


def shine(s=1.0):
    """Il riflesso sulla cupola: un ovale piccolo verso l'alto a sinistra della gemma."""
    o = affinity.scale(Point(0, 0).buffer(1, 64), 56 * s, 22 * s)
    return affinity.translate(affinity.rotate(o, P['tilt'], origin=(0, 0)), cx - 36 * s, cy - 62 * s)


def framed(rects):
    """Finestre come cornici, con dentro ciascuna (dopo un margine) il suo pezzo di gemma."""
    frames, pieces = [], []
    f = P['frame']
    for r in rects:
        o = win(*r)
        i = box(r[0] + f, r[1] + f, r[2] - f, r[3] - f)
        frames.append(o.difference(i))
        pieces.append(gem().intersection(i.buffer(-P['inset'], join_style=2)))
    shape = unary_union(frames + pieces)
    return shape.difference(shine()) if P['shine'] else shape


W = HI - LO


def inlaid(rects, ring=0.84, hole_only=False):
    """Finestre piene; la gemma scavata attraverso tutte. Con hole_only resta solo il foro e il
    riflesso; altrimenti dentro il foro c'è il cabochon, con un alone sottile intorno, spezzato
    anche lui dalle fessure."""
    wins = [win(*r) for r in rects]

    def clean(p, r=5, small=400):
        # stonda gli spigoli vivi dei pezzi e butta le schegge troppo piccole per leggersi
        p = p.buffer(-r, 16).buffer(r, 16)
        return unary_union([q for q in getattr(p, 'geoms', [p]) if q.area > small])

    cut = [clean(w.difference(gem())) for w in wins]
    if hole_only:
        return unary_union(cut + [shine(0.9).intersection(w) for w in wins])
    # solco di larghezza costante intorno al cabochon (con P['halo']), se no in proporzione
    stone = gem().buffer(-P['halo'], 128) if P.get('halo') else gem(ring)
    if P['shine']:
        stone = stone.difference(shine(ring))
    return unary_union(cut + [clean(stone.intersection(w)) for w in wins])


if var == 'negativo':
    # tre colonne, la prima e l'ultima con due finestre impilate; il cabochon incassato
    shape = inlaid(columns([200, W - 400 - 2 * g, 200], [[0.5], [], [0.38]]))
elif var == 'foro':
    # le stesse finestre, ma la gemma è solo il foro, con il riflesso che galleggia dentro
    shape = inlaid(columns([200, W - 400 - 2 * g, 200], [[0.5], [], [0.38]]), hole_only=True)
elif var == 'sbirciata':
    # come in niri: la colonna a fuoco al centro, larga, e le vicine che sbirciano dai bordi
    # la gemma è più lunga, così le sue punte entrano davvero nelle finestre ai bordi
    P.update(a=P.get('sa', 348), b=P.get('sb', 174), halo=P.get('halo', 26))
    # le finestre impilate si dividono lontano dalle punte della gemma, che restano intere
    shape = inlaid(columns([110, W - 220 - 2 * g, 110], [[0.28], [], [0.74]]))
elif var == 'cornici':
    # (scartata) finestre come cornici con dentro il pezzo di gemma
    shape = framed(columns([200, W - 400 - 2 * g, 200], [[0.5], [], [0.38]]))
else:
    sys.exit('variante sconosciuta: ' + var)

shape = shape.intersection(box(LO, LO, HI, HI))


def r2d(c):
    pts = list(c.coords)[:-1]
    return "M" + " L".join(f"{x:.1f},{y:.1f}" for x, y in pts) + " Z"


gs = [p for p in getattr(shape, 'geoms', [shape]) if p.area > 60]
open(sys.argv[1], 'w').write(" ".join(
    r2d(p.exterior) + " " + " ".join(r2d(h) for h in p.interiors) for p in gs))
print(var, len(gs), "pezzi", [round(b) for b in shape.bounds])
