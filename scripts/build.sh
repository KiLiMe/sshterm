#!/usr/bin/env bash
# sshterm build script
#   ./scripts/build.sh             -> mygo packages build/<os>-<arch>/sshterm (real testing uses this)
#   ./scripts/build.sh --test      -> go vet and go test before building
#   ./scripts/build.sh --clean     -> delete build/ and dist/ first
#   ./scripts/build.sh --package   -> distribution only: go tool mygo build -o dist (no installer)
#   ./scripts/build.sh --expect 0.1.0
#                                  -> assert the version is that string (a release checks the tag)
#
# The icon, version info, manifest and native library are injected by mygo at
# package time (go build cannot carry resources), so a local build matches the
# release. The output directory comes from out in mygo.json (build/), and its
# name carries the platform so the upgrade manifest .mygo-files lines up with
# the artifacts: build/ and dist/ are in .gitignore.
#
# Two files hold the version — internal/app/version.go for the program,
# mygo.json for the packager — and both are checked here, so a release cannot
# be labelled one version and built from another. --expect only says which
# string the tag has to be.
set -euo pipefail

usage() {
    cat <<'EOF'
用法：
  ./scripts/build.sh            构建到 build/<os>-<arch>/sshterm（真机测试就用它）
  ./scripts/build.sh --test     编译前先跑 go vet 与 go test
  ./scripts/build.sh --clean    先删掉 build 与 dist 目录再编译
  ./scripts/build.sh --package  只出分发包：go tool mygo build -o dist（不造安装器）
  ./scripts/build.sh --expect 0.1.0
                                断言版本号就是这一串（发版时对 tag 用）

平台取自 go env GOOS / GOARCH。
EOF
}

clean=0
test=0
package=0
expect=''
while [ "$#" -gt 0 ]; do
    case "$1" in
        --clean) clean=1 ;;
        --test) test=1 ;;
        --package) package=1 ;;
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

# mygo writes build/<os>-<arch>/ itself, per out in mygo.json; no staging
# directory, so the artifacts keep matching .mygo-files.
go tool mygo build -platform "$platform" -skip-installer -skip-dmg || {
    printf '  [ERR] 编译失败。\n' >&2
    exit 1
}

bytes=$(wc -c <"$exe" | tr -d ' ')
printf '  [OK] %s v%s (%d MB)\n' "$exe" "$target" "$((bytes / 1048576))"