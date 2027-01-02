#!/bin/sh
# eeRouter 一键安装脚本（Linux / macOS）
#
# 用法：
#   curl -fsSL https://raw.githubusercontent.com/omnishelley/eerouter/main/scripts/install.sh | sh
#   curl -fsSL .../install.sh | sh -s -- -v v0.1.0
#
# 环境变量：
#   EEROUTER_VERSION      指定版本号（默认取最新 Release）
#   EEROUTER_INSTALL_DIR  安装目录（默认 ~/.local/share/eerouter）
set -eu

REPO="omnishelley/eerouter"
VERSION="${EEROUTER_VERSION:-}"
INSTALL_DIR="${EEROUTER_INSTALL_DIR:-$HOME/.local/share/eerouter}"

usage() {
	cat <<'EOF'
用法: install.sh [-v 版本号] [-d 安装目录]

  -v, --version VERSION   安装指定版本（如 v0.1.0），默认取最新 Release
  -d, --dir DIR           安装目录，默认 ~/.local/share/eerouter
  -h, --help              显示本帮助

安装完成后运行: cd <安装目录> && ./start.sh
首次启动会进入配置向导（默认 lite 模式，无需 MySQL / Redis）。
EOF
}

while [ $# -gt 0 ]; do
	case "$1" in
	-v | --version)
		[ $# -ge 2 ] || { echo "缺少版本号" >&2; exit 1; }
		VERSION="$2"
		shift 2
		;;
	-d | --dir)
		[ $# -ge 2 ] || { echo "缺少安装目录" >&2; exit 1; }
		INSTALL_DIR="$2"
		shift 2
		;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		echo "未知参数: $1" >&2
		usage >&2
		exit 1
		;;
	esac
done

fetch() {
	# fetch <url> <output-file>
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL "$1" -o "$2"
	elif command -v wget >/dev/null 2>&1; then
		wget -qO "$2" "$1"
	else
		echo "需要 curl 或 wget 才能下载，请先安装其中之一。" >&2
		exit 1
	fi
}

fetch_stdout() {
	# fetch_stdout <url>
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL "$1"
	elif command -v wget >/dev/null 2>&1; then
		wget -qO- "$1"
	else
		echo "需要 curl 或 wget 才能下载，请先安装其中之一。" >&2
		exit 1
	fi
}

sha256_of() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | awk '{print $1}'
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | awk '{print $1}'
	else
		return 1
	fi
}

main() {
	case "$(uname -s)" in
	Linux) os="linux" ;;
	Darwin) os="darwin" ;;
	*)
		echo "不支持的操作系统: $(uname -s)（仅支持 Linux 与 macOS）" >&2
		exit 1
		;;
	esac

	case "$(uname -m)" in
	x86_64 | amd64) arch="amd64" ;;
	aarch64 | arm64) arch="arm64" ;;
	*)
		echo "不支持的 CPU 架构: $(uname -m)" >&2
		exit 1
		;;
	esac

	if [ -z "$VERSION" ]; then
		VERSION=$(fetch_stdout "https://api.github.com/repos/${REPO}/releases/latest" |
			sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)
		if [ -z "$VERSION" ]; then
			echo "无法获取最新版本号，请使用 -v 指定版本（例如 -v v0.1.0）。" >&2
			exit 1
		fi
	fi

	archive="eerouter-${VERSION}-${os}-${arch}.tar.gz"
	base_url="https://github.com/${REPO}/releases/download/${VERSION}"

	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT INT TERM

	echo "下载 ${base_url}/${archive} ..."
	fetch "${base_url}/${archive}" "${tmp}/${archive}"

	if fetch "${base_url}/checksums.txt" "${tmp}/checksums.txt" 2>/dev/null; then
		expected="$(grep " ${archive}\$" "${tmp}/checksums.txt" | awk '{print $1}' | head -n 1 || true)"
		if [ -n "$expected" ]; then
			if actual="$(sha256_of "${tmp}/${archive}")"; then
				if [ "$actual" != "$expected" ]; then
					echo "sha256 校验失败：期望 ${expected}，实际 ${actual}" >&2
					exit 1
				fi
				echo "sha256 校验通过"
			fi
		fi
	fi

	tar -xzf "${tmp}/${archive}" -C "$tmp"
	src="${tmp}/eerouter-${VERSION}-${os}-${arch}"
	if [ ! -d "$src" ]; then
		src="$(find "$tmp" -mindepth 1 -maxdepth 1 -type d | head -n 1)"
	fi
	if [ -z "$src" ] || [ ! -f "${src}/eerouter" ]; then
		echo "解压后的安装包内容不完整。" >&2
		exit 1
	fi

	mkdir -p "$INSTALL_DIR"
	# 仅更新程序与脚本，保留已有的 config.yaml、SQLite 数据库等用户数据。
	cp "${src}/eerouter" "${INSTALL_DIR}/eerouter.new"
	chmod +x "${INSTALL_DIR}/eerouter.new"
	mv "${INSTALL_DIR}/eerouter.new" "${INSTALL_DIR}/eerouter"
	cp "${src}/start.sh" "${INSTALL_DIR}/start.sh"
	chmod +x "${INSTALL_DIR}/start.sh"
	cp "${src}/config.example.yaml" "${INSTALL_DIR}/config.example.yaml"
	cp "${src}/LICENSE" "${INSTALL_DIR}/LICENSE"

	echo ""
	echo "eeRouter ${VERSION} 已安装到 ${INSTALL_DIR}"
	echo "启动方式："
	echo "  cd \"${INSTALL_DIR}\" && ./start.sh"
	echo "首次启动会进入配置向导（默认 lite 模式，直接回车即可），随后自动打开浏览器。"
}

main
