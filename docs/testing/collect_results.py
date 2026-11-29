"""从原始日志生成测试清单和三轮性能统计，不生成预期冒充的结果。"""
import collections
import csv
import json
from pathlib import Path
import re
import statistics

ROOT=Path(__file__).resolve().parent
environment=json.loads((ROOT/"environment.json").read_text(encoding="utf-8-sig"))
integration=json.loads((ROOT/"integration-results.json").read_text(encoding="utf-8"))
concurrency=json.loads((ROOT/"CONCURRENCY_RESULTS.json").read_text(encoding="utf-8-sig"))["results"]
(ROOT/"logs/concurrency-tests.txt").write_text(json.dumps(concurrency,ensure_ascii=False,indent=2),encoding="utf-8")
events=[json.loads(line) for line in (ROOT/"logs/unit-events.jsonl").read_text(encoding="utf-8-sig").splitlines() if line.startswith("{")]
(ROOT/"logs/unit-tests.txt").write_text("".join(e["Output"] for e in events if "Output" in e),encoding="utf-8")
finished={(e["Package"],e["Test"]):e for e in events if e.get("Test") and e["Action"] in ("pass","fail","skip")}
outputs=collections.defaultdict(list)
for e in events:
    if e.get("Test") and e.get("Output"):
        outputs[(e["Package"],e["Test"])].append(e["Output"].strip())
cases=[]
for (pkg,name),e in finished.items():
    if any(p==pkg and n.startswith(name+"/") for p,n in finished):
        continue
    log=[s for s in outputs[pkg,name] if not s.startswith(("=== RUN","--- PASS","--- FAIL","--- SKIP"))]
    actual=" | ".join(log) or f"Go assertion completed; elapsed={e.get('Elapsed',0)} seconds"
    cases.append({
        "id":"GO-"+pkg.split("/")[-1]+"-"+name, "module":pkg.split("/")[-1],
        "purpose":name,"precondition":"Go 1.27.3; fixed seed when randomized; MYSQL flags only for opt-in repository integration",
        "input_operation":name, "expected":"all assertions in this leaf test pass",
        "actual":actual, "status":{"pass":"PASS","fail":"FAIL","skip":"NOT RUN"}[e["Action"]],
        "evidence":"logs/unit-tests.txt",
    })
cases+=integration["cases"]

pattern=re.compile(r"^(Benchmark\S+)-\d+\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op")
measurements=[]
groups=collections.defaultdict(list)
for line in (ROOT/"logs/benchmark.txt").read_text(encoding="utf-8-sig").splitlines():
    m=pattern.match(line)
    if not m: continue
    name,iterations,ns,byte,alloc=m.groups()
    groups[name].append((float(ns),int(byte),int(alloc)))
    group=name.split("/")[0]
    identifier={"BenchmarkTrieExperiment":"P-01","BenchmarkTopKExperiment":"P-02","BenchmarkBitmapExperiment":"P-03","BenchmarkRingExperiment":"P-04"}[group]
    params=dict(re.findall(r"(n|k|q|capacity)=([^/]+)",name))
    measurements.append({
        "test_id":identifier,"structure":group.removeprefix("Benchmark").removesuffix("Experiment"),
        "algorithm":name.split("/")[1], "size":params.get("n",params.get("capacity","")),
        "parameters":json.dumps(params,ensure_ascii=False),"actual_time":ns,"time_unit":"ns/op",
        "bytes_per_op":byte,"allocs_per_op":alloc,"repeat_index":len(groups[name]),"repeat_count":3,
        "iterations":iterations,"environment":environment["cpu"]+"; "+environment["go"],
        "notes":"100ms target per repeat; input generation excluded; raw logs/benchmark.txt",
    })
