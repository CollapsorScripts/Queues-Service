package logger

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// defaultFlags - параметр  задает изменения в стандартном поведении логгера. Он устанавливается
// во время инициализации пакета и настраивается с помощью переменной среды LOGFLAGS.
// Новые бэкенды логгера могут переопределять эти стандартные флаги с помощью WithFlags.
var defaultFlags uint32

// Флаги для изменения поведения бэкэнда.
const (
	// Llongfile изменяет вывод логгера, чтобы включал полный путь и номер строки
	// вызвавшего места, например /a/b/c/main.go:123.
	Llongfile uint32 = 1 << iota

	// Lshortfile изменяет вывод логгера, чтобы включал только имя файла и номер строки
	// вызвавшего места, например main.go:123.  Переопределяет Llongfile.
	Lshortfile
)

// Считывайте флаги логгера из переменной среды LOGFLAGS. Можно установить несколько флагов одновременно, разделяя их запятыми.
func init() {
	for f := range strings.SplitSeq(os.Getenv("LOGFLAGS"), ",") {
		switch f {
		case "longfile":
			defaultFlags |= Llongfile
		case "shortfile":
			defaultFlags |= Lshortfile
		}
	}
}

// Level - это уровень, на котором настроен регистратор. Все сообщения, отправленные на уровень ниже текущего, фильтруются.
type Level uint32

// Level - константы уровней логирования.
const (
	LevelTrace Level = iota
	LevelDebug
	LevelInfo
	LevelWarn
	LevelError
	LevelCritical
	LevelOff
)

// levelStrs определяет читаемые имена для каждого уровня логирования.
var levelStrs = [...]string{"TRC", "DBG", "INF", "WRN", "ERR", "CRT", "OFF"}

// LevelFromString возвращает уровень на основе входной строки s. Если входная
// строка не может быть интерпретирована как допустимый уровень логирования,
// возвращается уровень info и false.
func LevelFromString(s string) (l Level, ok bool) {
	switch strings.ToLower(s) {
	case "trace", "trc":
		return LevelTrace, true
	case "debug", "dbg":
		return LevelDebug, true
	case "info", "inf":
		return LevelInfo, true
	case "warn", "wrn":
		return LevelWarn, true
	case "error", "err":
		return LevelError, true
	case "critical", "crt":
		return LevelCritical, true
	case "off":
		return LevelOff, true
	default:
		return LevelInfo, false
	}
}

// String возвращает тег регистратора, используемый в сообщениях журнала, или "OFF"
// если уровень не будет генерировать никаких сообщений журнала.
func (l Level) String() string {
	if l >= LevelOff {
		return "OFF"
	}
	return levelStrs[l]
}

// NewBackend creates a logger backend from a Writer.
func NewBackend(w io.Writer, opts ...BackendOption) *Backend {
	b := &Backend{w: w, flag: defaultFlags}
	for _, o := range opts {
		o(b)
	}
	return b
}

// Backend is a logging backend.  Subsystems created from the backend write to
// the backend's Writer.  Backend provides atomic writes to the Writer from all
// subsystems.
type Backend struct {
	w    io.Writer
	mu   sync.Mutex // ensures atomic writes
	flag uint32
}

// BackendOption - функция, используемая для изменения поведения бэкэнда.
type BackendOption func(b *Backend)

// WithFlags - конфигурирует бэкэнд для использования указанных флагов вместо
// использования пакетных настроек, определенных через переменную окружения LOGFLAGS.
func WithFlags(flags uint32) BackendOption {
	return func(b *Backend) {
		b.flag = flags
	}
}

// bufferPool - пул свободных байтовых срезов, используемый для временного буферирования
// сообщений журнала перед их выводом.
var bufferPool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 120)
		return &b // указатель на срез, чтобы избежать упаковки выделенной памяти
	},
}

// buffer - возвращает байтовый срез из пула свободных срезов. Если в пуле нет
// свободных срезов, выделяется новый. Возвращаемый срез должен быть возвращен
// в пул через recycleBuffer, когда вызывающий код закончил с ним работать.
func buffer() *[]byte {
	return bufferPool.Get().(*[]byte)
}

// recycleBuffer - помещает предоставленный байтовый срез обратно в пул свободных срезов,
// который должен был быть получен через buffer.
func recycleBuffer(b *[]byte) {
	*b = (*b)[:0]
	bufferPool.Put(b)
}

