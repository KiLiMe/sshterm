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
go test ./...     # 192 个测试
go vet ./...
```

## 自检（改 UI 后的第一件事）

```pwsh
pwsh -File scripts/smoke.ps1     # 起窗口、走控制接口、截图
pwsh -File scripts/verify.ps1    # 起 SSH fixture、真连上、截图
```

`smoke.ps1`：临时 `APPDATA` 起窗口、打 `ui.state`、截 `tmp_smoke/smoke.png`、收工 kill。
`verify.ps1`：`go build ./cmd/sshfixture` 起一个一次性的 SSH 服务器（`internal/sshfixture`，shell 回显、文件根是仓库目录、转发两个方向都支持），再让 `sshterm -host 127.0.0.1 -port <端口> -user test -password test -insecure-hostkey -capture tmp_verify/sshterm.png` 连上去截一张就退出；截图小于 10 KB 算失败（空白窗口）。`-SkipBuild` 用现有 `build\windows-amd64\sshterm.exe`，`-Shot` 换路径，`-Port` 固定 fixture 端口。

想用同一个 fixture 手工试：

```pwsh
go run ./cmd/sshfixture -root .      # 打印监听地址与 host key，Ctrl+C 退出
sshterm -host 127.0.0.1 -port <端口> -user test -password test -insecure-hostkey
```

四层验证法与手做步骤见 `docs/testing.md`。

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

Linux / macOS 用同一个脚本的 shell 版（`--test`、`--clean`、`--package`、`--expect <版本>`，平台取自 `go env GOOS/GOARCH`）：

```bash
./scripts/build.sh --test        # 构建到 build/<os>-<arch>/sshterm
```

`mygo.json` 里有 name/identifier/version，`resources` 决定哪些文件（`LICENSE`、`icon.png`）被拷到 exe 旁边。版本号两处必须一致（`internal/app/version.go` 的 `Version` 与 `mygo.json` 的 `version`）：脚本断言两者相等，打包后还会读回 exe 的 `VersionInfo.FileVersion` 对账。

`go build` 只用来快速验证编译：它带不了图标、manifest 与版本资源，产物不能发。

`go run` 会把原生终端库下到用户缓存，并且按 console 程序跑——开发时日志就留在启动它的终端里，这是故意的。发行件要 `-H windowsgui`，`mygo build` 自带。

### CI 与发版

推上 `main` 与 PR 走 `.github/workflows/ci.yml`：`check`（ubuntu 的 `gofmt` / `go vet` / `go test -race`）、`test`（windows 的 `vet` + `test`）、`build`（linux/amd64 与 windows/amd64 各打一次包，出 `sshterm_<版本>_<平台>_portable.zip` 并断言 zip 里有可执行文件、`ghostty-vt.dll`／`libghostty-vt.so`、`LICENSE`、`.mygo-files`）。`build` 里的 `version` 步骤要求 tag、`internal/app/version.go`、`mygo.json` 三处一致，对不上就红。

发版：改 `internal/app/version.go` 与 `mygo.json` 的版本 → 推到 `main` → `git tag -a v0.1.1 -m "sshterm 0.1.1" && git push origin v0.1.1`；`release` job 把两个 zip 加 `SHA256SUMS` 发成 GitHub Release（不发安装器与 `.deb`，理由见 ADR-11）。
