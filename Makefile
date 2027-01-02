# eeRouter - easy enterprise AI Router
SHELL := /bin/bash
GO ?= go
CONFIG ?= config.yaml
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
WEB_EMBED_DIR := backend/internal/webui/dist
RELEASE_DIR := dist
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

.PHONY: help deps build build-web sync-web-dist build-backend release run dev-backend dev-web test typecheck clean

help:
	@echo "eeRouter 常用命令："
	@echo "  make deps            安装后端 Go 依赖与前端 npm 依赖"
	@echo "  make build           构建前端静态资源与后端二进制（前端内嵌进二进制）"
	@echo "  make release         交叉编译各平台并打包到 dist/（VERSION=v0.1.0 可指定版本号）"
	@echo "  make run             构建并启动服务（读取 $(CONFIG)）"
	@echo "  make dev-backend     仅构建并启动后端（:8011）"
	@echo "  make dev-web         启动 Vite 开发服务器（:5173，代理 /api 与 /v1 到 :8011）"
	@echo "  make test            运行后端全部测试（集成测试需要可连接的 MySQL 与 Redis；lite 测试无需外部服务）"
	@echo "  make typecheck       前端 TypeScript 类型检查"
	@echo "  make clean           清理前端构建产物、内嵌资源、后端二进制与 release 产物"

deps:
	cd backend && $(GO) mod download
	cd web && npm install

build: build-web
	$(MAKE) build-backend

build-web:
	cd web && npm run build

# 将 web/dist 复制到后端目录，供 -tags webdist 内嵌进二进制。
sync-web-dist:
	rm -rf $(WEB_EMBED_DIR)
	mkdir -p $(WEB_EMBED_DIR)
	@if [ -f web/dist/index.html ]; then cp -r web/dist/. $(WEB_EMBED_DIR)/; fi

build-backend: sync-web-dist
	cd backend && if [ -f internal/webui/dist/index.html ]; then \
		$(GO) build -tags webdist -trimpath -ldflags "$(LDFLAGS)" -o bin/eerouter ./cmd/eerouter; \
	else \
		$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/eerouter ./cmd/eerouter; \
	fi

release: build-web
	$(MAKE) sync-web-dist
	@set -e; \
	rm -rf $(RELEASE_DIR); \
	mkdir -p $(RELEASE_DIR); \
	for platform in $(PLATFORMS); do \
		os=$${platform%/*}; arch=$${platform#*/}; \
		bin=eerouter; [ "$$os" = windows ] && bin=eerouter.exe; \
		name=eerouter-$(VERSION)-$$os-$$arch; \
		stage=$(RELEASE_DIR)/$$name; \
		mkdir -p $$stage; \
		(cd backend && CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -tags webdist -trimpath \
			-ldflags "$(LDFLAGS)" -o ../$$stage/$$bin ./cmd/eerouter); \
		cp config.example.yaml LICENSE $$stage/; \
		if [ "$$os" = windows ]; then \
			cp scripts/start.bat $$stage/; \
			if command -v zip >/dev/null 2>&1; then \
				(cd $$stage && zip -qr ../$$name.zip *); \
			else \
				(cd $$stage && python3 -m zipfile -c ../$$name.zip *); \
			fi; \
		else \
			cp scripts/start.sh $$stage/; \
			chmod +x $$stage/start.sh; \
			tar -C $(RELEASE_DIR) -czf $(RELEASE_DIR)/$$name.tar.gz $$name; \
		fi; \
		rm -rf $$stage; \
	done; \
	(cd $(RELEASE_DIR) && sha256sum *.tar.gz *.zip > checksums.txt); \
	ls -lh $(RELEASE_DIR)

run: build
	./backend/bin/eerouter -config $(CONFIG)

dev-backend: build-backend
	./backend/bin/eerouter -config $(CONFIG)

dev-web:
	cd web && npm run dev

test:
	cd backend && $(GO) test ./...

typecheck:
	cd web && npm run typecheck

clean:
	rm -rf web/dist $(WEB_EMBED_DIR) backend/bin $(RELEASE_DIR)