// Из пакета stdlib log.
// Дешевый преобразование целого числа в десятичное ASCII-число фиксированной ширины. Задайте отрицательную ширину, чтобы избежать
// заполнения нулями.
func itoa(buf *[]byte, i int, wid int) {
	// Составьте десятичную дробь в обратном порядке
	var b [20]byte
	bp := len(b) - 1
	for i >= 10 || wid > 1 {
		wid--
		q := i / 10
		b[bp] = byte('0' + i - q*10)
		bp--
		i = q
	}
	// i < 10
	b[bp] = byte('0' + i)
	*buf = append(*buf, b[bp:]...)
}

// Форматирует заголовок в формате 'YYYY-MM-DD hh:mm:ss.sss [LVL] TAG: '.
// Если указаны флаги Lshortfile или Llongfile, имя файла и номер строки
// включаются после тега и перед финальным двоеточием.
func formatHeader(buf *[]byte, t time.Time, lvl, tag string, file string, line int) {
	year, month, day := t.Date()
	hour, min, sec := t.Clock()
	ms := t.Nanosecond() / 1e6

	itoa(buf, year, 4)
	*buf = append(*buf, '-')
	itoa(buf, int(month), 2)
	*buf = append(*buf, '-')
	itoa(buf, day, 2)
	*buf = append(*buf, ' ')
	itoa(buf, hour, 2)
	*buf = append(*buf, ':')
	itoa(buf, min, 2)
	*buf = append(*buf, ':')
	itoa(buf, sec, 2)
	*buf = append(*buf, '.')
	itoa(buf, ms, 3)
	*buf = append(*buf, " ["...)
	*buf = append(*buf, lvl...)
	*buf = append(*buf, "] "...)
	*buf = append(*buf, tag...)
	if file != "" {
		*buf = append(*buf, ' ')
		*buf = append(*buf, file...)
		*buf = append(*buf, ':')
		itoa(buf, line, -1)
	}
	*buf = append(*buf, ": "...)
}

// calldepth - глубина вызова функции callsite относительно вызова
// подсистемного логгера. Используется для восстановления имени файла и номера строки
// при указании флагов Lshortfile или Llongfile.
const calldepth = 3

// callsite возвращает имя файла и номер строки вызова функции
// логгера подсистемы.
func callsite(flag uint32) (string, int) {
	_, file, line, ok := runtime.Caller(calldepth)
	if !ok {
		return "???", 0
	}
	if flag&Lshortfile != 0 {
		short := file
		for i := len(file) - 1; i > 0; i-- {
			if os.IsPathSeparator(file[i]) {
				short = file[i+1:]
				break
			}
		}
		file = short
	}
	return file, line
}

// print - выводит сообщение журнала в writer, связанный с бэкэндом, после
// создания заголовка с уровнем, тегом и информацией о файле/строке, если
// указаны соответствующие флаги.
func (b *Backend) print(lvl, tag string, args ...any) {
	t := time.Now() // получаем время как можно раньше

	bytebuf := buffer()

	var file string
	var line int
	if b.flag&(Lshortfile|Llongfile) != 0 {
		file, line = callsite(b.flag)
	}

	formatHeader(bytebuf, t, lvl, tag, file, line)
	buf := bytes.NewBuffer(*bytebuf)
	fmt.Fprintln(buf, args...)
	*bytebuf = buf.Bytes()

	b.mu.Lock()
	b.w.Write(*bytebuf)
	b.mu.Unlock()

	recycleBuffer(bytebuf)
}

// printf - выводит сообщение журнала в writer, связанный с бэкэндом, после
// создания заголовка с уровнем, тегом и информацией о файле/строке, если
// указаны соответствующие флаги. Использует форматную строку для форматирования
// аргументов.
func (b *Backend) printf(lvl, tag string, format string, args ...any) {
	t := time.Now() // получаем время как можно раньше
	bytebuf := buffer()

	var file string
	var line int
	if b.flag&(Lshortfile|Llongfile) != 0 {
		file, line = callsite(b.flag)
	}

	formatHeader(bytebuf, t, lvl, tag, file, line)
	buf := bytes.NewBuffer(*bytebuf)
	fmt.Fprintf(buf, format, args...)
	*bytebuf = append(buf.Bytes(), '\n')

	b.mu.Lock()
	b.w.Write(*bytebuf)
	b.mu.Unlock()

	recycleBuffer(bytebuf)
}

// Logger - возвращает новый логгер для конкретной подсистемы, записывающий в Backend b.
// Тег subsystemTag описывает подсистему и включается в все сообщения журнала.
// Логгер использует уровень логирования LevelInfo по умолчанию.
func (b *Backend) Logger(subsystemTag string) Logger {
	return &slog{LevelInfo, subsystemTag, b}
}

// slog - структура логгера подсистемы, реализующая интерфейс Logger.
type slog struct {
	lvl Level // atomic
	tag string
	b   *Backend
}

