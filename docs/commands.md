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
go test ./...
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

五层验证法与手做步骤见 `docs/testing.md`。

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

Linux / macOS 用同一个脚本的 shell 版（`--test`、`--clean`、`--full`、`--package`、`--install`、`--expect <版本>`，平台取自 `go env GOOS/GOARCH`）：

```bash
./scripts/build.sh --test        # 构建到 build/<os>-<arch>/sshterm
./scripts/build.sh --full        # 同上，但保留 mygo 顺带写的 .deb/.rpm/tar.gz
./scripts/build.sh --install     # 再装到本机（Linux 桌面）：~/.local/opt/sshterm 与菜单项
```

`--install` 只认 Linux 桌面（macOS 出 `.app`、Windows 出安装器，都不是「一个目录 + 一个可执行文件」），与 `--package` 互斥。它按产物旁的 `.mygo-files` 把可执行文件、`libghostty-vt.so`、`LICENSE`、`icon.png`、`sshterm.png` 复制到 `~/.local/opt/sshterm/`，每个文件先写成 `.new` 再改名，所以正在跑的那份不会被原地写（ETXTBSY）；`sshterm.desktop` 改写 `Exec`/`Icon` 为绝对路径，复制到 `${XDG_DATA_HOME:-~/.local/share}/applications/`，装了 `update-desktop-database` 就顺手刷一次菜单缓存。**不带 `data/`**：装过去的那份设置留在 `~/.config/sshterm`，关于卡片写「安装版」（ADR-33、ADR-64）。

除 `--install` 外，两个脚本编完都在 exe 旁建一个空的 `data/`，所以本地产物直接是便携版（ADR-33、ADR-41）：设置、主机与 mygo 自己的 `locale`/`window-state.json` 都留在那个目录，不写 `~/.config`。`mygo build` 会清空输出目录，所以重编前脚本先把已有的 `data/` 挪开、构完再挪回：本地档案不会因为编一次就没了；要一份干净档案就 `--clean`/`-Clean`。

默认只留这台机器跑得起来、并且能当桌面应用认领的那一份，与 wt-go 的 `build/<os>-<arch>/` 同形：可执行文件、`libghostty-vt.so`、`LICENSE`、`icon.png`、`<name>.png`、`<name>.desktop` 与 `.mygo-files`（19 MB）；mygo 在 Linux 上必写的 `.deb`/`.rpm`/`PKGBUILD`/`install.sh`/`tar.gz` 与高分辨率图标编完就删（mygo 没有跳过的开关，`cmd/mygo/build.go` 的 `writeLinuxPackages` 必调）。CI 的 `build` job 直接调 `go tool mygo build -o dist`，不经过这个脚本，发版产物不受影响。

`mygo.json` 里有 name/identifier/version，`resources` 决定哪些额外文件（`LICENSE`）被拷到 exe 旁边；`linux` 段是桌面条目与 `.deb`/`.rpm` 描述的唯一来源——`comment` 写进 `Comment=`（启动器在名字下面显示的那行说明，不填就整行不写），`categories` 写进 `Categories=`（默认只有 `Utility`，终端类要补 `TerminalEmulator`；`utility`/`system` 都算主分类，同时写会警告「应用可能重复出现」）。两者都由 mygo 的 `linuxDesktopEntry`（`cmd/mygo/build.go`）生成，`scripts/build.sh` 不再二次补写；`resources/` 目录本身总是随包走，其下 `windows-amd64/`、`linux-amd64/` 这类平台子目录只随对应平台——Windows Terminal 的 ConPTY（`conpty.dll`、`OpenConsole.exe`、`ConPTY-LICENSE.txt`）就放在 `resources/windows-amd64/conpty/`（ADR-32）。版本号两处必须一致（`internal/app/version.go` 的 `Version` 与 `mygo.json` 的 `version`）：脚本断言两者相等，打包后还会读回 exe 的 `VersionInfo.FileVersion` 对账。`go build` 只用来快速验证编译：它带不了图标、manifest 与版本资源，产物不能发。

### CI 与发版

`.github/workflows/ci.yml` 三个 job：`check`（ubuntu 的 `gofmt`/`go vet`/`go test -race`）、`test`（windows 的 `vet` + `test`）、`build`（linux/amd64 与 windows/amd64 各打一次包，出 `sshterm_<版本>_<平台>_portable.zip` 并断言里面有可执行文件、`ghostty-vt.dll`／`libghostty-vt.so`、`LICENSE`、`.mygo-files`，Windows 那份还要有 `conpty/conpty.dll`、`conpty/OpenConsole.exe`、`conpty/ConPTY-LICENSE.txt`）。`build` 里的 `version` 步骤要求 tag、`internal/app/version.go`、`mygo.json` 三处一致，对不上就红。

发版：改 `internal/app/version.go` 与 `mygo.json` 的版本 → 推到 `main` → `git tag -a v0.1.1 -m "sshterm 0.1.1" && git push origin v0.1.1`；`release` job 把两个 zip 加 `SHA256SUMS` 发成 GitHub Release（不发安装器与 `.deb`，理由见 ADR-11）。
