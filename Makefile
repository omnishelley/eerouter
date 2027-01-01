# eeRouter - easy enterprise AI Router
SHELL := /bin/bash
GO ?= go
CONFIG ?= config.yaml

.PHONY: help deps build build-web build-backend run dev-backend dev-web test typecheck clean

help:
	@echo "eeRouter 常用命令："
	@echo "  make deps          安装后端 Go 依赖与前端 npm 依赖"
	@echo "  make build         构建前端静态资源与后端二进制"
	@echo "  make run           构建并启动服务（读取 $(CONFIG)）"
	@echo "  make dev-backend   仅构建并启动后端（:8011）"
	@echo "  make dev-web       启动 Vite 开发服务器（:5173，代理 /api 与 /v1 到 :8011）"
	@echo "  make test          运行后端全部测试（集成测试需要可连接的 MySQL 与 Redis；lite 测试无需外部服务）"
	@echo "  make typecheck     前端 TypeScript 类型检查"
	@echo "  make clean         清理前端构建产物与后端二进制"

deps:
	cd backend && $(GO) mod download
	cd web && npm install

build: build-web build-backend

build-web:
	cd web && npm run build

build-backend:
	cd backend && $(GO) build -o bin/eerouter ./cmd/eerouter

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
	rm -rf web/dist backend/bin