// Trace - форматирует сообщение, используя форматы по умолчанию для своих операндов, добавляет префикс по мере необходимости и записывает в лог с помощью LevelTrace.
func (l *slog) Trace(args ...any) {
	lvl := l.Level()
	if lvl <= LevelTrace {
		l.b.print("TRC", l.tag, args...)
	}
}

// Tracef - форматирует сообщение согласно спецификатору, добавляет префикс по мере необходимости и записывает в лог с помощью LevelTrace.
func (l *slog) Tracef(format string, args ...any) {
	lvl := l.Level()
	if lvl <= LevelTrace {
		l.b.printf("TRC", l.tag, format, args...)
	}
}

// Debug - форматирует сообщение, используя форматы по умолчанию для своих операндов, добавляет префикс по мере необходимости и записывает в лог с помощью LevelDebug.
func (l *slog) Debug(args ...any) {
	lvl := l.Level()
	if lvl <= LevelDebug {
		l.b.print("DBG", l.tag, args...)
	}
}

// Debugf - форматирует сообщение согласно спецификатору, добавляет префикс по мере необходимости и записывает в лог с помощью LevelDebug.
func (l *slog) Debugf(format string, args ...any) {
	lvl := l.Level()
	if lvl <= LevelDebug {
		l.b.printf("DBG", l.tag, format, args...)
	}
}

// Info - форматирует сообщение, используя форматы по умолчанию для своих операндов, добавляет префикс по мере необходимости и записывает в лог с помощью LevelInfo.
func (l *slog) Info(args ...any) {
	lvl := l.Level()
	if lvl <= LevelInfo {
		l.b.print("INF", l.tag, args...)
	}
}

// Infof - форматирует сообщение согласно спецификатору, добавляет префикс по мере необходимости и записывает в лог с помощью LevelInfo.
func (l *slog) Infof(format string, args ...any) {
	lvl := l.Level()
	if lvl <= LevelInfo {
		l.b.printf("INF", l.tag, format, args...)
	}
}

// Warn - форматирует сообщение, используя форматы по умолчанию для своих операндов, добавляет префикс по мере необходимости и записывает в лог с помощью LevelWarn.
func (l *slog) Warn(args ...any) {
	lvl := l.Level()
	if lvl <= LevelWarn {
		l.b.print("WRN", l.tag, args...)
	}
}

// Warnf - форматирует сообщение согласно спецификатору, добавляет префикс по мере необходимости и записывает в лог с помощью LevelWarn.
func (l *slog) Warnf(format string, args ...any) {
	lvl := l.Level()
	if lvl <= LevelWarn {
		l.b.printf("WRN", l.tag, format, args...)
	}
}

// Error - форматирует сообщение, используя форматы по умолчанию для своих операндов, добавляет префикс по мере необходимости и записывает в лог с помощью LevelError.
func (l *slog) Error(args ...any) {
	lvl := l.Level()
	if lvl <= LevelError {
		l.b.print("ERR", l.tag, args...)
	}
}

// Errorf - форматирует сообщение согласно спецификатору, добавляет префикс по мере необходимости и записывает в лог с помощью LevelError.
func (l *slog) Errorf(format string, args ...any) {
	lvl := l.Level()
	if lvl <= LevelError {
		l.b.printf("ERR", l.tag, format, args...)
	}
}

// Critical - форматирует сообщение, используя форматы по умолчанию для своих операндов, добавляет префикс по мере необходимости и записывает в лог с помощью LevelCritical.
func (l *slog) Critical(args ...any) {
	lvl := l.Level()
	if lvl <= LevelCritical {
		l.b.print("CRT", l.tag, args...)
	}
}

// Criticalf - форматирует сообщение согласно спецификатору, добавляет префикс по мере необходимости и записывает в лог с помощью LevelCritical.
func (l *slog) Criticalf(format string, args ...any) {
	lvl := l.Level()
	if lvl <= LevelCritical {
		l.b.printf("CRT", l.tag, format, args...)
	}
}

// Level - возвращает текущий уровень логирования.
//
// Это часть реализации интерфейса Logger.
func (l *slog) Level() Level {
	return Level(atomic.LoadUint32((*uint32)(&l.lvl)))
}

// SetLevel - изменяет уровень логирования на переданный уровень.
//
// Это часть реализации интерфейса Logger.
func (l *slog) SetLevel(level Level) {
	atomic.StoreUint32((*uint32)(&l.lvl), uint32(level))
}

// Параметр Disabled означает, что логгер никогда ничего не будет выводить.
var Disabled Logger

func init() {
	Disabled = &slog{lvl: LevelOff, b: NewBackend(io.Discard)}
}
