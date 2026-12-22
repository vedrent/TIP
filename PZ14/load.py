from concurrent.futures import ThreadPoolExecutor
import http.client,time,json,sys,math
def load(path,count=240):
 def worker(_):
  c=http.client.HTTPConnection('127.0.0.1',8080,timeout=10)
  result=[]
  for j in range(count//8):
   start=time.perf_counter()
   try:
    c.request('GET',path);r=c.getresponse();data=r.read();ok=r.status==200 and len(json.loads(data))==20
   except Exception:ok=False
   result.append(((time.perf_counter()-start)*1000,ok))
  c.close();return result
 start=time.perf_counter()
 with ThreadPoolExecutor(8) as ex:rows=sum(ex.map(worker,range(8)),[])
 duration=time.perf_counter()-start
 times=sorted(t for t,_ in rows)
 return [round(count/duration,1),round(times[math.ceil(.95*count)-1],2),round(times[math.ceil(.99*count)-1],2),round(100*sum(not ok for t,ok in rows)/count,2)]

if __name__ == "__main__":
    page = "offset=40000" if sys.argv[1] == "before" else "before=10001"
    for query in [page, "ids=" + ",".join(map(str, range(1,21)))]:
        path = "/api/v1/notes?" + query
        load(path, 32)
        print(query, load(path))
