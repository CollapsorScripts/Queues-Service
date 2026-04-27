package logger

// Logger - интерфейс описывающий уровень логирования на основе уровней. По умолчанию
// реализация Logger предоставляется пакетом и может быть получена
// вызовом (*Backend).Logger.
type Logger interface {
	// Tracef форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelTrace.
	Tracef(format string, params ...any)

	// Debugf форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelDebug.
	Debugf(format string, params ...any)

	// Infof форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelInfo.
	Infof(format string, params ...any)

	// Warnf форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelWarn.
	Warnf(format string, params ...any)

	// Errorf форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelError.
	Errorf(format string, params ...any)

	// Criticalf форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelCritical.
	Criticalf(format string, params ...any)

	// Trace форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelTrace.
	Trace(v ...any)

	// Debug форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelDebug.
	Debug(v ...any)

	// Info форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelInfo.
	Info(v ...any)

	// Warn форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelWarn.
	Warn(v ...any)

	// Error форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelError.
	Error(v ...any)

	// Critical форматирует сообщение согласно спецификатору и записывает в лог с уровнем LevelCritical.
	Critical(v ...any)

	// Level возвращает текущий уровень логирования.
	Level() Level

	// SetLevel устанавливает уровень логирования.
	SetLevel(level Level)
}
