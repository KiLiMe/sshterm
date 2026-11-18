#Requires -Version 7.0
<#
  sshterm 自检脚本：不用真服务器也能把整条链路跑一遍
    pwsh .\scripts\verify.ps1                 -> 起 fixture、连上去、截图，检查图有没有出来
    pwsh .\scripts\verify.ps1 -SkipBuild      -> 用 build\windows-amd64\sshterm.exe 现有产物
    pwsh .\scripts\verify.ps1 -Shot tmp_verify\a.png

  为什么要有它：终端、SFTP、转发的行为只能靠真 SSH 才能看出来，而真服务器上的
  用户名、密码、目录都不可控。internal\sshfixture 起一个一次性的 SSH 服务器，
  它的 shell 只回显收到的字节、文件根是本地目录、tcpip-forward 两个方向都支持，
  所以截图能证明「连上了、pty 开了、回显在」，而不是只证明窗口没崩。

  截图走 sshterm 自己的 -capture：连上后写一张 PNG 就退出。
#>
[CmdletBinding()]
param(
    [string]$Shot = 'tmp_verify\sshterm.png',
    [switch]$SkipBuild,
    [int]$Port = 0
)

$ErrorActionPreference = 'Stop'
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

$Work = Join-Path $Root 'tmp_verify'
New-Item -ItemType Directory -Force -Path $Work | Out-Null

if (-not $SkipBuild) {
    Write-Host '  [1/4] 构建 sshterm' -ForegroundColor Cyan
    & pwsh -NoProfile -File (Join-Path $Root 'scripts\build.ps1')
    if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] 构建失败' -ForegroundColor Red; exit 1 }
}

$Exe = Join-Path $Root 'build\windows-amd64\sshterm.exe'
if (-not (Test-Path $Exe)) {
    Write-Host "  [ERR] 找不到 $Exe（不要加 -SkipBuild）" -ForegroundColor Red
    exit 1
}

Write-Host '  [2/4] 编译并启动 fixture' -ForegroundColor Cyan
$Fixture = Join-Path $Work 'sshfixture.exe'
go build -o $Fixture ./cmd/sshfixture
if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] fixture 编译失败' -ForegroundColor Red; exit 1 }

$Log = Join-Path $Work 'fixture.log'
$ErrLog = Join-Path $Work 'fixture.err'
# Start-Process 只会把参数用空格拼起来，带空格的 banner 会被拆成几个参数，
# 所以这里自己加引号。
$banner = 'sshfixture shell: what you type comes back'
$args = "-addr `"127.0.0.1:$Port`" -root `"$Root`" -banner `"$banner`r`n`""
$proc = Start-Process -FilePath $Fixture -ArgumentList $args `
    -NoNewWindow -PassThru -RedirectStandardOutput $Log -RedirectStandardError $ErrLog
try {
    $addr = $null
    for ($i = 0; $i -lt 50 -and -not $addr; $i++) {
        Start-Sleep -Milliseconds 100
        if (Test-Path $Log) {
            $m = Select-String -Path $Log -Pattern 'listening on (\S+)' | Select-Object -First 1
            if ($m) { $addr = $m.Matches[0].Groups[1].Value }
        }
        if ($proc.HasExited) { break }
    }
    if (-not $addr) {
        Write-Host "  [ERR] fixture 没有起来，看 $ErrLog" -ForegroundColor Red
        Get-Content $ErrLog -ErrorAction SilentlyContinue | Select-Object -First 5
        exit 1
    }
    $parts = $addr.Split(':')
    $hostName = $parts[0]
    $portNum = [int]$parts[-1]
    Write-Host "        连 $addr（user test / password test）" -ForegroundColor DarkGray

    Write-Host '  [3/4] 连上去并截图' -ForegroundColor Cyan
    if (Test-Path $Shot) { Remove-Item $Shot -Force }
    # sshterm 是 GUI 程序，用 & 调用不会等它退出（PowerShell 只等控制台程序），
    # 所以这里必须 Start-Process -Wait，否则检查截图时它还没写出来。
    $shotPath = if ([IO.Path]::IsPathRooted($Shot)) { $Shot } else { Join-Path $Root $Shot }
    $app = Start-Process -FilePath $Exe -PassThru -Wait -ArgumentList @(
        '-host', $hostName, '-port', $portNum, '-user', 'test', '-password', 'test',
        '-insecure-hostkey', '-capture', $shotPath)
    if ($app.ExitCode -ne 0) { Write-Host "  [ERR] sshterm 退出码 $($app.ExitCode)" -ForegroundColor Red; exit 1 }

    Write-Host '  [4/4] 检查产物' -ForegroundColor Cyan
    if (-not (Test-Path $shotPath)) {
        Write-Host "  [ERR] 没有截图 $shotPath" -ForegroundColor Red
        exit 1
    }
    $size = (Get-Item $shotPath).Length
    # 一张真的渲染出来的窗口截图不会只有几 KB；空白窗口压得极小。
    if ($size -lt 10KB) {
        Write-Host "  [ERR] 截图只有 $size 字节，窗口可能是空的" -ForegroundColor Red
        exit 1
    }
    Write-Host ("  [OK] {0}（{1:N0} 字节）" -f $shotPath, $size) -ForegroundColor Green
}
finally {
    if ($proc -and -not $proc.HasExited) { Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue }
}