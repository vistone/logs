# Logs - Go语言日志库

[![Go Reference](https://pkg.go.dev/badge/github.com/vistone/logs.svg)](https://pkg.go.dev/github.com/vistone/logs)
[![Go Report Card](https://goreportcard.com/badge/github.com/vistone/logs)](https://goreportcard.com/report/github.com/vistone/logs)

## 简介

Logs是一个轻量级、灵活且线程安全的Go语言日志库。它提供了六种日志级别（None/Debug/Info/Warn/Error/Event），支持彩色输出、动态设置日志级别、自定义时间格式，并提供与标准库`log.Logger`的适配接口。

该项目旨在提供一个简单易用但功能完整的日志解决方案，适用于各种规模的Go应用程序。

## 特性

- 🎯 **六种日志级别**: None, Debug, Info, Warn, Error, Event
- 🔒 **线程安全**: 使用互斥锁确保并发安全性
- 🌈 **彩色输出**: 支持终端彩色日志输出
- ⚙️ **动态配置**: 可运行时更改日志级别和颜色设置
- 🕐 **自定义时间格式**: 支持自定义时间戳格式
- 🔄 **标准库兼容**: 提供与标准库`log.Logger`的适配器
- 📦 **轻量级**: 无外部依赖，仅使用Go标准库

## 安装

```bash
go get github.com/vistone/logs
```

### 模块信息

- 模块路径: `github.com/vistone/logs`
- Go版本要求: 1.25.4+
- 无外部依赖，仅使用Go标准库

## 快速开始

```go
package main

import (
    "github.com/vistone/logs"
)

func main() {
    // 创建一个新的日志记录器，设置日志级别为Debug，启用彩色输出
    logger := logs.NewLogger(logs.Debug, true)
    
    // 输出不同级别的日志
    logger.Debug("这是一个调试日志")
    logger.Info("这是一个信息日志")
    logger.Warn("这是一个警告日志")
    logger.Error("这是一个错误日志")
    logger.Event("这是一个事件日志")
    
    // 动态更改日志级别
    logger.SetLogLevel(logs.Error)
    logger.Info("这条信息不会被输出") // 因为当前日志级别为Error，Info级别低于Error
    
    // 禁用彩色输出
    logger.EnableColor(false)
    logger.Error("这条错误日志将以黑白形式显示")
}
```

## 使用标准库适配器

Logs库还提供了与Go标准库`log.Logger`的适配器，你可以这样使用：

```go
package main

import (
    "github.com/vistone/logs"
)

func main() {
    // 创建日志记录器
    logger := logs.NewLogger(logs.Info, true)
    
    // 获取标准库日志实例
    stdLogger := logger.StdLogger()
    
    // 使用标准库方式记录日志
    stdLogger.Println("通过标准库接口输出的日志")
}
```

## API参考

### 创建日志记录器

```go
func NewLogger(logLevel LogLevel, enableColor bool) *Logger
```

创建一个新的日志记录器实例。

参数：
- `logLevel`: 初始日志级别
- `enableColor`: 是否启用彩色输出

### 日志级别操作

```go
func (l *Logger) SetLogLevel(logLevel LogLevel)
func (l *Logger) GetLogLevel() LogLevel
```

- `SetLogLevel`: 设置最小日志级别
- `GetLogLevel`: 获取当前日志级别

### 颜色控制

```go
func (l *Logger) EnableColor(enable bool)
```

启用或禁用彩色输出。

### 日志输出方法

```go
func (l *Logger) Debug(format string, v ...any)
func (l *Logger) Info(format string, v ...any)
func (l *Logger) Warn(format string, v ...any)
func (l *Logger) Error(format string, v ...any)
func (l *Logger) Event(format string, v ...any)
```

输出对应级别的日志信息。

### 标准库适配器

```go
func (l *Logger) StdLogger() *log.Logger
```

返回一个标准库`log.Logger`实例，该实例会将日志输出到当前的日志记录器。

## 日志级别说明

| 级别  | 值 | 说明 |
|-------|----|------|
| None  | 0  | 不输出任何日志 |
| Debug | 1  | 调试信息，通常用于开发阶段 |
| Info  | 2  | 一般信息，用于记录程序运行状态 |
| Warn  | 3  | 警告信息，表示可能出现问题但不影响程序运行 |
| Error | 4  | 错误信息，表示发生了错误但程序仍可继续运行 |
| Event | 5  | 事件信息，用于记录重要业务事件 |

当日志级别设置为某个值时，只有等于或高于该级别的日志才会被输出。

## 自定义时间格式

默认时间格式为：`2006-01-02 15:04:05.000`

可以通过修改`Logger`结构体的`timeFormat`字段来自定义时间格式：

```go
logger := logs.NewLogger(logs.Info, true)
logger.timeFormat = "2006/01/02 15:04:05"
```

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request来改进这个项目。