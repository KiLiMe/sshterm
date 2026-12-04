#!/usr/bin/env bash
# sshterm build script
#   ./scripts/build.sh             -> mygo packages build/<os>-<arch>/sshterm (real testing uses this)
#   ./scripts/build.sh --test      -> go vet and go test before building
#   ./scripts/build.sh --clean     -> delete build/ and dist/ first
#   ./scripts/build.sh --full      -> keep the packages mygo writes (a .deb, .rpm, .tar.gz…)
#   ./scripts/build.sh --package   -> distribution only: go tool mygo build -o dist (no installer)
#   ./scripts/build.sh --install   -> also put it where a Linux desktop keeps apps:
#                                    ~/.local/opt/sshterm and a menu entry (an installed copy)
#   ./scripts/build.sh --expect 0.1.0
#                                  -> assert the version is that string (a release checks the tag)
#
# The icon, version info, manifest and native library are injected by mygo at
# package time (go build cannot carry resources), so a local build matches the
# release. The output directory comes from out in mygo.json (build/), and its
# name carries the platform so the upgrade manifest .mygo-files lines up with
# the artifacts: build/ and dist/ are in .gitignore.
#
# mygo also writes, on Linux on every run, the packages the app is not
# released as (ADR-11): a .deb, a .rpm, a PKGBUILD, and the archive with
# install.sh that they are built from, plus the icons the three install. A
# local build keeps the same shape as wt-go's build/<os>-<arch>/: the app and
# what runs beside it, its .desktop and <name>.png, and no packages. --full
# keeps everything; the release job writes its own with go tool mygo build -o
# dist and is not affected.
#
# Two files hold the version — internal/app/version.go for the program,
# mygo.json for the packager — and both are checked here, so a release cannot
# be labelled one version and built from another. --expect only says which
# string the tag has to be.
#
# --install copies what .mygo-files lists into ~/.local/opt/sshterm and writes a
# menu entry for it: the shape wt-go's Scripts/build.sh --install installs, with
# one difference. It leaves data/ out, because that directory is the whole test
# for a portable copy (ADR-33): an app under ~/.local/opt keeps its profile in
# ~/.config/sshterm and calls itself the installed one (ADR-64).
set -euo pipefail

usage() {
    cat <<'EOF'
用法：
  ./scripts/build.sh            构建到 build/<os>-<arch>/sshterm（真机测试就用它），
                                只留运行与桌面入口要的文件，.deb/.rpm/压缩包/安装脚本删掉
  ./scripts/build.sh --test     编译前先跑 go vet 与 go test
  ./scripts/build.sh --clean    先删掉 build 与 dist 目录再编译
  ./scripts/build.sh --full     保留 mygo 顺带写的安装包（.deb/.rpm/tar.gz）
  ./scripts/build.sh --package  只出分发包：go tool mygo build -o dist（不造安装器）
  ./scripts/build.sh --install  再装到本机（Linux 桌面）：~/.local/opt/sshterm 与菜单项，
                                装过去的那份不带 data/，所以设置留在 ~/.config/sshterm
  ./scripts/build.sh --expect 0.1.0
                                断言版本号就是这一串（发版时对 tag 用）

平台取自 go env GOOS / GOARCH。
EOF
}

clean=0
test=0
package=0
full=0
install=0
expect=''
while [ "$#" -gt 0 ]; do
    case "$1" in
        --clean) clean=1 ;;
        --test) test=1 ;;
        --package) package=1 ;;
        --full) full=1 ;;
        --install) install=1 ;;
        --expect)
            if [ "$#" -lt 2 ]; then
                printf '  [ERR] --expect 后面要跟版本号（不带 v）。\n' >&2
                exit 2
            fi
            expect=$2
            shift
            ;;
        -h | --help)
            usage
            exit 0
            ;;
        *)
            printf '  [ERR] 不认识的参数：%s（用 --help 看用法）\n' "$1" >&2
            exit 2
            ;;
    esac
    shift
done

# --package 只出分发包，--install 装到本机：两件事各说各的产物，只能挑一个。
if [ "$package" -eq 1 ] && [ "$install" -eq 1 ]; then
    printf '  [ERR] --package 只出分发包，--install 装到本机：只能挑一个。\n' >&2
    exit 2
fi

# The script sits in scripts/; the repository is the directory above it, which
# go and mygo both run from.
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
root=$(dirname -- "$script_dir")
build_dir="$root/build"
version_go="$root/internal/app/version.go"

if ! command -v go >/dev/null 2>&1; then
    printf '  [ERR] 找不到 go，请先安装 Go 1.27+。\n' >&2
    exit 1
