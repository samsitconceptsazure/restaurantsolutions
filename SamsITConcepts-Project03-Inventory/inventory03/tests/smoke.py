import json,os,uuid,urllib.request,urllib.error
base='http://localhost:8080'
def req(path,body=None,key=None,expected=200):
    headers={'Content-Type':'application/json'}
    if key: headers['X-Lab-Key']=key
    r=urllib.request.Request(base+path,data=None if body is None else json.dumps(body).encode(),headers=headers)
    try: response=urllib.request.urlopen(r,timeout=15)
    except urllib.error.HTTPError as e: response=e
    assert response.status==expected,(response.status,response.read())
    return json.load(response)
def stock(): return next(p['stock'] for p in req('/api/products') if p['sku']=='SKU001')
k=os.environ['WRITE_KEY']; before=stock(); m={'id':str(uuid.uuid4()),'sku':'SKU001','delta':1,'reason':'Smoke receipt'}
req('/api/movements',m,expected=401);req('/api/movements',m,k);req('/api/movements',m,k);assert stock()==before+1
req('/api/movements',{**m,'delta':2},k,409)
req('/api/movements',{**m,'id':str(uuid.uuid4()),'delta':-1,'reason':'Smoke reversal'},k);assert stock()==before
print('Smoke tests passed; audit entries retained')
