@echo off
chcp 65001 >nul
rem eeRouter 一键启动脚本：切换到脚本所在目录后启动服务并打开浏览器。
rem 首次运行且缺少 config.yaml 时会进入配置向导（默认 lite 模式，无需外部服务）。
cd /d "%~dp0"

if not exist "eerouter.exe" (
	echo 未找到 eerouter.exe，请确认已完整解压安装包。
	pause
	exit /b 1
)

eerouter.exe -config config.yaml -open %*
if errorlevel 1 pause
