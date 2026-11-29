# 行远铁路 RAILWAY SERVICE

车票查询、异步购票、订单查询、车次维护和数据化可视化平台。课程设计演示系统。

## 在 Windows PowerShell 中启动

需要 Go（版本见仓库根目录的 `go.mod`）、MySQL 8、Node.js 22.12+ 和 npm。Go 服务读取 `train_ticket_app` 数据库。

在第一个 PowerShell 窗口启动后端：

```powershell
Set-Location 'D:\gogogo\train-ticket-system\backend-app'
$env:MYSQL_ADDR = '127.0.0.1:3306'
$env:MYSQL_USER = Read-Host 'MySQL 用户名'
$env:MYSQL_PASSWORD = [System.Net.NetworkCredential]::new('', (Read-Host 'MySQL 密码' -AsSecureString)).Password
go run ./cmd/server
```

已配置这些环境变量时，直接执行 `go run ./cmd/server`。可用 `Invoke-RestMethod http://127.0.0.1:8080/healthz` 验证服务。

在第二个 PowerShell 窗口启动前端：

```powershell
Set-Location 'D:\gogogo\train-ticket-system\backend-app\frontend'
npm.cmd ci
npm.cmd run dev -- --host 127.0.0.1
```

浏览器访问 [http://127.0.0.1:5173](http://127.0.0.1:5173)。Vite 将 `/api` 和 `/healthz` 转发到 `http://127.0.0.1:8080`。用其他 Web 服务托管 `dist/` 时，需要为 Vue Router 配置 HTML 回退，并把这两个路径转发到 Go 服务。

已有本地数据库时，继续使用当前数据和表结构。新环境使用 [schema.sql](../db/schema.sql) 创建 `trains`、`purchase_logs`、`orders` 和 `seat_allocations`。购票、退票、订单座位查询和位图共用座位分配表。

## 验证

```powershell
npm.cmd run typecheck
npm.cmd test
npm.cmd run build
npm.cmd run test:browser
```

Playwright 配置使用本机 Chrome，要求 Go 服务已启动，数据库有可订的中文站名车次。默认浏览器测试读取真实数据。下列命令额外启用会写入数据库的专用验收测试。它会创建独立验收车次和用户，完成购票、退票和重新预订，删除仅用于 CRUD 的空车次，保留有订单的测试车次。

```powershell
$env:RAILWAY_WRITE_TESTS = '1'
npm.cmd run test:browser
Remove-Item Env:RAILWAY_WRITE_TESTS
```

设置 `$env:RAILWAY_CAPTURE = '1'` 可将截图写入 [docs/screenshots](docs/screenshots)，也可指定单个截图名，例如 `refund-result`。详见 [关键代码与答辩指南](docs/KEY_CODE_GUIDE.md)。

## 图片与设计参考

[首页铁路画面](src/assets/railway-hero.jpg)由 OpenAI ImageGen 为本项目原创生成，画面中的列车、标识和线路为示意。功能组织参考 [Deutsche Bahn](https://int.bahn.de/en/)、[SNCF Connect](https://www.sncf-connect.com/en-en/)、[Eurostar](https://www.eurostar.com/us-en) 和 [中国铁路 12306](https://kyfw.12306.cn/otn/leftTicket/init)。行远铁路使用自己的名称、界面和图标组合。
