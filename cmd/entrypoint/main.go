package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"queueservice/internal/server"
	"strconv"
	"syscall"
	"time"
)

const (
	defaultPort     = 8080
	defaultLogPath  = "logs"
	defaultLogFile  = "api.log"
	defaultLogLevel = "info"
)

// opts - структура для хранения опций
type opts struct {
	port     int
	logPath  string
	logFile  string
	logLevel string
}

// parseFlag - парсинг флага порта
func parseFlag() opts {
	var port int
	var resPort string
	var logPath string
	var logFile string
	var logLevel string

	flag.IntVar(&port, "port", 0, "Порт прослушивающий входящие соединения, по умолчанию 8080")
	flag.StringVar(&logPath, "logdir", defaultLogPath, "Путь к директории логов")
	flag.StringVar(&logFile, "logfile", defaultLogFile, "Имя файла логов")
	flag.StringVar(&logLevel, "loglevel", defaultLogLevel, "Уровень логирования")
	flag.Parse()

	if port == 0 {
		resPort = os.Getenv("PORT")
		if len(resPort) == 0 {
			resPort = fmt.Sprintf("%d", defaultPort)
		}
		port, _ = strconv.Atoi(resPort)
	}

	return opts{
		port:     port,
		logPath:  logPath,
		logFile:  logFile,
		logLevel: logLevel,
	}
}

func main() {
	cfg := parseFlag()

	// инициализация ротации логов
	initLogRotator(filepath.Join(cfg.logPath, cfg.logFile))

	// установка уровня логирования
	setLogLevels(cfg.logLevel)

	log.Infof("Порт: %d\nЛоги: %s\nУровень логирования: %s", cfg.port, filepath.Join(cfg.logPath, cfg.logFile), log.Level().String())

	router := server.New("", cfg.port)

	go router.Run()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	log.Warn("Останавливаем сервер")
	router.Shutdown(ctx)
}
