# 行远铁路关键代码指南

## 前后端调用架构

```text
Vue 页面／组件 → src/api TypeScript 模块 → Axios → Vite 同源代理
   → Gin Handler → Service → Repository／数据结构 → MySQL
```

[client.ts](../src/api/client.ts) 解开普通的 `{ data }` 响应并显示后端错误；异步购票的 `{ task_id, message }` 是顶层响应。GET 请求使用 AbortSignal 取消过期结果。UI 保留失败、重试、空结果和加载状态。

## 页面路由

| 路由 | 视图 | 主要功能 |
| --- | --- | --- |
| `/` | `HomeView.vue` | 站点联想、查票入口、实际查询线路 |
| `/trains` | `TrainsView.vue` | 车次列表、Top-K 策略和数量选择 |
| `/booking/:trainId` | `BookingView.vue` | 座位快照、预演、异步购票 |
| `/orders` | `OrdersView.vue` | 当前演示用户订单 |
| `/orders/:orderNo` | `OrderDetailView.vue` | 订单金额、状态与座位编号 |
| `/admin/trains` | `AdminTrainsView.vue` | 查询、新增、修改、删除车次 |
| `/lab`、`/lab/runtime` | `RuntimePanel.vue` | 两种队列布局、阻塞状态、Worker |
| `/lab/tasks` | `TasksPanel.vue` | 任务快照和详情 |
| `/lab/trie` | `TriePanel.vue` | 前缀树、搜索和 DFS 轨迹 |
| `/lab/heap` | `HeapPanel.vue` | 堆数组、二叉树、筛选与输出轨迹 |
| `/lab/bitmap` | `BitmapPanel.vue` | 座位和 bit 联动、预演、实际快照差异 |

入口在 [router/index.ts](../src/router/index.ts)。`AppLayout.vue` 的演示用户 ID 由 Pinia 持有。生产部署前需独立设计鉴权和访问控制。

## API 与 Go Handler

| 方法、路径 | Go Handler |
| --- | --- |
| GET `/healthz` | `cmd/server/main.go` |
| GET `/api/stations/suggest` | `StationHandler.suggest` |
| GET `/api/trains`、`/api/trains/:id` | `TrainHandler.list`、`get` |
| GET `/api/trains/recommend` | `TrainHandler.recommend` |
| POST `/api/trains` | `TrainHandler.create` |
| PATCH、DELETE `/api/trains/:id` | `TrainHandler.update`、`delete` |
| POST `/api/trains/:id/purchase` | `TrainHandler.purchase`，前端保留封装 |
| POST `/api/trains/:id/purchase/async` | `TrainHandler.purchaseAsync` |
| GET `/api/tasks`、`/api/tasks/:id` | `TaskHandler.list`、`get` |
| GET `/api/orders?user_id=…`、`/api/orders/:order_no` | `OrderHandler.list`、`get` |
| POST `/api/orders/:order_no/cancel` | `OrderHandler.cancel` |
| GET `/api/visualization/runtime` | `VisualizationHandler.runtime` |
| GET `/api/visualization/trie`、`/api/visualization/trie/trace` | `VisualizationHandler.trie`、`trieTrace` |
| GET `/api/visualization/heap` | `VisualizationHandler.heap` |
| GET `/api/visualization/bitmap/:train_id`、`…/preview` | `VisualizationHandler.bitmap`、`bitmapPreview` |

后端处理器位于仓库的 [internal/handler](../../internal/handler)，前端接口位于 [src/api](../src/api)。请求类型与快照类型集中在 [types/api.ts](../src/types/api.ts)。

## Trie 自动补全和 Trace

- [StationInput.vue](../src/components/common/StationInput.vue) 的 `schedule` 等待 200ms，取消旧请求，通过 [suggestStations](../src/api/station.ts) 查询后端。中文输入法组合结束后再发请求，支持键盘与点击选择。
- `StationHandler.suggest` 调用 `TrainService.SuggestStations`，读取 Go Trie 的前缀查询结果。
- [TriePanel.vue](../src/components/visualization/TriePanel.vue) 读取整棵树和查询轨迹。[TrieGraph.vue](../src/components/visualization/TrieGraph.vue) 根据后端节点安排 SVG 坐标，并根据 `match`、`visit`、`collect` 步骤突出路径与完整站名。

## Heap Top-K 和 Trace

- [TrainsView.vue](../src/views/TrainsView.vue) 通过 `recommendTrains` 请求 `strategy=price|seats` 与 `k`，按响应顺序直接渲染。
- [HeapPanel.vue](../src/components/visualization/HeapPanel.vue) 读取带轨迹接口。每一步使用本次响应中的 `operation`、`data` 与 `indices`。后端记录了候选、跳过售罄、拒绝、替换、插入、弹出与实际交换。
- [HeapGraph.vue](../src/components/visualization/HeapGraph.vue) 使用子节点下标与父节点的关系绘制树。堆顶是 Top-K 保留集合里最弱的候选。
- Trie 与 Heap 共用 [useTracePlayer](../src/composables/useTracePlayer.ts) 的单步、重置、自动播放、倍速控制。退出面板时停止计时器。截断标志由 Go 提供。

## 异步购票、TaskManager 与订单