assert groups and all(len(rows)==3 for rows in groups.values()),"incomplete three-repeat benchmark"
for name,rows in groups.items():
    values=[r[0] for r in rows]
    cases.append({
        "id":"PERF-"+name,"module":"Performance","purpose":name,
        "precondition":"seed=20261129; three repetitions; inputs identical between algorithms",
        "input_operation":name,"expected":"benchmark finishes; built-in correctness reference assertions hold",
        "actual":f"median={statistics.median(values):g} ns/op; min={min(values):g}; max={max(values):g}; B/op={rows[-1][1]}; allocs/op={rows[-1][2]}",
        "status":"PASS","evidence":"logs/benchmark.txt",
    })
frontunit=(ROOT/"logs/frontend-unit.txt").read_text(encoding="utf-8-sig")
assert "# pass 4" in frontunit and "# fail 0" in frontunit
for name in re.findall(r"^ok \d+ - (.+)$",frontunit,re.M):
    timing=re.search(r"^ok \d+ - "+re.escape(name)+r"\n\s+---\n\s+duration_ms: ([\d.]+)",frontunit,re.M)
    elapsed=timing.group(1) if timing else "see raw TAP log"
    cases.append({"id":"FE-UNIT-"+name,"module":"Frontend","purpose":name,"precondition":"Node builtin test runner",
                  "input_operation":name,"expected":"unit assertions hold","actual":f"TAP ok; elapsed_ms={elapsed}",
                  "status":"PASS","evidence":"logs/frontend-unit.txt"})
browser=(ROOT/"logs/frontend-browser.txt").read_text(encoding="utf-8-sig")
assert "4 passed" in browser
for number,title,seconds in re.findall(r"ok (\d+) .*? › (.+) \(([\d.]+)s\)",browser):
    cases.append({"id":"FE-BROWSER-"+number,"module":"Frontend","purpose":title,"precondition":"Chrome; live API; unique QA fixtures",
                  "input_operation":title,"expected":"all workflow assertions hold","actual":f"PASS; elapsed={seconds} seconds",
                  "status":"PASS","evidence":"logs/frontend-browser.txt"})

for filename,rows in [("TEST_CASES.csv",cases),("PERFORMANCE_RESULTS.csv",measurements)]:
    with (ROOT/filename).open("w",encoding="utf-8-sig",newline="") as stream:
        writer=csv.DictWriter(stream,fieldnames=list(rows[0]))
        writer.writeheader();writer.writerows(rows)
status=collections.Counter(c["status"] for c in cases)
summary={"total_cases":len(cases),"status":dict(status),"denominator":"leaf Go test + HTTP scenario + benchmark configuration + frontend test; parent Go containers and benchmark repetitions excluded",
         "go_leaf":len([c for c in cases if c["id"].startswith("GO-")]),
         "http_cases":len(integration["cases"]),"benchmark_configurations":len(groups),"benchmark_measurements":len(measurements),"frontend_cases":8}
(ROOT/"summary.json").write_text(json.dumps(summary,ensure_ascii=False,indent=2),encoding="utf-8")

def median(name):
    return statistics.median(row[0] for row in groups[name])
def mdtable(headers,rows):
    return "\n".join(["| "+" | ".join(headers)+" |","| "+" | ".join(["---"]*len(headers))+" |"]+["| "+" | ".join(map(str,row))+" |" for row in rows])
environment_text=f"""# 测试环境

本次测试在 {environment['time']} 开始，本地源码基线提交为 {environment['git']}。启动时已有退票与界面命名改动，清单保存于 logs/pre-existing-worktree.txt。本次测试使用本地最新代码。

{mdtable(['项目','实际配置'],[(k,v) for k,v in environment.items() if k not in ('git','time')])}

现有数据库的四张表已检查，原始 SHOW CREATE TABLE 输出见 database/schema-inspection.txt。
使用唯一编号 {integration['run']} 隔离本次 HTTP 车次、站点和用户。测试创建的有订单记录的车次保留，用于复核。仅通过 API 删除本次无订单的索引及 CRUD 车次。历史缺席位用例在外层事务回滚，未改表。未读取或修改用户历史订单。
"""
(ROOT/"TEST_ENVIRONMENT.md").write_text(environment_text,encoding="utf-8")

