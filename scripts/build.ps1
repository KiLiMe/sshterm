#Requires -Version 7.0
<#
  sshterm 构建脚本
    pwsh .\scripts\build.ps1              -> mygo 打包到 build\windows-amd64\sshterm.exe（带图标、版本与 native 库）
    pwsh .\scripts\build.ps1 -Test        -> 编译前先跑 go vet 与 go test
    pwsh .\scripts\build.ps1 -Clean       -> 先删掉 build 目录再编译
    pwsh .\scripts\build.ps1 -Package     -> 只出分发包：go tool mygo build -o dist（不造安装器）
    pwsh .\scripts\build.ps1 -Version 0.1.0
                                          -> 断言模式：mygo.json 的 version 必须是这一串（发版时对 tag 用）

  图标、版本信息、manifest 与 native 库由 mygo 在打包时注入（go build 带不了资源），
  所以这里不用 go build：本地产物与发布版是同一个东西。

  版本号有两个地方写着，脚本负责让它们对得上：internal/app/version.go 的 Version
  是程序自己报的（About 卡、MCP 的 serverInfo），mygo.json 的 version 是打包器写进
  exe 属性的。打完包再读回 exe 属性对账，免得产物自称的版本与文件里写的不是一回事。
#>
[CmdletBinding()]
param(
    [switch]$Clean,
    [switch]$Test,
    [switch]$Package,
    [string]$Version = ''
)

$ErrorActionPreference = 'Stop'
# The script sits in scripts\; the repository is the directory above it, which
# go and mygo both run from.
$Root = Split-Path -Parent $PSScriptRoot
$Config = Join-Path $Root 'mygo.json'
$VersionGo = Join-Path $Root 'internal\app\version.go'
$BuildDir = Join-Path $Root 'build'
$Exe = Join-Path $BuildDir 'windows-amd64\sshterm.exe'
$DistExe = Join-Path $Root 'dist\windows-amd64\sshterm.exe'

if (-not (Get-Command go.exe -ErrorAction SilentlyContinue)) {
    Write-Host '  [ERR] 找不到 go.exe，请先安装 Go 1.27+。' -ForegroundColor Red
    exit 1
}
foreach ($f in @($Config, $VersionGo)) {
    if (-not (Test-Path -LiteralPath $f)) {
        Write-Host "  [ERR] 找不到 $f：版本号写在它里面。" -ForegroundColor Red
        exit 1
    }
}

# 版本：两份副本必须一致，-Version 只是断言。
$target = [string](Get-Content -LiteralPath $Config -Raw | ConvertFrom-Json).version
if ($target -notmatch '^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$') {
    Write-Host "  [ERR] mygo.json 的 version 要是 X.Y.Z（可带 -预发布/+构建）：'$target'。" -ForegroundColor Red
    exit 1
}
$m = Select-String -LiteralPath $VersionGo -Pattern 'const Version = "([^"]+)"'
if (-not $m) {
    Write-Host "  [ERR] $VersionGo 里没有 const Version = \"...\"。" -ForegroundColor Red
    exit 1
}
$inCode = $m.Matches[0].Groups[1].Value
if ($inCode -ne $target) {
    Write-Host "  [ERR] 版本对不上：internal/app/version.go 是 '$inCode'，mygo.json 是 '$target'：两处一起改。" -ForegroundColor Red
    exit 1
}
if ($Version -and $Version -ne $target) {
    Write-Host "  [ERR] 版本对不上：-Version 是 '$Version'，mygo.json 里是 '$target'。" -ForegroundColor Red
    exit 1
}

if ($Clean) {
    foreach ($d in @($BuildDir, (Join-Path $Root 'dist'))) {
        if (Test-Path -LiteralPath $d) { Remove-Item -LiteralPath $d -Recurse -Force }
    }
}

Push-Location $Root
try {
    if ($Test) {
        & go vet ./...
        if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] go vet 失败。' -ForegroundColor Red; exit $LASTEXITCODE }
        & go test ./...
        if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] 测试失败。' -ForegroundColor Red; exit $LASTEXITCODE }
    }

    if ($Package) {
        & go tool mygo build -platform windows/amd64 -skip-installer -skip-dmg -o dist
        if ($LASTEXITCODE -ne 0) { Write-Host '  [ERR] 打包失败。' -ForegroundColor Red; exit $LASTEXITCODE }
    } else {
        # 正在跑的实例占着输出文件，Windows 会拒绝覆盖：先让人关掉。
        $busy = @(Get-Process -Name 'sshterm' -ErrorAction SilentlyContinue | Where-Object {
            try { $_.Path -eq $Exe } catch { $false }
        })
        if ($busy.Count -gt 0) {
            $ids = ($busy | ForEach-Object { $_.Id }) -join ', '
            Write-Host "  [ERR] 正在运行的 sshterm.exe（PID $ids）占着输出文件：先关掉它的窗口再编译。" -ForegroundColor Red
            exit 1
        }
        # 本地构建默认是便携版：exe 旁的 data 目录就是全部判断（ADR-33），
        # 数据跟着这个目录走，不落到 %APPDATA%\sshterm。mygo 先清空输出目录，
        # 所以已有的 data\ 要在构建前挪开、构完挪回（ADR-41），不然重编一次
        # 就把本地档案删了；本来没有就构完建一个空的。
        $data = Join-Path (Split-Path -Parent $Exe) 'data'
        $stash = $null
        if (Test-Path -LiteralPath $data -PathType Container) {
            $stash = Join-Path ([IO.Path]::GetTempPath()) ("sshterm-data-" + [guid]::NewGuid().ToString('N'))
            New-Item -ItemType Directory -Path $stash -Force | Out-Null
            Move-Item -LiteralPath $data -Destination (Join-Path $stash 'data')
        }
        & go tool mygo build -platform windows/amd64 -skip-installer -skip-dmg
        if ($LASTEXITCODE -ne 0) {
            if ($stash) { Move-Item -LiteralPath (Join-Path $stash 'data') -Destination $data -Force }
            Write-Host '  [ERR] 编译失败。' -ForegroundColor Red
            exit $LASTEXITCODE
        }
        if ($stash) {
            Move-Item -LiteralPath (Join-Path $stash 'data') -Destination $data -Force
            Remove-Item -LiteralPath $stash -Recurse -Force
        } else {
            New-Item -ItemType Directory -Path $data | Out-Null
        }
    }
} finally {
    Pop-Location
}

$out = if ($Package) { $DistExe } else { $Exe }
$fileVersion = (Get-Item -LiteralPath $out).VersionInfo.FileVersion
if ($fileVersion -ne $target) {
    Write-Host "  [ERR] exe 属性里的版本是 '$fileVersion'，mygo.json 是 '$target'：查有没有别的 .syso 占了资源，或者重新打包。" -ForegroundColor Red
    exit 1
}
$size = [math]::Round((Get-Item -LiteralPath $out).Length / 1MB, 2)
Write-Host "  [OK] $out v$target ($size MB)" -ForegroundColor Green
