.PHONY: all

ENTRY_POINT := "./cmd/entrypoint"
BIN_NAME := "./apigateway"
BIN_DIR := "./bin"
LDFLAGS:=-ldflags="-s -w"
FLAG := --port=8010 --logdir=logs --logfile=api.log --loglevel=debug
LOG_DIR := logs
RM := rm -rf

all: build run

build:
	@echo "Локальная сборка..."
	@go build $(LDFLAGS) -o $(BIN_DIR)/$(BIN_NAME) $(ENTRY_POINT)
	@echo "Скомпилировано: $(BIN_DIR)/$(BIN_NAME)"

run:
	@echo "Запуск: $(BIN_DIR)/$(BIN_NAME) $(FLAG)"
	@$(BIN_DIR)/$(BIN_NAME) $(FLAG)

test:
	@echo "Запуск тестов..."
	@go test ./... -race -v

clean:
	@echo "Очистка..."
	@$(RM) $(BIN_DIR)/$(BIN_NAME)
	@$(RM) $(LOG_DIR)
