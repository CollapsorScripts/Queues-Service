package server

import (
	"queueservice/pkg/logger"
)

// log - глобальный логгер для пакета server
var log logger.Logger

// Инициализация логгера
func init() {
	DisableLog()
}

// DisableLog - отключает все логирование библиотеки. Логирование отключено
// по умолчанию до тех пор, пока не будет вызван UseLogger или SetLogWriter.
func DisableLog() {
	UseLogger(logger.Disabled)
}

// UseLogger - устанавливает логгер для пакета server. Должно быть использовано
// вместо SetLogWriter, если вызывающий код также использует logger.
func UseLogger(logg logger.Logger) {
	log = logg
}

// pickNoun - возвращает единственное или множественное слово в зависимости
// от количества n.
func pickNoun(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}
