import json,os,re,sys
c=sys.argv[1]; T=os.path.dirname(os.path.abspath(__file__))+'/'; R=os.path.abspath(T+'../../..')+'/'; en=json.load(open(T+'en.json')); d={}
rows={}
for f in(c+'1.txt',c+'2.txt'):
    for l in open(T+f,encoding='utf-8'):
        l=l.rstrip('\n'); k,_,v=l.partition(' '); rows[int(k)]=v
assert sorted(rows)==list(range(len(en))),set(range(len(en)))-set(rows)
ws=lambda s:(re.match(r'\s*',s)[0],re.search(r'\s*$',s)[0])
for i,e in enumerate(en):
    a,b=ws(e); d[e]=a+rows[i].strip()+b
for l in open(T+c+'3.tsv',encoding='utf-8'):
    l=l.rstrip('\n'); k,v=l.split('\t'); d[k]=v
d['Search…']='Suchen …' if c=='de' else d.get('Search…')
bad=0
for k,v in d.items():
    t=lambda s:sorted(re.findall(r'<[^>]+>',s))
    if t(k)!=t(v): bad+=1; print('ZNACZNIKI',k[:70],'|',set(t(k))^set(t(v)))
    if not v.strip(): bad+=1; print('PUSTE',k)
js="PakerJezyk('%s',%s);\n"%(c,json.dumps(d,ensure_ascii=False,indent=0))

for r in('debloat-pro','phone-backup'):
    os.makedirs(f'{R}{r}/jezyki',exist_ok=True); open(f'{R}{r}/jezyki/{c}.js','w',encoding='utf-8').write(js)
print(len(d),'tekstów, błędy',bad)