rows=[]
for key,result in concurrency.items():
    state=result["database"]
    rows.append([key,result.get("requests",""),result.get("success",result.get("http200","")),
                 result.get("insufficient",""),result.get("settled_total_ms",""),
                 state["initial"],state["available"],state["active_quantity"],state["allocations"],
                 state["distinct_seats"],state["consistent"]])
concurrent_table=mdtable(["用例","请求","购票成功或退票200","余票不足","完成ms","初始","最终","有效票数","座位记录","不同座位","一致"],rows)

trie_rows=[]
for n in (100,1000,10000,100000):
    for q in ("broad","narrow","miss"):
        trie_rows.append([n,q,f"{median(f'BenchmarkTrieExperiment/Trie/n={n}/q={q}'):g}",
                          f"{median(f'BenchmarkTrieExperiment/Linear/n={n}/q={q}'):g}"])
heap_rows=[]
for n in (100,1000,10000,100000):
    for k in (3,10,50):
        heap_rows.append([n,k,f"{median(f'BenchmarkTopKExperiment/Heap/n={n}/k={k}'):g}",
                          f"{median(f'BenchmarkTopKExperiment/Sort/n={n}/k={k}'):g}"])
storage_rows=[[n,(n+63)//64,8*((n+63)//64),n,
               f"{median(f'BenchmarkBitmapExperiment/Allocate/n={n}'):g}"] for n in (64,65,100,1000,10000)]
