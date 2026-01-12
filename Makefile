ifeq ($(OS),Windows_NT)
    # Windows 环境：使用 PowerShell 获取时间戳（%s 格式）
    MAKEFILE_BUILD_START_UNIX := $(shell powershell -Command "(Get-Date -UnixTimeSeconds).ToString()")
else
    # Unix/Linux/macOS 环境：使用原生 date 命令
    MAKEFILE_BUILD_START_UNIX := $(shell date +%s)
endif
export MAKEFILE_BUILD_START_UNIX
include .env
docker-dev:
	docker compose  -f deploy/docker-compose.yaml up -d
