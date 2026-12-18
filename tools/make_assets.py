#!/usr/bin/env python3
"""Generate logo.svg, print.png and demo.gif with PIL (deterministic)."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ASSETS = os.path.join(ROOT, "assets")
ACCENT = "#f87171"
VARIANT = "mosaic"
TITLE = 'Future of Work Scenarios'
SUB = 'A mosaic of occupations: which tiles automation can actually move.'
DATA = [('Care worker', 81.1), ('Teacher', 79.9), ('Electrician', 71.0), ('Graphic designer', 63.2), ('Truck driver', 38.7), ('Data entry clerk', 20.1)]
def rgb(h): return tuple(int(h[i:i+2], 16) for i in (1, 3, 5))
ACC = rgb(ACCENT); BG = (7, 11, 20); PANEL = (17, 24, 39); TEXT = (241, 245, 249); MUTED = (148, 163, 184)
def font(size, bold=False):
    for p in ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",):
        if os.path.exists(p): return ImageFont.truetype(p, size)
    return ImageFont.load_default()
def hero(d, x, y, s):
    # variant motif, echoing the web hero
    if VARIANT == "vault":
        d.rounded_rectangle([x+40*s, y+30*s, x+210*s, y+190*s], 22*s, outline=ACC, width=max(2,int(4*s)), fill=PANEL)
        d.ellipse([x+88*s, y+72*s, x+162*s, y+146*s], outline=ACC, width=max(2,int(6*s)))
        d.ellipse([x+117*s, y+101*s, x+133*s, y+117*s], fill=ACC)
        for i in range(6):
            d.rounded_rectangle([x+(48+i*28)*s, y+2*s, x+(60+i*28)*s, y+28*s], 4*s, fill=ACC)
            d.rounded_rectangle([x+(48+i*28)*s, y+192*s, x+(60+i*28)*s, y+218*s], 4*s, fill=ACC)
    elif VARIANT == "mirror":
        d.rounded_rectangle([x+8*s, y+20*s, x+112*s, y+200*s], 16*s, outline=ACC, width=max(2,int(4*s)), fill=PANEL)
        d.rounded_rectangle([x+142*s, y+20*s, x+246*s, y+200*s], 16*s, outline=ACC, width=max(2,int(4*s)), fill=PANEL)
        for yy in range(30, 200, 18): d.line([x+127*s, y+yy*s, x+127*s, y+(yy+9)*s], fill=ACC, width=max(2,int(3*s)))
        d.ellipse([x+42*s, y+55*s, x+80*s, y+93*s], fill=ACC)
        d.ellipse([x+176*s, y+55*s, x+214*s, y+93*s], outline=ACC, width=max(2,int(5*s)))
    elif VARIANT == "wave":
        import math
        pts = [(x+(8+i*15)*s, y+(110+62*math.sin(i*1.15))*s) for i in range(17)]
        d.line([x+4*s, y+110*s, x+252*s, y+110*s], fill=(51,65,85), width=2)
        d.line(pts, fill=ACC, width=max(2,int(6*s)), joint="curve")
        d.ellipse([x+196*s, y+34*s, x+220*s, y+58*s], fill=ACC)
    elif VARIANT == "line":
        d.rounded_rectangle([x+4*s, y+126*s, x+252*s, y+158*s], 16*s, outline=ACC, width=max(2,int(4*s)), fill=PANEL)
        for i in range(6):
            cx = x+(30+i*40)*s
            d.ellipse([cx-18*s, y+74*s, cx+18*s, y+110*s], outline=ACC, width=max(2,int(5*s)), fill=PANEL)
            d.ellipse([cx-5*s, y+87*s, cx+5*s, y+97*s], fill=ACC)
        d.rounded_rectangle([x+92*s, y+22*s, x+164*s, y+60*s], 10*s, fill=ACC)
    elif VARIANT == "layers":
        for i, h in enumerate([76, 120, 60, 146, 96, 128]):
            d.rounded_rectangle([x+(18+i*38)*s, y+(168-h)*s, x+(44+i*38)*s, y+168*s], 6*s, fill=ACC)
        for yy in (182, 200, 216): d.line([x+4*s, y+yy*s, x+252*s, y+yy*s], fill=ACC, width=max(2,int(3*s)))
    elif VARIANT == "route":
        pts = [(x+30*s,y+188*s),(x+90*s,y+138*s),(x+138*s,y+148*s),(x+188*s,y+86*s),(x+228*s,y+38*s)]
        d.line(pts, fill=ACC, width=max(2,int(6*s)), joint="curve")
        for px, py in pts: d.ellipse([px-14*s, py-14*s, px+14*s, py+14*s], outline=ACC, width=max(2,int(5*s)), fill=PANEL)
    elif VARIANT == "mosaic":
        cells = [(10,14,110,76),(130,14,60,76),(200,14,50,46),(200,70,50,56),(10,100,66,110),(86,100,100,62),(196,136,54,74),(86,172,100,38)]
        for i,(cx,cy,w,h) in enumerate(cells):
            d.rounded_rectangle([x+cx*s,y+cy*s,x+(cx+w)*s,y+(cy+h)*s],10*s,fill=ACC if i%2==0 else PANEL,outline=ACC,width=2)
    elif VARIANT == "commons":
        import math
        for i in range(8):
            ang = i*math.pi/4; px = x+(128+92*math.cos(ang))*s; py = y+(110+82*math.sin(ang))*s
            d.line([x+128*s,y+110*s,px,py], fill=ACC, width=2)
            d.ellipse([px-14*s,py-14*s,px+14*s,py+14*s], outline=ACC, width=max(2,int(4*s)), fill=PANEL)
        d.ellipse([x+102*s,y+84*s,x+154*s,y+136*s], fill=ACC)
    else:  # fan
        for i in range(6):
            yy = y+(24+i*36)*s
            d.line([(x+20*s,y+110*s),(x+120*s,y+110*s),(x+170*s,yy),(x+238*s,yy)], fill=ACC, width=max(2,int((6-i*.7)*s)), joint="curve")
            d.ellipse([x+232*s,yy-7*s,x+246*s,yy+7*s], fill=ACC)
        d.ellipse([x+8*s,y+98*s,x+32*s,y+122*s], fill=ACC)
def frame(progress=1.0, w=1200, h=750):
    img = Image.new("RGB", (w, h), BG); d = ImageDraw.Draw(img, "RGBA")
    for i in range(28):
        d.ellipse([w-420+i*14, -320+i*12, w+180-i*6, 260-i*4], fill=ACC+(7,))
    d.rounded_rectangle([44, 40, 250, 84], 22, outline=ACC, width=2, fill=PANEL)
    d.text((66, 50), "ARA 2056", font=font(24, True), fill=ACC)
    d.text((44, 104), TITLE, font=font(46, True), fill=TEXT)
    d.text((44, 164), SUB[:74], font=font(23), fill=MUTED)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        bx = w-300+i*84
        d.rounded_rectangle([bx, 44, bx+70, 88], 22, fill=ACC if i == 0 else PANEL, outline=ACC, width=2)
        d.text((bx+18, 54), lab, font=font(22, True), fill=(6,18,26) if i == 0 else TEXT)
    d.rounded_rectangle([44, 224, 470, 560], 26, fill=PANEL, outline=(255,255,255,40), width=2)
    hero(d, 128, 268, 1.12)
    avg = sum(v for _, v in DATA)/len(DATA)
    d.text((44, 584), "%.1f" % (avg*progress), font=font(64, True), fill=ACC)
    d.text((44, 660), "average score · demo 2026-12-18", font=font(21), fill=MUTED)
    for i, (name, val) in enumerate(DATA):
        y = 224+i*86
        d.rounded_rectangle([506, y, w-44, y+72], 18, fill=PANEL, outline=(255,255,255,36), width=2)
        d.text((530, y+12), name[:30], font=font(24, True), fill=TEXT)
        d.text((w-150, y+10), "%.1f" % (val*progress), font=font(30, True), fill=ACC)
        d.rounded_rectangle([530, y+50, w-70, y+60], 5, fill=(255,255,255,28))
        d.rounded_rectangle([530, y+50, 530+max(12,(w-600)*val/100*progress), y+60], 5, fill=ACC)
    return img
def main():
    os.makedirs(ASSETS, exist_ok=True)
    logo = ('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 260 220">'
            '<rect width="260" height="220" rx="36" fill="#070b14"/>')
    img = Image.new("RGB", (520, 440), BG); d = ImageDraw.Draw(img, "RGBA"); hero(d, 0, 0, 2.0)
    img.save(os.path.join(ASSETS, "_logo_tmp.png"))
    # logo.svg: simple accent emblem + number (kept textual/deterministic)
    logo += ('<circle cx="130" cy="96" r="52" fill="none" stroke="' + ACCENT + '" stroke-width="10"/>'
             '<circle cx="130" cy="96" r="15" fill="' + ACCENT + '"/>'
             '<text x="130" y="196" text-anchor="middle" font-family="sans-serif" font-size="34" font-weight="bold" fill="' + ACCENT + '">2056</text></svg>\n')
    with open(os.path.join(ASSETS, "logo.svg"), "w", encoding="utf-8") as f: f.write(logo)
    os.remove(os.path.join(ASSETS, "_logo_tmp.png"))
    frame(1.0).save(os.path.join(ASSETS, "print.png"))
    frames = [frame(p/11, 900, 562) for p in range(1, 13)]
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets written to", ASSETS)
if __name__ == "__main__":
    main()
