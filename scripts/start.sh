#!/bin/sh
# eeRouter 一键启动脚本：切换到脚本所在目录后启动服务并打开浏览器。
# 首次运行且缺少 config.yaml 时会进入配置向导（默认 lite 模式，无需外部服务）。
set -e
cd "$(dirname "$0")"

if [ ! -x ./eerouter ]; then
	echo "未找到可执行的 ./eerouter，请确认已完整解压安装包。" >&2
	exit 1
fi

exec ./eerouter -config config.yaml -open "$@"
