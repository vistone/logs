// Package logs 实现了一个简单、灵活且线程安全的日志记录系统。
//
// Logs包提供了六种日志级别（None/Debug/Info/Warn/Error/Event），
// 支持彩色输出、动态设置日志级别、自定义时间格式，
// 并提供与标准库log.Logger的适配接口。
package logs

import (
	"bytes"
	"fmt"
	"log"
	"sync"
	"time"
)

// LogLevel 定义了日志级别的类型
type LogLevel int

// 定义不同的日志级别常量，级别从低到高依次为：
// None(0) - 不输出任何日志
// Debug(1) - 调试级别日志
// Info(2) - 信息级别日志
// Warn(3) - 警告级别日志
// Error(4) - 错误级别日志
// Event(5) - 事件级别日志
const (
	None  LogLevel = iota // 无日志输出
	Debug                 // 调试级别
	Info                  // 信息级别
	Warn                  // 警告级别
	Error                 // 错误级别
	Event                 // 事件级别
)

// levelStrings 定义了日志级别到其字符串表示的映射关系
var levelStrings = map[LogLevel]string{
	None:  "NONE",
	Debug: "DEBUG",
	Info:  "INFO",
	Warn:  "WARN",
	Error: "ERROR",
	Event: "EVENT",
}

// ANSI转义序列常量，用于控制终端输出的颜色
const (
	ansiBlue   = "\033[34m" // 蓝色
	ansiGreen  = "\033[32m" // 绿色
	ansiYellow = "\033[33m" // 黄色
	ansiRed    = "\033[31m" // 红色
	ansiCyan   = "\033[36m" // 青色
	resetColor = "\033[0m"  // 重置颜色
)

// levelColors 定义了日志级别到ANSI颜色代码的映射关系
var levelColors = map[LogLevel]string{
	None:  "",
	Debug: ansiBlue,
	Info:  ansiGreen,
	Warn:  ansiYellow,
	Error: ansiRed,
	Event: ansiCyan,
}

// Logger 是自定义的日志记录器结构体，包含日志级别、颜色设置等配置
type Logger struct {
	mu          sync.Mutex // 互斥锁，确保并发安全
	minLogLevel LogLevel   // 最小日志级别，低于此级别的日志不会被输出
	enableColor bool       // 是否启用彩色输出
	timeFormat  string     // 时间戳格式
}

// logAdapter 是标准日志库的适配器结构体，实现了io.Writer接口
type logAdapter struct {
	logger *Logger
}

// StdLogger 返回一个标准库*log.Logger实例，该实例会将日志输出到当前Logger
func (l *Logger) StdLogger() *log.Logger {
	return log.New(&logAdapter{logger: l}, "", 0)
}

// Write 实现io.Writer接口，使得logAdapter可以作为标准日志库的输出目标
// 该方法会将写入的数据作为Debug级别的日志输出
func (a *logAdapter) Write(p []byte) (n int, err error) {
	a.logger.Debug("Internal: %s", string(bytes.TrimSpace(p)))
	return len(p), nil
}

// NewLogger 创建并返回一个新的Logger实例
//
// 参数:
//   - logLevel: 初始日志级别
//   - enableColor: 是否启用彩色输出
//
// 返回值:
//   - *Logger: 新创建的日志记录器实例
func NewLogger(logLevel LogLevel, enableColor bool) *Logger {
	if logLevel < None || logLevel > Event {
		logLevel = Info
	}
	return &Logger{
		mu:          sync.Mutex{},
		minLogLevel: logLevel,
		enableColor: enableColor,
		timeFormat:  "2006-01-02 15:04:05.000",
	}
}

// SetLogLevel 设置日志记录器的最小日志级别
//
// 参数:
//   - logLevel: 要设置的日志级别
func (l *Logger) SetLogLevel(logLevel LogLevel) {
	if l.minLogLevel != logLevel {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.minLogLevel = logLevel
	}
}

// GetLogLevel 获取日志记录器当前的最小日志级别
//
// 返回值:
//   - LogLevel: 当前的日志级别
func (l *Logger) GetLogLevel() LogLevel {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.minLogLevel
}

// EnableColor 设置是否启用日志的彩色输出
//
// 参数:
//   - enable: true表示启用彩色输出，false表示禁用彩色输出
func (l *Logger) EnableColor(enable bool) {
	if l.enableColor != enable {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.enableColor = enable
	}
}

// log 是内部日志记录函数，处理通用的日志记录逻辑
//
// 参数:
//   - logLevel: 日志级别
//   - format: 格式化字符串
//   - v: 格式化参数
func (l *Logger) log(logLevel LogLevel, format string, v ...any) {
	if logLevel < None || logLevel > Event {
		logLevel = Info
	}
	if l.minLogLevel == None {
		return
	}
	if logLevel < l.minLogLevel {
		return
	}

	timestamp := time.Now().Format(l.timeFormat)
	levelStr := levelStrings[logLevel]
	message := fmt.Sprintf(format, v...)

	l.mu.Lock()
	defer l.mu.Unlock()
	l.writeLog(logLevel, timestamp, levelStr, message)
}

// writeLog 负责实际的日志输出，支持彩色或普通文本输出
//
// 参数:
//   - level: 日志级别
//   - timestamp: 时间戳字符串
//   - levelStr: 日志级别字符串
//   - message: 日志消息
func (l *Logger) writeLog(level LogLevel, timestamp, levelStr, message string) {
	if l.enableColor {
		colorCode := levelColors[level]
		fmt.Printf("%s  %s%s%s  %s\n", timestamp, colorCode, levelStr, resetColor, message)
	} else {
		fmt.Printf("%s  %s  %s\n", timestamp, levelStr, message)
	}
}

// Debug 输出调试级别的日志
//
// 参数:
//   - format: 格式化字符串
//   - v: 格式化参数
func (l *Logger) Debug(format string, v ...any) {
	l.log(Debug, format, v...)
}

// Info 输出信息级别的日志
//
// 参数:
//   - format: 格式化字符串
//   - v: 格式化参数
func (l *Logger) Info(format string, v ...any) {
	l.log(Info, format, v...)
}

// Warn 输出警告级别的日志
//
// 参数:
//   - format: 格式化字符串
//   - v: 格式化参数
func (l *Logger) Warn(format string, v ...any) {
	l.log(Warn, format, v...)
}

// Error 输出错误级别的日志
//
// 参数:
//   - format: 格式化字符串
//   - v: 格式化参数
func (l *Logger) Error(format string, v ...any) {
	l.log(Error, format, v...)
}

// Event 输出事件级别的日志
//
// 参数:
//   - format: 格式化字符串
//   - v: 格式化参数
func (l *Logger) Event(format string, v ...any) {
	l.log(Event, format, v...)
}