fi
for file in "$root/mygo.json" "$version_go"; do
    if [ ! -f "$file" ]; then
        printf '  [ERR] 找不到 %s：版本号写在它里面。\n' "$file" >&2
        exit 1
    fi
done

# The version comes from those two files, which have to agree; --expect is only
# an assertion. grep | cut, not awk: under MSYS (git-bash on Windows) an awk
# program that holds `*:` gets rewritten into a path list and never reaches awk.
target=$(grep -m1 '"version"' "$root/mygo.json" | cut -d'"' -f4)
if ! printf '%s' "$target" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$'; then
    printf '  [ERR] mygo.json 的 version 要是 X.Y.Z（可带 -预发布/+构建）：%s\n' "$target" >&2
    exit 1
fi

# grep | cut for the same reason as above; -m1 so a later comment holding the
# same line cannot win.
in_code=$(grep -m1 '^const Version' "$version_go" | cut -d'"' -f2)
if [ -z "$in_code" ]; then
    printf '  [ERR] %s 里没有 const Version = "..."。\n' "$version_go" >&2
    exit 1
fi
if [ "$in_code" != "$target" ]; then
    printf '  [ERR] 版本对不上：internal/app/version.go 是 %s，mygo.json 是 %s：两处一起改。\n' "$in_code" "$target" >&2
    exit 1
fi
if [ -n "$expect" ] && [ "$expect" != "$target" ]; then
    printf '  [ERR] 版本对不上：--expect 是 %s，mygo.json 里是 %s。\n' "$expect" "$target" >&2
    exit 1
fi

# Ask go instead of guessing, so macOS gets build/darwin-arm64/ without a flag.
goos=$(go env GOOS)
goarch=$(go env GOARCH)
platform="$goos/$goarch"
exe="$build_dir/$goos-$goarch/sshterm"
if [ "$goos" = windows ]; then
    exe="$exe.exe"
fi

if [ "$clean" -eq 1 ]; then
    for dir in "$build_dir" "$root/dist"; do
        if [ -d "$dir" ]; then
            rm -rf -- "$dir"
        fi
    done
fi

cd -- "$root"

if [ "$test" -eq 1 ]; then
    go vet ./... || {
        printf '  [ERR] go vet 失败。\n' >&2
        exit 1
    }
    go test ./... || {
        printf '  [ERR] 测试失败。\n' >&2
        exit 1
    }
fi

if [ "$package" -eq 1 ]; then
    go tool mygo build -platform "$platform" -skip-installer -skip-dmg -o dist || {
        printf '  [ERR] 打包失败。\n' >&2
        exit 1
    }
    printf '  [OK] %s v%s\n' "$root/dist" "$target"
    exit 0
fi

mkdir -p -- "$(dirname -- "$exe")"