1. [BookingView.vue](../src/views/BookingView.vue) 发送 `user_id` 与 1–10 之间的 `quantity`，同时限制数量不超过当前显示余票。
2. `TrainHandler.purchaseAsync` 调用 `TaskManager.SubmitWithResult`。返回 HTTP 202 和 `task_id` 后，页面开始查询同一个任务。
3. [usePurchaseTask.ts](../src/composables/usePurchaseTask.ts) 保存已知任务 ID。[purchasePolling.ts](../src/composables/purchasePolling.ts) 每次 GET 完成后等待 850ms 再查询，等待上限 35 秒；组件销毁时停止前端请求。
4. 后端任务完成后，从 `result_ref` 读取真实订单。页面展示订单后刷新库存和位图。任务失败直接显示后端错误；409 或 503 使用服务给出的说明。
5. 从会话恢复时可以继续查询已知任务。POST 网络结果不明时可先查看订单，购票 POST 不会自动重试。停止等待只影响前端。
6. [TasksPanel.vue](../src/components/visualization/TasksPanel.vue) 默认每秒更新任务列表，并支持按 ID 查单条。Go `time.Duration` 的纳秒转换为毫秒，Go 零时间显示为横线。快速完成的任务可能只采样到 `completed`。

## 退票、Bitmap、队列与 Worker

- 「我的订单」支持输入订单编号定位订单。在订单详情确认整单退票时，`OrderHandler.cancel` 校验演示用户 ID，`GORMOrderRepository.Cancel` 与购票共用车次行锁，在 MySQL 事务内释放座位、恢复余票并把订单标记为 `CANCELLED`。重复提交返回同一个已退票状态。历史订单缺失完整座位记录时返回冲突，保留原有库存。
- [BitmapGrid.vue](../src/components/visualization/BitmapGrid.vue) 直接显示后端的布尔 `bitmap.bits`，座位号等于 bit 下标加 1。`words` 保持字符串。预演根据后端的 `before`、`after`、`seat_numbers`、`trace` 展示，实际占用差异来自两次真实快照。
- `GORMTrainRepository.Purchase` 在同一事务中锁定车次、恢复位图、扣库存、写订单与座位。订单查询按 `order_id` 关联座位，旧订单缺少座位时页面会提示。
- [RuntimePanel.vue](../src/components/visualization/RuntimePanel.vue) 通过 [useLiveRequest](../src/composables/useLiveRequest.ts) 读取 `QueueSnapshot`、`WorkersSnapshot` 的聚合接口。
- [RingQueueView.vue](../src/components/visualization/RingQueueView.vue) 展示 `physical`、`logical`、容量、已用槽位、head 和 tail。阻塞队列使用率和空满状态从快照计算。后端快照没有等待人数。
- 调度流程图用于解释组件之间的调用关系。任务状态、Worker 状态和槽位都来自定时采样，每种数据有自己的采样时刻。

## 答辩断点

| 演示 | 前端断点 | Go 断点 |
| --- | --- | --- |
| 输入站名前缀 | `StationInput.schedule` | `TrainService.SuggestStations`、`Trie.SearchPrefixWithTrace` |
| 推荐回放 | `HeapPanel` 的 `current`、`useTracePlayer.move` | `TrainService.recommendTrains`、`Heap.Record` |
| 异步购票 | `usePurchaseTask.submit`、`pollPurchase` | `TrainHandler.purchaseAsync`、`TaskManager.SubmitWithResult`、`GORMTrainRepository.Purchase` |
| 座位预演 | `BitmapGrid` 的 `visible` | `TrainService.PreviewSeatAllocation`、`Bitmap.AllocateWithTrace` |
| 并发快照 | `useLiveRequest.refresh` | `VisualizationHandler.runtime`、`WorkerPool.QueueSnapshot` |

## 验证记录

- 使用本机 Go 服务、MySQL 8 和 Playwright Chrome。验证站点联想的键盘操作、车次查询、后端推荐顺序、数据化可视化平台各面板、队列手动刷新、Trie 回放和缩放、Heap 单步、Bitmap 预演，以及 390、768、1440 和 1920 像素宽度下的主要路由。
- 使用专用验收车次和用户验证车次创建、查询、修改、删除，完成一次真实异步购票。核对 HTTP 202、任务结果引用、两张票的订单金额与座位 1、2、购买后的位图，以及有订单车次删除时的 HTTP 409。
- 用同一新订单验证按订单号定位、退票、归属不匹配、并发重复请求和退票后重新购票，核对数据库库存和后端位图。
- 轮询单元测试覆盖串行查询、任务失败、超时和取消。快照验收观察到稳定状态。没有制造并发负载以强制捕捉短暂的 Pending 或 Running。
- 截图见 [screenshots](screenshots)。初始化脚本包含 `seat_allocations`。本机的现有表结构继续使用。

## 设计取舍与限制

车次详情无日期、时刻和席别。座位图按编号排列，购票时由后台自动分配。系统使用演示用户 ID，支持整单退票。支付、现金退款、部分退票、认证和换乘留作扩展。刷新频率用于课堂观察，无法保证捕捉短暂的队列和任务状态。前端在当前浏览器会话中记住待查任务 ID，服务重启后的内存任务可能无法继续查询。
