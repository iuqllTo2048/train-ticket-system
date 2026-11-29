# 测试环境

本次测试在 2026-11-29T11:31:41.8566836+08:00 开始，本地源码基线提交为 7f8ea0a9d1f307403681a61d59c2a02317934b4d。启动时已有退票与界面命名改动，清单保存于 logs/pre-existing-worktree.txt。本次测试使用本地最新代码。

| 项目 | 实际配置 |
| --- | --- |
| os | Microsoft Windows 11 家庭版 中文版 |
| build | 26200 |
| cpu | Intel(R) Core(TM) Ultra 7 255HX |
| logical_cpu | 20 |
| ram_gib | 15.43 |
| go | go version go1.27.3 windows/amd64 |
| node | v22.23.2 |
| mysql | 8.0.37 |
| worker_count | 3 |
| queue_capacity | 8 |
| database | train_ticket_app |
| isolation | Unique QA run IDs, existing schema, no migrations |

现有数据库的四张表已检查，原始 SHOW CREATE TABLE 输出见 database/schema-inspection.txt。
使用唯一编号 Q261129113527 隔离本次 HTTP 车次、站点和用户。测试创建的有订单记录的车次保留，用于复核。仅通过 API 删除本次无订单的索引及 CRUD 车次。历史缺席位用例在外层事务回滚，未改表。未读取或修改用户历史订单。
