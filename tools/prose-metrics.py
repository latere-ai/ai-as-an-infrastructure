import re, sys, pathlib, json
root = pathlib.Path(sys.argv[1])
def strip(text):
    out=[]; lines=text.split('\n'); i=0; infence=False
    for ln in lines:
        if ln.startswith('```'):
            infence = not infence; continue
        if infence: continue
        out.append(ln)
    return out
CONN = re.compile(r'\b(because|since|so that|therefore|thus|hence|however|for example|for instance|suppose|consider|which means|that is why|as a result|but)\b', re.I)
IMPER = re.compile(r'^(Do not|Don\'t|Use|Keep|Record|Pin|Store|Treat|Report|Measure|Make|Give|Show|Bind|Persist|Enforce|Reject|Require|Separate|Run|Set|Start|Choose|Prefer|Avoid|Never|Always|Check|Test|Log|Version|Track|Add|Put|Name|State|Define|Compare|Hold|Write|Read|Build|Assign|Limit|Cap|Validate|Verify|Ensure|Apply|Attach|Emit|Expose|Fail|Return|Route|Scope)\b')
NEG = re.compile(r'\b(is not|are not|does not|do not|cannot|not a|not an|rather than|instead of|, not )\b', re.I)
rows=[]
for f in sorted((root/'en').glob('*/[0-9]*.qmd')):
    L = strip(f.read_text())
    prose=[]; bullets=0; table=0; heads=0
    para=[]
    paras=[]
    for ln in L:
        s=ln.strip()
        if not s:
            if para: paras.append(' '.join(para)); para=[]
            continue
        if s.startswith('#'): heads+=1; continue
        if s.startswith('|'): table+=1; continue
        if s.startswith(':::') or s.startswith('//|') or s.startswith('$$'): continue
        if re.match(r'^(\-|\*|\d+\.)\s', s): bullets+=1; 
        para.append(s)
    if para: paras.append(' '.join(para))
    text=' '.join(paras)
    text=re.sub(r'\[@[^\]]+\]','',text); text=re.sub(r'\$[^$]+\$','X',text)
    words=text.split(); W=len(words)
    sents=[s for s in re.split(r'(?<=[.!?])\s+(?=[A-Z“"`])', text) if len(s.split())>2]
    S=len(sents)
    nums=len(re.findall(r'(?<![A-Za-z@\-])\d[\d,.]*', text))
    conn=len(CONN.findall(text))
    imper=sum(1 for s in sents if IMPER.match(s))
    neg=len(NEG.findall(text))
    semi=text.count(';')
    short=sum(1 for s in sents if len(s.split())<=9)
    enum=sum(1 for s in sents if s.count(',')>=4)
    rows.append(dict(f=str(f.relative_to(root/'en')),W=W,wps=round(W/max(S,1),1),bul=round(100*bullets/max(len(L),1),1),tbl=table,
      conn=round(1000*conn/W,1),num=round(100*nums/W,2),imp=round(100*imper/max(S,1),1),neg=round(1000*neg/W,1),semi=round(1000*semi/W,1),
      short=round(100*short/max(S,1),1),enum=round(100*enum/max(S,1),1),heads=heads))
hdr=['f','W','wps','conn','num','imp','neg','semi','short','enum','bul','tbl','heads']
print('\t'.join(hdr))
for r in rows: print('\t'.join(str(r[h]) for h in hdr))
json.dump(rows, open(sys.argv[2],'w'))
