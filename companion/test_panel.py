"""Run against the Linux console build. A mock game feed exercises the served panel."""
import subprocess, socket, threading, time, urllib.request, json, sys, urllib.error

own = dict(id=1,x=0,y=3000,z=0)
foe = dict(id=2,cls="Aircraft",x=27780,y=4267,z=0,hdg=270,spd=220,live=True,age=0.1)
server = socket.socket()
server.bind(("127.0.0.1", 0))
server.listen()
def radar():
    conn,_ = server.accept()
    with conn:
        for tick in range(90):
            f=dict(v=2,t=tick/10,selfId=1,friendly=[own],hostile=[foe])
            try: conn.sendall((json.dumps(f)+"\n").encode())
            except OSError: break
            time.sleep(.10)
threading.Thread(target=radar,daemon=True).start()
p=subprocess.Popen([sys.argv[1],"-panel","-no-open","-port",str(server.getsockname()[1])],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
try:
    url=p.stderr.readline().split()[-1]
    with urllib.request.urlopen(url,timeout=4) as res:
        assert 'OVERLORD' in res.read().decode()
        assert "frame-ancestors 'none'" in res.headers["Content-Security-Policy"]
    for file in ("ui.css","ui.js"):
        with urllib.request.urlopen(url+file,timeout=4) as res: assert len(res.read())>100
    with urllib.request.urlopen(url+"state",timeout=4) as res: state=json.load(res); assert state["range"]==55 and state["audioEnabled"] is True
    origin=url.split("/",3)[0]+"//"+url.split("/",3)[2]
    h={"Origin":origin,"Content-Type":"application/json"}
    for i in range(40):
        with urllib.request.urlopen(url+"state",timeout=4) as res: state=json.load(res)
        if state["calls"]: break
        time.sleep(.15)
    assert state["feed"]=="live"
    assert state["calls"][0]["bearing"]=="090"
    assert state["calls"][0]["distance"]==15
    with urllib.request.urlopen(urllib.request.Request(url+"settings",b'{"range":35}',h),timeout=4) as res: assert res.status==204
    with urllib.request.urlopen(url+"state",timeout=4) as res: assert json.load(res)["range"]==35
    with urllib.request.urlopen(urllib.request.Request(url+"audio",b'{"enabled":true,"volume":27,"test":true}',h),timeout=4) as res: assert res.status==204
    with urllib.request.urlopen(url+"state",timeout=4) as res:
        audio=json.load(res); assert audio["audioEnabled"] is True and audio["volume"]==27
    with urllib.request.urlopen(urllib.request.Request(url+"demo",b"{}",h),timeout=4) as res: assert res.status==204
    for target,headers,data in [(origin+"/state",{},None),(url+"settings",{**h,"Origin":"http://example.test"},b'{"range":12}')]:
        try: urllib.request.urlopen(urllib.request.Request(target,data,headers),timeout=4)
        except urllib.error.HTTPError as e: assert e.code==404
        else: raise AssertionError("access should have been rejected")
    with urllib.request.urlopen(urllib.request.Request(url+"stop",b"{}",h),timeout=4) as res: assert res.status==204
    assert p.wait(timeout=4)==0
    print("OK: HTML/CSS/JS, live radar event, range change, origin scope, clean stop")
finally:
    if p.poll() is None: p.kill();p.wait()
