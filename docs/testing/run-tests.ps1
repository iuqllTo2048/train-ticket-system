$ErrorActionPreference = 'Stop'
$repositoryRoot = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
Set-Location -LiteralPath $repositoryRoot
$logRoot = Join-Path $PSScriptRoot 'logs'
[IO.Directory]::CreateDirectory($logRoot) | Out-Null
$os = Get-CimInstance Win32_OperatingSystem
$cpu = Get-CimInstance Win32_Processor | Select-Object -First 1
$computer = Get-CimInstance Win32_ComputerSystem
$env:MYSQL_PWD = $env:MYSQL_PASSWORD
$mysqlVersion = mysql.exe --batch --skip-column-names --host=127.0.0.1 --user=$env:MYSQL_USER train_ticket_app --execute='SELECT VERSION();'
if ($LASTEXITCODE -ne 0) { throw 'Cannot inspect the configured MySQL database' }
[ordered]@{
    time=(Get-Date).ToString('o')
    os=$os.Caption
    build=$os.BuildNumber
    cpu=$cpu.Name
    logical_cpu=$computer.NumberOfLogicalProcessors
    ram_gib=[math]::Round($computer.TotalPhysicalMemory/1GB,2)
    go=(go version)
    node=(node --version)
    mysql=$mysqlVersion
    git=(git rev-parse HEAD)
    worker_count=3
    queue_capacity=8
    database='train_ticket_app'
    isolation='Unique QA run IDs, existing schema, no migrations'
} | ConvertTo-Json | Set-Content -Encoding utf8 (Join-Path $PSScriptRoot 'environment.json')
git status --short | Set-Content -Encoding utf8 (Join-Path $logRoot 'pre-existing-worktree.txt')
mysql.exe --batch --host=127.0.0.1 --user=$env:MYSQL_USER train_ticket_app --execute='SHOW CREATE TABLE trains; SHOW CREATE TABLE orders; SHOW CREATE TABLE seat_allocations; SHOW CREATE TABLE purchase_logs;' |
    Set-Content -Encoding utf8 (Join-Path $PSScriptRoot 'database/schema-inspection.txt')

function Assert-Exit([string]$stage) {
    if ($LASTEXITCODE -ne 0) {
        throw "$stage failed with exit code $LASTEXITCODE. Inspect its log before retrying."
    }
}

# 先启动 Go 服务和 Vue 开发服务，并设置测试数据库连接环境变量。
$env:RAILWAY_DB_TESTS = '1'
go test ./... -count=1 -v -json -timeout=120s > (Join-Path $logRoot 'unit-events.jsonl')
Assert-Exit 'Go tests'

$env:CGO_ENABLED = '1'
go test -race ./internal/datastructure ./internal/workerpool ./internal/taskmanager -count=1 -v -timeout=120s *> (Join-Path $logRoot 'race-tests.txt')
Assert-Exit 'Race tests'

go test ./internal/datastructure ./internal/service -run '^$' -bench 'Benchmark(Trie|TopK|Bitmap|Ring)Experiment' -benchmem -benchtime=100ms -count=3 -timeout=180s *> (Join-Path $logRoot 'benchmark.txt')
Assert-Exit 'Benchmarks'

go build ./... *> (Join-Path $logRoot 'backend-build.txt')
Assert-Exit 'Go build'

# 可设置 TEST_PYTHON 为现有 Python 的完整路径。
$testPython = if ($env:TEST_PYTHON) { $env:TEST_PYTHON } else { 'python' }
& $testPython -X utf8 (Join-Path $PSScriptRoot 'run_integration.py') *> (Join-Path $logRoot 'integration-tests.txt')
Assert-Exit 'HTTP integration'

Push-Location -LiteralPath (Join-Path $repositoryRoot 'frontend')
try {
    npm.cmd test *> (Join-Path $logRoot 'frontend-unit.txt')
    Assert-Exit 'Frontend unit tests'
    npm.cmd run build *> (Join-Path $logRoot 'frontend-build.txt')
    Assert-Exit 'Frontend build'
    $env:RAILWAY_WRITE_TESTS = '1'
    npm.cmd run test:browser *> (Join-Path $logRoot 'frontend-browser.txt')
    Assert-Exit 'Browser acceptance'
} finally {
    Pop-Location
}

& $testPython -X utf8 (Join-Path $PSScriptRoot 'collect_results.py')
Assert-Exit 'Result collection'