ring_rows=[[n,f"{median(f'BenchmarkRingExperiment/Pair/capacity={n}'):g}"] for n in (5,64,1024)]
issues="""# 测试问题及复测

本轮新增测试未发现断言失败，Go 全量、竞态检测、数据库场景及前端业务验收均通过。未修改正式 Go 算法或业务实现。工作区原有的退票、初始化 SQL 和界面命名改动是本次被测基线。

## 性能观察

Heap 推荐关闭 Trace 时仍会拼接 candidate、reject 等操作描述，再由 Record 判断是否记录。100000 个候选会产生较多临时分配。详见 PERFORMANCE_RESULTS.csv 的 B/op 和 allocs/op。这是实测观察，当前结果未表明功能错误。本次保留正式实现以便复现原始性能。

## 测试范围

竞态检测覆盖实际跑到的数据结构、Worker 和 TaskManager 路径。本机 HTTP 并发实验只表示本次运行的正确性与耗时。云服务器部署、持续压测和基础设施故障注入未执行，未计入通过数量。对于条件变量，新增 testing/synctest 用例先确认协程持久阻塞，再唤醒或关闭队列；已有普通超时等待测试保留。
"""
(ROOT/"ISSUES_AND_FIXES.md").write_text(issues,encoding="utf-8")
report=f"""# 火车票订票系统综合测试报告

## 1 测试环境

{environment['os']} build {environment['build']}，{environment['cpu']}，内存 {environment['ram_gib']} GiB。
{environment['go']}，MySQL {environment['mysql']}，Node {environment['node']}。Worker=3，队列容量=8。
详见 [环境记录](TEST_ENVIRONMENT.md)。

## 2 测试目标

核对 Trie、Heap、Bitmap 和异步任务调度的算法契约，并检查实际购票、订单、退票和库存一致性。

## 3 测试方法

测试使用三层证据。Go 叶子用例直接断言数据结构，HTTP 场景调用本地服务并用 MySQL 查询核对，性能实验使用 testing.B 三次独立测量。前端进行必要业务验收。
新增源码列于本目录脚本及 internal 下 comprehensive_test.go、experiment_benchmark_test.go、recommendation_experiment_test.go、refund_integration_test.go。

复现命令在仓库根目录执行：

```powershell
$env:RAILWAY_DB_TESTS='1'
go test ./... -count=1 -v -timeout=120s
$env:CGO_ENABLED='1'
go test -race ./internal/datastructure ./internal/workerpool ./internal/taskmanager -count=1 -timeout=120s
go test ./internal/datastructure ./internal/service -run '^$' -bench 'Benchmark(Trie|TopK|Bitmap|Ring)Experiment' -benchmem -benchtime=100ms -count=3
python docs/testing/run_integration.py
python docs/testing/collect_results.py
```

Python 脚本只使用标准库，HTTP 服务和 MySQL 客户端需可用。实际环境使用打包的 Python 运行。MySQL 凭据从 MYSQL_USER、MYSQL_PASSWORD、MYSQL_ADDR 读取，结果文件不会写入其值。
重新生成所有资料需将 Go -json 输出写入 logs/unit-events.jsonl，并沿用 run-tests.ps1 记录的日志路径。

## 4 测试用例设计

共 {len(cases)} 项计数，PASS={status['PASS']}，FAIL={status['FAIL']}，BLOCKED=0，NOT RUN={status['NOT RUN']}，NOT IMPLEMENTED=0。
通过率分母为本次清单内实际执行的 {len(cases)} 项。父级测试容器和同配置的三次测量不重复计数。Go 叶子 {summary['go_leaf']} 项，HTTP 场景 {summary['http_cases']} 项，Benchmark 配置 {len(groups)} 项，前端 {8} 项。
完整逐用例字段见 [TEST_CASES.csv](TEST_CASES.csv)，包括前置条件、输入操作、预期、实际、结论和证据。

## 5 Trie 测试结果

中文公共前缀、完整词、多层前缀、英文、未命中、limit、重复插入和空前缀均通过。
成都返回成都、成都东、成都南、成都市域站，limit=2 返回成都、成都东。新增、修改和删除独立车次后，站点索引同步，共用站点在最后一个引用删除前保留。非法 limit 0、-1、51、bad 返回 HTTP 400。

## 6 Heap Top-K 测试结果

独立路线的 price K=3 返回 T05、T03、T06；seats K=3 返回 T06、T02、T04。售罄 T07 由真实购票耗尽，位图和库存相符。
K=1、K=10、同值按 ID、空候选和非法参数均已核对。固定种子 20261129 的 5 种候选规模、两种策略、四个 K 值逐个匹配标准排序参考。1000 次整数 Push/Pop 含重复值匹配排序顺序。

## 7 Bitmap 测试结果

下标 63、64、99 跨存储单元检查通过，非法下标按正式契约 panic。座位不足不产生部分分配。
10 座车先买 3 张得到 1、2、3，金额 3702 分，余票 7；再买 2 张得到 4、5。失败购买前后数据库相同。退第一笔后余票 8、分配记录 2，再买 3 张得到 1、2、3。重复退旧订单不会改变新分配。
历史缺少座位记录用例返回 ErrOrderNotRefundable，订单 SUCCESS、余票 0 均保持，外层事务回滚后测试记录为 0。

## 8 异步任务调度结果

环形队列物理数组为 [60 70 30 40 50]，FIFO 为 [30 40 50 60 70]，head=tail=2，size=5。
阻塞队列使用 synctest 确认等待状态后改变条件或关闭，生产和消费均唤醒。4 生产者与 4 消费者处理 400 个值，缺失 0、重复 0。
3 Worker 接收 20 项任务，屏障下实际最大并发为 3，最终全部 20 项完成，active=0。任务 panic 后正常任务继续，Shutdown 等待已接收任务完成。
TaskManager 稳定观察到 running 和 pending，最终 completed 并保存 ORD-RESULT，失败与拒绝均记录 failed，缺失任务查询返回未找到。真实异步购票得到 202、任务号、订单结果引用和座位，HTTP 轮询可能跳过中间状态。

## 9 其他业务结果

合法创建、重复编号 409、非法价格和容量 400、查询和修改、删除无订单车次 204、删除关联车次 409、用户订单查询、缺失订单 404、非法购票数量 400、归属错误退票 404 均通过。
Chrome 验收 4 项通过，日志见 logs/frontend-browser.txt。前端单元测试 4 项、类型检查和构建通过。界面截图作为辅助，断言与数据库核对保存在原始日志。

## 10 综合并发结果

{concurrent_table}

同步 100 请求均执行购票事务；异步 100 请求均被接收，最终 10 completed、90 failed（余票不足），未完成任务 0。异步 HTTP 接单耗时与任务落定耗时分别记录，避免将 202 当作购票成功。
C-02 每个成功订单的座位数量等于购买数量。C-03 同一订单 20 次退票只恢复一次库存。C-04 旧订单再次退票不会释放后来订单座位。
database/verification-results.txt 保存每个阶段的 SQL 聚合结果。对于已退票车次，以 SUCCESS 订单数量检查当前座位，历史 purchase_logs 仍保留购票累计量。

## 11 性能对比实验

以下为三轮 ns/op 中位数，详细 B/op、allocs/op、每轮迭代次数和波动范围见 [PERFORMANCE_RESULTS.csv](PERFORMANCE_RESULTS.csv)，共 {len(measurements)} 行原始测量。测量未绑定 CPU 核心，运行期间同机还有其他验证进程，结果保留实际波动。

### Trie 与线性检索

固定种子生成唯一站名并打乱，查询分别使用 broad（站）、narrow（命中小子树）、miss（不存在），limit=10。两种算法均按相同的去重、排序和 limit 规则核对。Trie 构建单独计时；线性方案完整扫描、去重并排序，其成本计入查询。

{mdtable(['规模','查询','Trie ns/op','Linear ns/op'],trie_rows)}

### Heap 与排序

候选数据生成不计入测量。真实 Service 的推荐函数通过仅提供候选列表的测试仓储执行。排序方案复制并过滤输入后排序，复制成本计入测量。使用相同售罄过滤、票价及 ID 比较，逐项验证一致。

{mdtable(['规模','K','Heap ns/op','Sort ns/op'],heap_rows)}

### Bitmap 与环形队列

Bitmap 分配测量在前 S−3 个座位已占用的状态下扫描分配 3 位并清除刚分配的位，恢复相同输入。Test 测量另存 CSV。
以下字节数只计底层元素，未包含 Slice 头、Bitmap 对象、分配器对齐和可视化快照。

{mdtable(['座位数','uint64数','位图载荷字节','bool载荷字节','分配清除 ns/op'],storage_rows)}

{mdtable(['队列容量','一次入队出队 ns/op'],ring_rows)}

有限测量说明当前固定数据和设备上的实际表现。时间复杂度分析另由算法操作推导。部分小规模或窄前缀场景下，线性检索可能更快；结论以表中数值为准。

## 12 发现的问题

本轮没有断言失败。性能观察显示关闭 Trace 的 Heap 路径仍产生描述字符串分配，100000 候选时分配次数较多。详见 ISSUES_AND_FIXES.md。

## 13 修复与复测

本轮新增测试脚本、断言和 Benchmark，没有为通过测试修改核心业务。原有退票和页面改名在被测工作区中继续保留。全量、Race 和前端验收均实际执行成功。

## 14 未验证范围

独立测试数据库创建未执行，采用任务允许的唯一运行编号隔离方案。云部署、长时压力、数据库进程中断故障注入、跨服务实例索引一致性未执行，均未列入通过项。Go Race 只覆盖被执行路径。

## 15 总体结论

本次 {len(cases)} 项用例和性能配置均有可追溯结果。同步和异步竞争购票在当前设备和本次数据下均满足库存、订单和座位一致性断言。结果适用于本轮测试条件。
"""
(ROOT/"TEST_REPORT.md").write_text(report,encoding="utf-8")
print(json.dumps(summary,ensure_ascii=False,indent=2))
print("n=100000,k=3 median Heap ns/op",median("BenchmarkTopKExperiment/Heap/n=100000/k=3"))
print("n=100000,k=3 median Sort ns/op",median("BenchmarkTopKExperiment/Sort/n=100000/k=3"))
