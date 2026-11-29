"""真实 HTTP 和 MySQL 集成测试。使用独立运行标识，保留有订单的测试记录。"""
import concurrent.futures
import csv
import datetime
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import threading
import time
import urllib.error
import urllib.parse
import urllib.request

ROOT = Path(__file__).resolve().parent
BASE = os.environ.get("TEST_BASE_URL", "http://127.0.0.1:8080")
RUN = "Q" + datetime.datetime.now().strftime("%y%m%d%H%M%S")
cases, events, concurrency, verification = [], [], {}, []
created = []

def call(method, path, payload=None):
    body = None if payload is None else json.dumps(payload).encode()
    request = urllib.request.Request(BASE + path, data=body, method=method, headers={"Content-Type": "application/json"})
    start = time.perf_counter()
    try:
        with urllib.request.urlopen(request, timeout=30) as response:
            status, raw = response.status, response.read()
    except urllib.error.HTTPError as response:
        status, raw = response.code, response.read()
    except (TimeoutError, OSError) as error:
        return {"status": 0, "body": {"error": type(error).__name__}, "ms": (time.perf_counter()-start)*1000}
    return {"status": status, "body": json.loads(raw) if raw else {}, "ms": (time.perf_counter()-start)*1000}

def data(path):
    response = call("GET", path)
    assert response["status"] == 200, response
    return response["body"]["data"]

def query(path, **params):
    return path + "?" + urllib.parse.urlencode(params)

def check(id, module, purpose, expected, actual, passed, operation=""):
    row = {"id": id, "module": module, "purpose": purpose, "precondition": RUN + " isolated fixture",
           "input_operation": operation or purpose, "expected": expected,
           "actual": json.dumps(actual, ensure_ascii=False), "status": "PASS" if passed else "FAIL",
           "evidence": "logs/integration-tests.txt"}
    cases.append(row)
    print(json.dumps(row, ensure_ascii=False), flush=True)
    return passed

def train(suffix, seats, price=1000, route="main"):
    id = RUN + "-" + suffix
    payload = {"id": id, "from_station": RUN+"-"+route+"东", "to_station": RUN+"-"+route+"北",
               "price_cents": price, "total_seats": seats}
    response = call("POST", "/api/trains", payload)
    assert response["status"] == 201, response
    created.append(id)
    return id

def purchase(id, quantity, user="user", asynchronous=False):
    return call("POST", "/api/trains/"+id+"/purchase"+("/async" if asynchronous else ""),
                {"user_id": RUN+"-"+user, "quantity": quantity})

def cancel(order, user=None):
    return call("POST", "/api/orders/"+order["order_no"]+"/cancel", {"user_id": user or order["user_id"]})

def sql(text):
    env = dict(os.environ)
    env["MYSQL_PWD"] = env.get("MYSQL_PASSWORD", "")
    address = env.get("MYSQL_ADDR", "127.0.0.1:3306")
    host, port = address.rsplit(":", 1)
    args = [shutil.which("mysql.exe") or "mysql", "--batch", "--skip-column-names", "--host="+host,
            "--port="+port, "--user="+env["MYSQL_USER"], "train_ticket_app", "--execute="+text]
    result = subprocess.run(args, capture_output=True, env=env, check=False)
    if result.returncode:
        raise RuntimeError("MySQL verification failed (diagnostic suppressed to protect credentials)")
    return result.stdout.decode("utf-8", errors="replace").strip()