# A running test instance holds the output file open, and Linux then refuses
# to write it (ETXTBSY, an exec of the truncated binary otherwise): find who
# holds it and say so. macOS has no /proc and allows replacing a running
# binary, so the check only applies where it can.
if [ -d /proc ]; then
    exe_real=$(cd -- "$(dirname -- "$exe")" && pwd)/$(basename -- "$exe")
    pids=''
    for link in /proc/[0-9]*/exe; do
        [ -L "$link" ] || continue
        # Its own variable: $target is the version, and a path must not end up
        # in what the build reports at the end.
        holder_link=$(readlink -- "$link" 2>/dev/null) || continue
        if [ "$holder_link" = "$exe_real" ]; then
            pid=${link#/proc/}
            pid=${pid%/exe}
            pids="${pids:+$pids, }$pid"
        fi
    done
    if [ -n "$pids" ]; then
        printf '  [ERR] 正在运行的 sshterm（PID %s）占着输出文件：先关掉它的窗口再编译。\n' "$pids" >&2
        exit 1
    fi
fi

# mygo 先清空输出目录，所以 exe 旁已有的 data/ —— 便携版的全部档案：设置、主机、
# 语言、窗口位置（ADR-33、ADR-41）—— 会在下一次构建时被一起删掉。构建前把它
# 挪到临时目录，构完再挪回；本来没有就构完建一个空的。失败也挪回来。
out_dir=$(dirname -- "$exe")
stash=''
restore_data() {
    if [ -n "$stash" ]; then
        if [ -d "$stash/data" ] && [ ! -d "$out_dir/data" ]; then
            mkdir -p -- "$out_dir"
            mv -- "$stash/data" "$out_dir/data"
        fi
        rm -rf -- "$stash"
        stash=''
    fi
    mkdir -p -- "$out_dir/data"
}
trap restore_data EXIT
if [ -d "$out_dir/data" ]; then
    stash=$(mktemp -d)
    mv -- "$out_dir/data" "$stash/data"
fi

# mygo writes build/<os>-<arch>/ itself, per out in mygo.json; no staging
# directory, so the artifacts keep matching .mygo-files.
go tool mygo build -platform "$platform" -skip-installer -skip-dmg || {
    printf '  [ERR] 编译失败。\n' >&2
    exit 1
}

# mygo 在 Linux 上每次都会把包也写出来（ADR-11：本应用不随发行），连同三个包
# 要装的 .desktop 与图标、install.sh、PKGBUILD、tar.gz。本地构建只需要直接跑
# 得起来的那一份：可执行文件与 resources 里那几个（libghostty-vt.so、LICENSE、
# icon.png），再加桌面入口要的 <name>.desktop 与 <name>.png（与 wt-go 的
# build/<os>-<arch>/ 同形）。构建失败时上面已经退出，不会覆盖上一个平台目录，
# 这里不必操心。
if [ "$full" -eq 0 ]; then
    (
        cd -- "$(dirname -- "$exe")" || exit 0
        rm -f -- ./*.deb ./*.rpm ./*.tar.gz ./PKGBUILD ./install.sh
        for png in ./*-[0-9]*x[0-9]*.png; do
            [ -e "$png" ] || continue
            rm -f -- "$png"
        done
    )
fi

# 这个目录就是便携版的全部判断（ADR-33、ADR-41）：exe 旁有 data/ 就把
# settings.json、hosts.json 连同 mygo 自己的 locale、window-state.json 都留在
# 这里，不写 ~/.config。与 scripts/build.ps1 同一件事，所以两个平台的本地产物
# 都直接是便携的。
restore_data
trap - EXIT

bytes=$(wc -c <"$exe" | tr -d ' ')
printf '  [OK] %s v%s (%d MB)\n' "$exe" "$target" "$((bytes / 1048576))"

# --install 把这份构建装成这台机器上的一个应用：~/.local/opt 下一个目录，加一份菜单项。
if [ "$install" -eq 1 ]; then
    # macOS 出的是 .app、Windows 出的是安装器，都不是「一个目录 + 一个可执行文件」，
    # 所以这一步只认 Linux 桌面（与 wt-go 的 Scripts/build.sh --install 同一条边界）。
    if [ "$goos" != linux ]; then
        printf '  [ERR] --install 只装 Linux 桌面（macOS 出 .app，Windows 出安装器）。\n' >&2
        exit 1
    fi
    src=$(dirname -- "$exe")
    app_dir="$HOME/.local/opt/sshterm"
    menu_dir="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
    menu_entry="$menu_dir/sshterm.desktop"
    manifest="$src/.mygo-files"
    if [ ! -f "$manifest" ]; then
        printf '  [ERR] 找不到 %s：安装清单由 mygo 写在产物旁边。\n' "$manifest" >&2
        exit 1
    fi
    mkdir -p -- "$app_dir" "$menu_dir"
    # 清单而不是这里再抄一份文件表：mygo 自己的安装器按同一份升级，两边不会各说一套。
    while IFS= read -r entry; do
        case "$entry" in
            # data/ 是便携版的那一半（ADR-33），装到本机的这份不给：设置留在
            # ~/.config/sshterm，关于卡片才写得出「安装版」。菜单项另写，见下。
            '' | data | sshterm.desktop) continue ;;
        esac
        [ -e "$src/$entry" ] || continue
        # 换成名字而不是原地写：跑着的 sshterm 占着可执行文件，Linux 拒绝原地写
        # （ETXTBSY），换掉这个名字总是允许的。
        cp -f -- "$src/$entry" "$app_dir/$entry.new"
        mv -f -- "$app_dir/$entry.new" "$app_dir/$entry"
    done <"$manifest"
    # mygo 写的 Exec 是程序名，只有站在那个目录里才解析得到；装过去的那份写绝对路径。
    sed -e "s|^Exec=.*|Exec=\"$app_dir/sshterm\"|" \
        -e "s|^Icon=.*|Icon=$app_dir/icon.png|" \
        -- "$src/sshterm.desktop" >"$app_dir/sshterm.desktop"
    cp -f -- "$app_dir/sshterm.desktop" "$menu_entry"
    # 菜单会缓存条目；不刷的话新的那颗要等下一次登录才出现。
    if command -v update-desktop-database >/dev/null 2>&1; then
        update-desktop-database "$menu_dir" >/dev/null 2>&1 || true
    fi
    printf '  [OK] 已装 v%s 到 %s（菜单项 %s）\n' "$target" "$app_dir" "$menu_entry"
fi
