VERSION ?= 0.6.0
LDFLAGS := -s -w -X main.version=$(VERSION)
export CGO_ENABLED=0

.PHONY: build run dist clean start-linux start-mac stop status logs check-env

build:
	go build -mod=vendor -ldflags "$(LDFLAGS)" -o codeview .

run: build
	./codeview -root $(or $(ROOT),.)

dist:
	mkdir -p dist
	GOOS=linux   GOARCH=amd64 go build -mod=vendor -ldflags "$(LDFLAGS)" -o dist/codeview-linux-amd64 .
	GOOS=linux   GOARCH=arm64 go build -mod=vendor -ldflags "$(LDFLAGS)" -o dist/codeview-linux-arm64 .
	GOOS=windows GOARCH=amd64 go build -mod=vendor -ldflags "$(LDFLAGS)" -o dist/codeview-windows-amd64.exe .
	GOOS=darwin  GOARCH=amd64 go build -mod=vendor -ldflags "$(LDFLAGS)" -o dist/codeview-darwin-amd64 .
	GOOS=darwin  GOARCH=arm64 go build -mod=vendor -ldflags "$(LDFLAGS)" -o dist/codeview-darwin-arm64 .

clean:
	rm -rf codeview dist

# ---------- 后台运行 ----------
# Linux / Mac 各一个入口，命令一样，只是用对应平台的二进制（没有就先编译）。
# 可重复执行：已经在运行就先停掉再启动，等于重启。
#
# 配置写在本地 .env（不提交，从 .env.example 复制）：ROOT 必填，ADDR / ARGS 可选。
# 没有 .env 时 start-* 直接报错。命令行传的变量优先，例如临时换端口：
#   make start-linux ADDR=127.0.0.1:9090
#
#   cp .env.example .env && vi .env
#   make start-linux        # WSL / Linux
#   make start-mac          # Mac（Intel / Apple 芯片自动识别）
#   make status / make logs / make stop

ENV_FILE ?= .env
ifneq ($(wildcard $(ENV_FILE)),)
include $(ENV_FILE)
endif

ADDR    ?= 127.0.0.1:8080
ARGS    ?=
PIDFILE ?= codeview.pid
LOGFILE ?= codeview.log
ARCH    ?= $(shell uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')
SRCS    := $(wildcard *.go web/* third_party/mermaid/*) go.mod

# 停掉 pid 文件里的进程，等它退出（释放端口）
define stop_cmd
	@if [ -f $(PIDFILE) ] && kill $$(cat $(PIDFILE)) 2>/dev/null; then \
		for i in 1 2 3 4 5 6 7 8 9 10; do kill -0 $$(cat $(PIDFILE)) 2>/dev/null || break; sleep 0.5; done; \
		echo "已停止 pid $$(cat $(PIDFILE))"; \
	fi
	@rm -f $(PIDFILE)
endef

# $(call start_cmd,二进制)：先停旧进程，再 nohup 后台启动，写 pid 和日志
define start_cmd
	$(stop_cmd)
	nohup $(1) -root $(ROOT) -addr "$(ADDR)" $(ARGS) >>$(LOGFILE) 2>&1 & echo $$! > $(PIDFILE)
	@sleep 1; if kill -0 $$(cat $(PIDFILE)) 2>/dev/null; then \
		echo "已启动 pid $$(cat $(PIDFILE))  http://$(ADDR)  日志 $(LOGFILE)"; \
	else \
		echo "启动失败，日志最后几行："; tail -n 20 $(LOGFILE); rm -f $(PIDFILE); exit 1; \
	fi
endef

# start-* 先检查 .env，再编译、启动
check-env:
	@if [ ! -f $(ENV_FILE) ]; then echo "缺少 $(ENV_FILE)：cp .env.example $(ENV_FILE) 后填好 ROOT 再运行" >&2; exit 1; fi
	@if [ -z "$(strip $(ROOT))" ]; then echo "$(ENV_FILE) 里没有设置 ROOT" >&2; exit 1; fi

dist/codeview-linux-%: $(SRCS)
	mkdir -p dist
	GOOS=linux GOARCH=$* go build -mod=vendor -ldflags "$(LDFLAGS)" -o $@ .

dist/codeview-darwin-%: $(SRCS)
	mkdir -p dist
	GOOS=darwin GOARCH=$* go build -mod=vendor -ldflags "$(LDFLAGS)" -o $@ .

# Linux（WSL Ubuntu 等）后台启动 / 重启
start-linux: check-env dist/codeview-linux-$(ARCH)
	$(call start_cmd,./dist/codeview-linux-$(ARCH))

# Mac 后台启动 / 重启
start-mac: check-env dist/codeview-darwin-$(ARCH)
	$(call start_cmd,./dist/codeview-darwin-$(ARCH))

stop:
	$(stop_cmd)

status:
	@if [ -f $(PIDFILE) ] && kill -0 $$(cat $(PIDFILE)) 2>/dev/null; then \
		echo "运行中 pid $$(cat $(PIDFILE))"; else echo "未运行"; fi

logs:
	tail -f $(LOGFILE)
