#!/usr/bin/env python3
"""Rebuild the application-local Board Sans sample. No system font installation."""
from pathlib import Path
from argparse import ArgumentParser
from hashlib import sha256
from urllib.request import urlopen
from fontTools import subset
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont
from fontTools import __version__ as ftversion
import json
ROOT=Path(__file__).resolve().parent
REV="d50d12f162efc7bde4ce60f64b03949c56c9f317"
URL=f"https://raw.githubusercontent.com/google/fonts/{REV}/ofl/inter/Inter%5Bopsz,wght%5D.ttf"
SHA="29160a80ff49ddcab2c97711247e08b1fab27a484a329ce8b813d820dc559031"
RANGES=((0x0020,0x007e),(0x00a0,0x017f),(0x01fa,0x01ff),(0x02b0,0x02ff),(0x0300,0x036f),(0x0400,0x045f),(0x2000,0x206f),(0x20a0,0x20cf),(0x2190,0x2199))
EXTRAS="−×÷≈≠≤≥∞●○✓•™℃℉№KÅ"
FAMILY="Board Sans"
def main():
 ap=ArgumentParser();ap.add_argument("--source",type=Path);ap.add_argument("--out",type=Path,default=ROOT/"BoardSans.ttf");args=ap.parse_args()
 if ftversion!="4.61.1":raise SystemExit(f"Rebuild uses fonttools==4.61.1, found {ftversion}")
 if args.source: data=args.source.read_bytes()
 else: data=urlopen(URL,timeout=75).read()
 assert sha256(data).hexdigest()==SHA,"upstream hash mismatch"
 import io
 f=TTFont(io.BytesIO(data),recalcTimestamp=False)
 # Fix optical size at the upstream text design (14); keep one real continuous weight axis.
 codepoints={i for lo,hi in RANGES for i in range(lo,hi+1)}|set(map(ord,EXTRAS))
 o=subset.Options();o.layout_features="ccmp locl rvrn liga rlig clig calt kern mark mkmk tnum pnum zero".split();o.name_IDs=["*"];o.name_languages=["*"];o.name_legacy=True;o.notdef_outline=True
 ss=subset.Subsetter(options=o);ss.populate(unicodes=codepoints);ss.subset(f)
 instantiateVariableFont(f,{"opsz":14},inplace=True)
 n=f["name"]; ren={1:FAMILY,2:"Regular",3:"ScriptBoard: Board Sans: Preview 1.0",4:"Board Sans Regular",6:"BoardSans-Regular",16:FAMILY,17:"Regular",25:"BoardSans"}
 psids={i.postscriptNameID for i in f["fvar"].instances if i.postscriptNameID!=65535}
 for record in n.names:
  text=record.toUnicode(); repl=ren.get(record.nameID, text.replace("Inter","BoardSans") if record.nameID in psids else text)
  if repl!=text:record.string=repl.encode(record.getEncoding())
 for i,v in ren.items():n.setName(v,i,3,1,0x409)
 args.out.parent.mkdir(parents=True,exist_ok=True);f.save(args.out);a=TTFont(args.out)
 assert [x.axisTag for x in a["fvar"].axes]==["wght"];assert a["name"].getDebugName(13) and a["name"].getDebugName(14)
 assert a["name"].getDebugName(1)==FAMILY and a["name"].getDebugName(6)=="BoardSans-Regular"
 cm=a.getBestCmap();assert all(ord(c) in cm for c in "ScriptBoard09:38РусскийÉé→…−")
 assert all(ord(c) not in cm for c in "汉漢国语한국日本فارسی")
 feat={r.FeatureTag for r in a["GSUB"].table.FeatureList.FeatureRecord};assert {"tnum","calt"}<=feat
 print(json.dumps({"upstream_bytes":len(data),"output_bytes":args.out.stat().st_size,"sha256":sha256(args.out.read_bytes()).hexdigest(),"mapped_codepoints":len(cm),"glyphs":len(a.getGlyphOrder()),"axis":"wght 100..900","opsz":14,"fonttools":ftversion},indent=2))
if __name__=="__main__":main()