def snapshot(id):
    # 所有 SQL 字面量来自本脚本生成的 ASCII 运行标识。
    assert id.startswith(RUN+"-") and all(c.isalnum() or c=="-" for c in id)
    text = f"""
SELECT JSON_OBJECT(
'initial',t.total_seats,'available',t.available_seats,
'orders',(SELECT COUNT(*) FROM orders o WHERE o.train_id=t.id),
'active_orders',(SELECT COUNT(*) FROM orders o WHERE o.train_id=t.id AND status='SUCCESS'),
'active_quantity',(SELECT COALESCE(SUM(quantity),0) FROM orders o WHERE o.train_id=t.id AND status='SUCCESS'),
'cancelled_orders',(SELECT COUNT(*) FROM orders o WHERE o.train_id=t.id AND status='CANCELLED'),
'allocations',(SELECT COUNT(*) FROM seat_allocations a WHERE a.train_id=t.id),
'distinct_seats',(SELECT COUNT(DISTINCT seat_no) FROM seat_allocations a WHERE a.train_id=t.id),
'invalid_seats',(SELECT COUNT(*) FROM seat_allocations a WHERE a.train_id=t.id AND (seat_no<1 OR seat_no>t.total_seats)),
'logs',(SELECT COUNT(*) FROM purchase_logs p WHERE p.train_id=t.id),
'logged_quantity',(SELECT COALESCE(SUM(quantity),0) FROM purchase_logs p WHERE p.train_id=t.id)
) FROM trains t WHERE t.id='{id}';
"""
    value = json.loads(sql(text))
    value["duplicate_seats"] = value["allocations"]-value["distinct_seats"]
    value["consistent"] = (0 <= value["available"] <= value["initial"] and
                           value["initial"]-value["available"] == value["active_quantity"] == value["allocations"] and
                           value["duplicate_seats"] == 0 and value["invalid_seats"] == 0)
    verification.append({"train": id, **value})
    return value

def await_task(id):
    deadline = time.monotonic()+35
    observed = []
    while time.monotonic()<deadline:
        task = data("/api/tasks/"+str(id))
        if not observed or observed[-1] != task["status"]:
            observed.append(task["status"])
        if task["status"] in ("completed","failed"):
            return task, observed
        time.sleep(0.02)
    return {"status":"unfinished"}, observed

def concurrent_purchases(id, quantities, asynchronous=False):
    count = len(quantities)
    barrier = threading.Barrier(count)
    def send(index):
        barrier.wait(timeout=10)
        return purchase(id, quantities[index], "C"+str(index), asynchronous)
    start = time.perf_counter()
    with concurrent.futures.ThreadPoolExecutor(max_workers=count) as pool:
        responses = list(pool.map(send, range(count)))
    elapsed = (time.perf_counter()-start)*1000
    stats = {"requests":count, "accepted":0, "success":0, "insufficient":0, "rejected":0,
             "timeout_or_network":0, "other":0, "unfinished":0, "tasks_completed":0, "tasks_failed":0,
             "total_ms":round(elapsed,3)}
    orders = []
    for response in responses:
        status = response["status"]
        if status == 0:
            stats["timeout_or_network"] += 1
        elif asynchronous and status == 202:
            stats["accepted"] += 1
            task, observed = await_task(response["body"]["task_id"])
            events.append({"task_id":task.get("id"),"observed":observed,"final":task["status"]})
            if task["status"] == "completed":
                stats["success"] += 1
                stats["tasks_completed"] += 1
                orders.append(data("/api/orders/"+task["result_ref"]))
            elif task["status"] == "failed":
                stats["tasks_failed"] += 1
                if "余票不足" in task.get("error",""):
                    stats["insufficient"] += 1
                else:
                    stats["other"] += 1
            else:
                stats["unfinished"] += 1
        elif status == 201:
            stats["accepted"] += 1
            stats["success"] += 1
            orders.append(response["body"]["data"])
        elif status == 409:
            stats["accepted"] += 1
            stats["insufficient"] += 1
        elif status == 503:
            stats["rejected"] += 1
        else:
            stats["other"] += 1
    timings = sorted(r["ms"] for r in responses)
    stats["response_ms"] = {"min":round(timings[0],3),"median":round(statistics.median(timings),3),
                            "p95":round(timings[max(0, int(len(timings)*0.95)-1)],3),"max":round(timings[-1],3)}
    stats["settled_total_ms"] = round((time.perf_counter()-start)*1000,3)
    stats["database"] = snapshot(id)
    return stats, orders

