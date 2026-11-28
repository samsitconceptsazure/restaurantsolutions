import urllib.request as u,json,os,time,uuid
base='http://localhost:8080'
def req(path,method='GET',data=None,key='',expected=200):
    from urllib.error import HTTPError
    try:
        with u.urlopen(u.Request(base+path,data=None if data is None else json.dumps(data).encode(),headers={'Content-Type':'application/json','X-Lab-Key':key},method=method),timeout=15) as r:
            assert r.status==expected; raw=r.read(); return json.loads(raw) if raw else None
    except HTTPError as e:
        assert e.code==expected,(e.code,expected,e.read()); return None
for _ in range(60):
    try: req('/health'); break
    except Exception: time.sleep(2)
else: raise RuntimeError('not ready')
w=os.environ['WAITER_KEY']; k=os.environ['KITCHEN_KEY']; menu=req('/api/menu'); assert menu
id=str(uuid.uuid4()); order={'id':id,'tableNo':1,'items':[{'menuId':menu[0]['id'],'quantity':2}]}
req('/api/orders','POST',order,expected=401)
for _ in range(2): req('/api/orders','POST',order,w)
rows=[x for x in req('/api/orders',key=w) if x['id']==id]; assert len(rows)==1 and rows[0]['total']==2*menu[0]['price']
req('/api/orders/'+id,'PATCH',{'expected':'New','next':'Ready'},k,400)
for a,b,key in [('New','Preparing',k),('Preparing','Ready',k),('Ready','Served',w)]: req('/api/orders/'+id,'PATCH',{'expected':a,'next':b},key)
assert next(x for x in req('/api/orders',key=w) if x['id']==id)['status']=='Served'
print('Smoke tests passed')
