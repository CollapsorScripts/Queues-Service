package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"queueservice/internal/server"
	"queueservice/pkg/logger"

	"github.com/jrick/logrotate/rotator"
)

// logWriter - реализация интерфейса io.Writer для записи логов
// записывает данные в стандартный вывод
type logWriter struct{}

func (logWriter) Write(p []byte) (n int, err error) {
	_, _ = os.Stdout.Write(p)
	_, _ = logRotatorPipe.Write(p)
	return len(p), nil
}

var (
	backendLog = logger.NewBackend(logWriter{})

	logRotator *rotator.Rotator

	logRotatorPipe *io.PipeWriter

	log       = backendLog.Logger("MAIN")
	serverLog = backendLog.Logger("SERVER")
)

// init - инициализирует глобальные переменные логгера
func init() {
	server.UseLogger(serverLog)
}

// subsystemLoggers - карта, связывающая идентификатор подсистемы с соответствующим логгером
var subsystemLoggers = map[string]logger.Logger{
	"MAIN":   log,
	"SERVER": serverLog,
}

// initLogRotator - инициализирует ротацию логов
// создает директорию для логов, если она не существует, и запускает ротацию
func initLogRotator(logFile string) {
	logDir, _ := filepath.Split(logFile)
	err := os.MkdirAll(logDir, 0700)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка при создании директории для логов: %v\n", err)
		os.Exit(1)
	}
	r, err := rotator.New(logFile, 10*1024, false, 3)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка при создании файла для логов: %v\n", err)
		os.Exit(1)
	}

	pr, pw := io.Pipe()
	go func() { _ = r.Run(pr) }()

	logRotator = r
	logRotatorPipe = pw
}

// setLogLevel - устанавливает уровень логирования для указанной подсистемы
// logLevel должен быть одним из допустимых уровней логирования (trace, debug, info, warn, error, critical)
// если logLevel не является допустимым, уровень логирования устанавливается на info
// если subsystemID не является допустимым, функция ничего не делает
func setLogLevel(subsystemID string, logLevel string) {
	// Ищем логгер для указанной подсистемы
	loggers, ok := subsystemLoggers[subsystemID]
	if !ok {
		return
	}

	// Преобразуем строку уровня логирования в соответствующий уровень
	level, _ := logger.LevelFromString(logLevel)
	loggers.SetLevel(level)
}

// setLogLevels - устанавливает уровень логирования для всех подсистем
// logLevel должен быть одним из допустимых уровней логирования (trace, debug, info, warn, error, critical)
// если logLevel не является допустимым, уровень логирования устанавливается на info
func setLogLevels(logLevel string) {
	// Каждая подсистема получает новый логгер с указанным уровнем логирования
	// Если logLevel не является допустимым, уровень логирования устанавливается на info
	// Если subsystemID не является допустимым, функция ничего не делает
	for subsystemID := range subsystemLoggers {
		setLogLevel(subsystemID, logLevel)
	}
}