def main():
    runtime = data("/api/visualization/runtime")
    check("ENV-RUNTIME","Runtime","当前服务调度配置","3 Workers, capacity=8",
          {"workers":runtime["worker_count"],"queue_capacity":runtime["queue"]["queue"]["capacity"]},
          runtime["worker_count"]==3 and runtime["queue"]["queue"]["capacity"]==8)

    one = train("INDEX1",3,route="shared")
    two = train("INDEX2",3,route="shared")
    prefix = RUN+"-shared"
    before = data(query("/api/stations/suggest",prefix=prefix))
    check("TR-10a","Trie","新增站点索引","new stations present",before, set(before)=={prefix+"东",prefix+"北"})
    patch = call("PATCH","/api/trains/"+one,{"from_station":RUN+"-changed东"})
    modified = data(query("/api/stations/suggest",prefix=RUN+"-changed"))
    check("TR-10b","Trie","修改站点索引","new name present",modified,patch["status"]==200 and modified==[RUN+"-changed东"])
    removed = call("DELETE","/api/trains/"+one)
    shared = data(query("/api/stations/suggest",prefix=prefix))
    changed = data(query("/api/stations/suggest",prefix=RUN+"-changed"))
    check("TR-10c","Trie","删除保留共用站点","shared stations retained; changed gone",
          {"shared":shared,"removed":changed},removed["status"]==204 and len(shared)==2 and changed==[])
    call("DELETE","/api/trains/"+two)
    gone = data(query("/api/stations/suggest",prefix=prefix))
    check("TR-10d","Trie","最后一个引用删除","no stations",gone,gone==[])
    events.append({"cleanup":"deleted only "+one+" and "+two+" through API; no orders"})
    for limit in [0,-1,51,"bad"]:
        response=call("GET",query("/api/stations/suggest",prefix=prefix,limit=limit))
        check("TR-09-"+str(limit),"Trie","非法 limit","HTTP 400",response,response["status"]==400)
    rows = [(8800,12),(12000,48),(6500,8),(9500,32),(5000,5),(7500,65),(4500,0),(15000,10)]
    route = RUN+"-heap"
    for i,(price,seats) in enumerate(rows,1):
        id=train("T%02d"%i,max(1,seats),price,route="heap")
        if seats==0:
            assert purchase(id,1,"soldout")["status"]==201
    for id,strategy,k,want in [
        ("HP-03","price",3,["T05","T03","T06"]),("HP-04","seats",3,["T06","T02","T04"]),
        ("HP-05","price",1,["T05"]),("HP-06","seats",1,["T06"]),
        ("HP-07","price",10,["T05","T03","T06","T01","T04","T02","T08"]),
    ]:
        result=data(query("/api/trains/recommend",**{"from":route+"东","to":route+"北","strategy":strategy,"k":k}))
        actual=[row["id"].split("-")[-1] for row in result]
        check(id,"Heap","独立路线推荐",want,actual,actual==want,strategy+" K="+str(k))
    for strategy in ["price","seats"]:
        tieA=train("A",4,2222,route="tie")
        tieB=train("B",4,2222,route="tie")
        tied=data(query("/api/trains/recommend",**{"from":RUN+"-tie东","to":RUN+"-tie北","strategy":strategy,"k":3}))
        ids=[row["id"] for row in tied]
        check("HP-08-"+strategy,"Heap","同值按ID升序",[tieA,tieB],ids,ids==[tieA,tieB])
        # 两个策略复用前一组记录。
        if strategy=="price":
            break
    tied=data(query("/api/trains/recommend",**{"from":RUN+"-tie东","strategy":"seats","k":3}))
    check("HP-08-seats","Heap","同余票按ID升序",[tieA,tieB],[r["id"] for r in tied],[r["id"] for r in tied]==[tieA,tieB])
    empty=data(query("/api/trains/recommend",**{"from":RUN+"-absent","k":3}))
    check("HP-09","Heap","空候选","[]",empty,empty==[])
    for id,params in [("zero",{"k":0}),("negative",{"k":-1}),("large",{"k":51}),("text",{"k":"bad"}),("strategy",{"strategy":"unsupported"})]:
        response=call("GET",query("/api/trains/recommend",**params))
        check("HP-10-"+id,"Heap","非法推荐参数","HTTP 400",response,response["status"]==400)

    id=train("BITMAP",10,1234,route="bitmap")
    first=purchase(id,3,"bitmap1")
    a=first["body"]["data"]
    state=snapshot(id)
    check("BM-10a","Bitmap","购买3张","seats 1,2,3 amount3702 available7",
          {"order":a,"database":state},first["status"]==201 and a["seat_numbers"]==[1,2,3] and a["total_amount_cents"]==3702 and state["available"]==7 and state["consistent"])
    second=purchase(id,2,"bitmap2")["body"]["data"]
    check("BM-10b","Bitmap","再购买2张","seats 4,5",second,second["seat_numbers"]==[4,5])
    before=snapshot(id);failure=purchase(id,6,"bitmap3");after=snapshot(id)
    check("BM-08-DB","Bitmap","失败无部分分配","HTTP409 identical DB",
          {"status":failure["status"],"before":before,"after":after},failure["status"]==409 and before==after)
    invalidOwner=cancel(a,RUN+"-wrong")
    check("ORDER-OWNER","Order","退票归属校验","HTTP404 inventory unchanged",invalidOwner,invalidOwner["status"]==404 and snapshot(id)==after)
    refund=cancel(a);state=snapshot(id)
    check("BM-11","Bitmap","整单退票","CANCELLED available8 allocation2",{"response":refund,"database":state},
          refund["status"]==200 and refund["body"]["data"]["status"]=="CANCELLED" and state["available"]==8 and state["allocations"]==2 and state["consistent"])
    third=purchase(id,3,"bitmap4")["body"]["data"]
    check("BM-12","Bitmap","重新利用释放座位","seats 1,2,3",third,third["seat_numbers"]==[1,2,3])
    before=snapshot(id);again=cancel(a);after=snapshot(id)
    check("BM-13","Bitmap","重复退票","same inventory before/after",{"response":again,"before":before,"after":after},again["status"]==200 and before==after)

    asyncid=train("ASYNC",4,2500,route="async")
    accepted=purchase(asyncid,2,"async",True)
    assert accepted["status"]==202,accepted
    task,observed=await_task(accepted["body"]["task_id"])
    order=data("/api/orders/"+task["result_ref"]) if task["status"]=="completed" else {}
    state=snapshot(asyncid)
    check("AS-15","Async","HTTP任务到订单","202 completed amount5000 seats1,2 available2",
          {"accepted":accepted,"task":task,"observed":observed,"order":order,"database":state},
          task["status"]=="completed" and order.get("total_amount_cents")==5000 and order.get("seat_numbers")==[1,2] and state["consistent"])

    for suffix,asynchronous in [("SYNC100",False),("ASYNC100",True)]:
        id=train(suffix,10,100,route=suffix)
        result,orders=concurrent_purchases(id,[1]*100,asynchronous)
        concurrency["C-01-"+suffix]={"train":id,**result}
        check("C-01-"+suffix,"Concurrency","100请求竞争10座","success10 insufficient90 consistent",result,
              result["success"]==10 and result["insufficient"]==90 and result["other"]==0 and result["timeout_or_network"]==0 and result["rejected"]==0 and result["unfinished"]==0 and result["database"]["consistent"])
    id=train("BATCH",30,100,route="batch")
    quantities=[1,2,3,4,5,6,7,8,9,10]*2
    result,orders=concurrent_purchases(id,quantities)
    concurrency["C-02"]={"train":id,**result}
    valid=all(len(o["seat_numbers"])==o["quantity"] and len(set(o["seat_numbers"]))==o["quantity"] for o in orders)
    check("C-02","Concurrency","并发批量购票","atomic quantities and consistent",result,valid and result["database"]["consistent"] and result["other"]==0)
    id=train("REFUND",10,100,route="refund")
    a=purchase(id,3,"refund")["body"]["data"]
    with concurrent.futures.ThreadPoolExecutor(max_workers=20) as pool:
        responses=list(pool.map(lambda _:cancel(a),range(20)))
    state=snapshot(id)
    result={"requests":20,"http200":sum(r["status"]==200 for r in responses),"database":state}
    concurrency["C-03"]={"train":id,**result}
    check("C-03","Concurrency","20次重复退票","20 HTTP200 available10 allocations0",result,result["http200"]==20 and state["available"]==10 and state["allocations"]==0 and state["consistent"])
    repurchase=purchase(id,3,"refund2")["body"]["data"]
    before=snapshot(id);cancel(a);after=snapshot(id)
    concurrency["C-04"]={"train":id,"seats":repurchase["seat_numbers"],"database":after}
    check("C-04","Concurrency","退票再购旧请求隔离","seats1,2,3 unchanged after old cancellation",concurrency["C-04"],repurchase["seat_numbers"]==[1,2,3] and before==after)

    fixture=train("CRUD",3,route="crud")
    existing=data("/api/trains/"+fixture)
    for label,method,path,payload,want in [
        ("duplicate","POST","/api/trains",{"id":fixture,"from_station":"A","to_station":"B","price_cents":100,"total_seats":1},409),
        ("price","POST","/api/trains",{"id":RUN+"-BADP","from_station":"A","to_station":"B","price_cents":-1,"total_seats":1},400),
        ("capacity","POST","/api/trains",{"id":RUN+"-BADC","from_station":"A","to_station":"B","price_cents":100,"total_seats":-1},400),
        ("missing-order","GET","/api/orders/"+RUN+"-MISSING",None,404),
        ("missing-task","GET","/api/tasks/18446744073709551615",None,404),
        ("invalid-task","GET","/api/tasks/bad",None,400),
        ("update","PATCH","/api/trains/"+fixture,{"price_cents":200},200),
        ("delete-associated","DELETE","/api/trains/"+asyncid,None,409),
    ]:
        response=call(method,path,payload)
        check("BIZ-"+label,"Business",label,"HTTP"+str(want),response,response["status"]==want)
    for n in [0,-1,11]:
        response=purchase(fixture,n,"invalid")
        check("BIZ-quantity"+str(n),"Business","非法购买数量","HTTP400",response,response["status"]==400)
    queried=data(query("/api/trains",**{"from":existing["from_station"],"to":existing["to_station"]}))
    check("BIZ-route","Business","线路筛选",[fixture],[t["id"] for t in queried],[t["id"] for t in queried]==[fixture])
    userOrders=data(query("/api/orders",user_id=order["user_id"]))
    check("BIZ-user-orders","Business","用户订单查询","one actual order",[o["order_no"] for o in userOrders],len(userOrders)==1 and userOrders[0]["order_no"]==order["order_no"])
    response=call("DELETE","/api/trains/"+fixture)
    check("BIZ-delete-empty","Business","删除空车次","HTTP204",response,response["status"]==204)
    events.append({"cleanup":"deleted only current-run no-order CRUD and index fixtures; retained all orders and other test trains"})
    print("RUN",RUN,flush=True)

try:
    main()
finally:
    ROOT.mkdir(exist_ok=True)
    (ROOT/"integration-results.json").write_text(json.dumps({"run":RUN,"cases":cases,"events":events,"created_trains":created},ensure_ascii=False,indent=2),encoding="utf-8")
    (ROOT/"CONCURRENCY_RESULTS.json").write_text(json.dumps({"run":RUN,"results":concurrency},ensure_ascii=False,indent=2),encoding="utf-8")
    (ROOT/"database/verification-results.txt").write_text(json.dumps(verification,ensure_ascii=False,indent=2),encoding="utf-8")
if any(c["status"]!="PASS" for c in cases):
    raise SystemExit(1)
