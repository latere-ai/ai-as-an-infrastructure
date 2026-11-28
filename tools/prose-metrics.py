"""Per-chapter prose counts for the English tree, as a way to compare chapters.

Usage, from the repository root:

    python3 tools/prose-metrics.py            # every chapter
    python3 tools/prose-metrics.py practice   # one part

Columns: W prose words; wps words per sentence; conn connectives (because, so
that, however, for example ...) per 1,000 words; num numerals per 100 words;
imp percent of sentences that open with a command; neg negations per 1,000
words; semi semicolons per 1,000 words; short percent of sentences of nine
words or fewer; enum percent of sentences with four or more commas; bul percent
of lines that are list items; tbl table rows; heads headings.

Code, display math, tables, and dated blocks are left out of the prose counts.
The numbers show where a chapter stands next to the others. They do not say
whether it explains anything; CONVENTIONS.md does.
"""
import re, sys, pathlib
root = pathlib.Path('.')
part = sys.argv[1] if len(sys.argv) > 1 else '*'
def strip(text):
    text = re.sub(r'^:::+ \{\.callout-note \.dated\}\n.*?\n:::+$', '', text, flags=re.S | re.M)
    out=[]; infence=False
    for ln in text.split('\n'):
        if ln.startswith('```'):
            infence = not infence; continue
        if infence: continue
        out.append(ln)
    return out
CONN = re.compile(r'\b(because|since|so that|therefore|thus|hence|however|for example|for instance|suppose|consider|which means|that is why|as a result|but)\b', re.I)
IMPER = re.compile(r'^(Do not|Don\'t|Use|Keep|Record|Pin|Store|Treat|Report|Measure|Make|Give|Show|Bind|Persist|Enforce|Reject|Require|Separate|Run|Set|Start|Choose|Prefer|Avoid|Never|Always|Check|Test|Log|Version|Track|Add|Put|Name|State|Define|Compare|Hold|Write|Read|Build|Assign|Limit|Cap|Validate|Verify|Ensure|Apply|Attach|Emit|Expose|Fail|Return|Route|Scope)\b')
NEG = re.compile(r'\b(is not|are not|does not|do not|cannot|not a|not an|rather than|instead of|, not )\b', re.I)
rows=[]
for f in sorted((root/'en').glob(part + '/[0-9]*.qmd')):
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
