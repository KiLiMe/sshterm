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
go tool mygo build                                                # 产出 build/，自带 -H windowsgui
go build -ldflags "-H=windowsgui" -o sshterm.exe ./cmd/sshterm    # 本地发行件
```

`mygo.json` 里有 name/identifier/version。

`go run` 会把原生终端库下到用户缓存，并且按 console 程序跑——开发时日志就留在启动它的终端里，这是故意的。发行件要 `-H windowsgui`：不加它继承默认的 console 子系统，从资源管理器启动时黑窗会留在窗口后面。
