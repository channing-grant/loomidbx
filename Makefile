.PHONY: help dev build test clean

help:
	@echo "可用命令："
	@echo "  make dev          - 启动开发环境（前后端分离）"
	@echo "  make build        - 构建生产版本"
	@echo "  make test         - 运行测试"
	@echo "  make clean        - 清理构建产物"

dev:
	@echo "启动后端..."
	cd backend && go run ./cmd/server &
	@echo "启动前端..."
	cd frontend && pnpm dev

build:
	@echo "构建前端..."
	cd frontend && pnpm install && pnpm build
	@echo "嵌入前端到后端..."
	cp -r frontend/dist backend/internal/embed/dist
	@echo "构建后端..."
	cd backend && go build -o ../dist/loomidbx ./cmd/server

test:
	cd backend && go test ./...
	cd frontend && pnpm test

clean:
	rm -rf backend/internal/embed/dist
	rm -rf frontend/dist
	rm -rf dist/
