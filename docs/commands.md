# 命令

跑、测、自检、发行。flag 全表在 `cmd/sshterm/main.go`。

## 跑

```pwsh
go run ./cmd/sshterm                                          # 按 settings 的启动方式
go run ./cmd/sshterm -host h -user u -key ~/.ssh/id_ed25519    # 直连
go run ./cmd/sshterm -capture x.png                            # 截一张就退
go run ./cmd/sshterm -mcp 127.0.0.1:7337                       # 起控制接口
go run ./cmd/sshterm -mcp-stdio                                # 控制接口走 stdio
```

`go run` 必然带 console——它是开发时看日志的地方；发行件要 `-H windowsgui` 才不弹黑窗。

## 测

```pwsh
go test ./...     # 175 个测试
go vet ./...
```

## 自检（改 UI 后的第一件事）

```pwsh
pwsh -File scripts/smoke.ps1
```

临时 `APPDATA` 起窗口、打 `ui.state`、截 `tmp_smoke/smoke.png`、收工 kill。四层验证法与手做步骤见 `docs/testing.md`。

## 生成

```pwsh
go run ./cmd/toolsmd -write docs/api-tools.md   # 动了控制工具就重生成这张表
```

`internal/app/docs_test.go` 会盯着它，手改会红。

## 发行

```pwsh
pwsh -File scripts/build.ps1                  # 打包到 build\windows-amd64\sshterm.exe（图标、版本资源、native 库都在里面）
pwsh -File scripts/build.ps1 -Test            # 先 vet + test 再打包
pwsh -File scripts/build.ps1 -Clean           # 先删 build/ 与 dist/
pwsh -File scripts/build.ps1 -Package         # 分发包到 dist\（不造安装器）
pwsh -File scripts/build.ps1 -Version 0.1.0   # 断言 mygo.json 的 version 是这一串（发版对 tag 用）
```

`mygo.json` 里有 name/identifier/version，`resources` 决定哪些文件（`LICENSE`、`icon.png`）被拷到 exe 旁边。版本号两处必须一致（`internal/app/version.go` 的 `Version` 与 `mygo.json` 的 `version`）：脚本断言两者相等，打包后还会读回 exe 的 `VersionInfo.FileVersion` 对账。

`go build` 只用来快速验证编译：它带不了图标、manifest 与版本资源，产物不能发。

`go run` 会把原生终端库下到用户缓存，并且按 console 程序跑——开发时日志就留在启动它的终端里，这是故意的。发行件要 `-H windowsgui`，`mygo build` 自带。
