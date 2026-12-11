VERSION ?= 0.6.0
LDFLAGS := -s -w -X main.version=$(VERSION)
export CGO_ENABLED=0

# 不带目标执行 make 时打印帮助
.DEFAULT_GOAL := help

.PHONY: help build run run-d stop dist clean check-env

# ---------- 配置 ----------
# 本地 .env（不提交，cp .env.example .env）：ROOT 必填，ADDR / ARGS 可选。
# 命令行传的变量优先，例如临时换端口：make run-d ADDR=127.0.0.1:9090
ENV_FILE ?= .env
ifneq ($(wildcard $(ENV_FILE)),)
include $(ENV_FILE)
endif

ADDR    ?= 127.0.0.1:8080
ARGS    ?=
PIDFILE ?= codeview.pid
LOGFILE ?= codeview.log
SRCS    := $(wildcard *.go web/* third_party/mermaid/*) go.mod

help: ## 显示这份帮助
	@echo "用法: make <目标> [变量=值 ...]"
	@echo
	@awk 'BEGIN { FS = ":.*## " } /^[a-zA-Z_-]+:.*## / { printf "  \033[36m%-8s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo
	@echo "配置: ROOT ADDR ARGS 写在 .env（cp .env.example .env），命令行传的优先"

# 当前平台（Linux / Mac 都一样）的二进制；源码有改动才重新编译
codeview: $(SRCS)
	go build -mod=vendor -ldflags "$(LDFLAGS)" -o codeview .

build: codeview ## 编译当前平台的 ./codeview

# 停掉 pid 文件记录的 codeview（确认进程名，避免误杀复用了 pid 的其他进程），等它退出释放端口
define stop_cmd
	@pid=$$(cat $(PIDFILE) 2>/dev/null); \
	if [ -n "$$pid" ] && ps -p $$pid -o comm= 2>/dev/null | grep -q codeview && kill $$pid 2>/dev/null; then \
		for i in 1 2 3 4 5 6 7 8 9 10; do kill -0 $$pid 2>/dev/null || break; sleep 0.5; done; \
		echo "已停止 pid $$pid"; \
	fi; \
	rm -f $(PIDFILE)
endef

check-env:
	@if [ ! -f $(ENV_FILE) ]; then echo "缺少 $(ENV_FILE)：cp .env.example $(ENV_FILE) 后填好 ROOT 再运行" >&2; exit 1; fi
	@if [ -z "$(strip $(ROOT))" ]; then echo "$(ENV_FILE) 里没有设置 ROOT" >&2; exit 1; fi

run: check-env codeview ## 前台运行（已有实例在跑会先停掉），Ctrl-C 退出
	$(stop_cmd)
	@echo $$$$ > $(PIDFILE); exec ./codeview -root $(ROOT) -addr "$(ADDR)" $(ARGS)

run-d: check-env codeview ## 后台运行（已有实例在跑会先停掉），日志 codeview.log
	$(stop_cmd)
	@nohup ./codeview -root $(ROOT) -addr "$(ADDR)" $(ARGS) >>$(LOGFILE) 2>&1 & echo $$! > $(PIDFILE)
	@sleep 1; pid=$$(cat $(PIDFILE)); if kill -0 $$pid 2>/dev/null; then \
		echo "已在后台启动 pid $$pid  http://$(ADDR)  日志 $(LOGFILE)"; \
	else \
		echo "启动失败，日志最后几行："; tail -n 20 $(LOGFILE); rm -f $(PIDFILE); exit 1; \
	fi

stop: ## 停止 codeview（run 或 run-d 启动的）
	$(stop_cmd)

dist: ## 编译全部平台到 dist/
	mkdir -p dist
	GOOS=linux   GOARCH=amd64 go build -mod=vendor -ldflags "$(LDFLAGS)" -o dist/codeview-linux-amd64 .
	GOOS=linux   GOARCH=arm64 go build -mod=vendor -ldflags "$(LDFLAGS)" -o dist/codeview-linux-arm64 .
	GOOS=windows GOARCH=amd64 go build -mod=vendor -ldflags "$(LDFLAGS)" -o dist/codeview-windows-amd64.exe .
	GOOS=darwin  GOARCH=amd64 go build -mod=vendor -ldflags "$(LDFLAGS)" -o dist/codeview-darwin-amd64 .
	GOOS=darwin  GOARCH=arm64 go build -mod=vendor -ldflags "$(LDFLAGS)" -o dist/codeview-darwin-arm64 .

clean: ## 删除编译产物
	rm -rf codeview dist
