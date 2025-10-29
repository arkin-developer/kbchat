package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/arkin-developer/kbchat/internal/config"
)

var (
	// 全局日志器实例
	Log *slog.Logger
	// 项目根目录缓存
	projectRoot string
	// 控制台输出开关
	consoleOutput bool
)

// findProjectRoot 查找项目根目录（包含 go.mod 的目录）
func findProjectRoot() string {
	if projectRoot != "" {
		return projectRoot
	}

	// 从当前目录开始向上查找
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			projectRoot = dir
			return projectRoot
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	// 如果找不到，使用当前目录
	projectRoot = "."
	return projectRoot
}

// 初始化全局日志器
func init() {
	SetupLogger("")
}

// SetupLogger 设置日志器
func SetupLogger(level string) {
	SetupLoggerWithConsole(level, true)
}

// SetupLoggerWithConsole 设置日志器，支持控制台输出开关
func SetupLoggerWithConsole(level string, enableConsole bool) {
	// 获取日志级别
	logLevel := getLogLevel(level)

	// 设置控制台输出开关
	consoleOutput = enableConsole

	// 创建文件处理器
	fileHandler := createFileHandler(logLevel)

	var handler slog.Handler = fileHandler

	// 如果启用控制台输出，创建多处理器
	if enableConsole {
		// 创建控制台处理器
		consoleHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level:     logLevel,
			AddSource: false,
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				// 自定义属性格式
				if a.Key == slog.TimeKey {
					return slog.String("time", a.Value.Time().Format("2006-01-02 15:04:05.000"))
				}
				if a.Key == slog.LevelKey {
					return slog.String("level", a.Value.String())
				}
				return a
			},
		})

		// 创建多处理器
		handler = NewMultiHandler(consoleHandler, fileHandler)
	}

	// 创建日志器
	Log = slog.New(handler)
}

// getLogLevel 获取日志级别
func getLogLevel(level string) slog.Level {
	if level == "" {
		// 从配置获取
		cfg := config.App
		if cfg.LogLevel != "" {
			level = cfg.LogLevel
		} else {
			level = "INFO"
		}
	}

	switch level {
	case "DEBUG":
		return slog.LevelDebug
	case "INFO":
		return slog.LevelInfo
	case "WARN", "WARNING":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// createFileHandler 创建文件处理器
func createFileHandler(level slog.Level) slog.Handler {
	// 创建日志目录结构：logs/2025/01/17.log
	now := time.Now()
	logDir := filepath.Join("logs", fmt.Sprintf("%04d", now.Year()), fmt.Sprintf("%02d", now.Month()))

	// 确保目录存在
	if err := os.MkdirAll(logDir, 0755); err != nil {
		panic(fmt.Sprintf("创建日志目录失败: %v", err))
	}

	// 日志文件路径
	logFile := filepath.Join(logDir, fmt.Sprintf("%02d.log", now.Day()))

	// 打开日志文件
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		panic(fmt.Sprintf("打开日志文件失败: %v", err))
	}

	// 创建JSON处理器
	return slog.NewJSONHandler(file, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// 自定义属性格式
			if a.Key == slog.TimeKey {
				return slog.String("time", a.Value.Time().Format("2006-01-02T15:04:05.000Z07:00"))
			}
			if a.Key == slog.LevelKey {
				return slog.String("level", a.Value.String())
			}
			// 处理消息内容，去除转译符号
			if a.Key == slog.MessageKey {
				if msg, ok := a.Value.Any().(string); ok {
					return slog.String("msg", unescapeString(msg))
				}
			}
			// 处理 source 字段，将绝对路径转换为相对路径
			if a.Key == slog.SourceKey {
				if source, ok := a.Value.Any().(*slog.Source); ok {
					// 获取相对路径，使用项目根目录
					root := findProjectRoot()
					relPath, err := filepath.Rel(root, source.File)
					if err != nil {
						relPath = source.File
					} else {
						// 确保路径以 / 开头
						if !filepath.IsAbs(relPath) && !strings.HasPrefix(relPath, "/") {
							relPath = "/" + relPath
						}
					}
					// 简化函数名，去掉包路径前缀
					funcName := source.Function
					if lastSlash := filepath.Base(funcName); lastSlash != "" {
						funcName = lastSlash
					}
					return slog.Group("source",
						slog.String("function", funcName),
						slog.String("file", relPath),
						slog.Int("line", source.Line),
					)
				}
			}
			// 处理其他字符串值，去除转译符号
			if a.Value.Kind() == slog.KindString {
				if str, ok := a.Value.Any().(string); ok {
					return slog.String(a.Key, unescapeString(str))
				}
			}
			return a
		},
	})
}

// MultiHandler 多处理器，同时输出到控制台和文件
type MultiHandler struct {
	handlers []slog.Handler
}

// NewMultiHandler 创建多处理器
func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{handlers: handlers}
}

// Enabled 检查是否启用指定级别
func (m *MultiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, handler := range m.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

// Handle 处理日志记录
func (m *MultiHandler) Handle(ctx context.Context, record slog.Record) error {
	for _, handler := range m.handlers {
		if handler.Enabled(ctx, record.Level) {
			if err := handler.Handle(ctx, record); err != nil {
				return err
			}
		}
	}
	return nil
}

// WithAttrs 返回带有属性的处理器
func (m *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandlers := make([]slog.Handler, len(m.handlers))
	for i, handler := range m.handlers {
		newHandlers[i] = handler.WithAttrs(attrs)
	}
	return &MultiHandler{handlers: newHandlers}
}

// WithGroup 返回带有组的处理器
func (m *MultiHandler) WithGroup(name string) slog.Handler {
	newHandlers := make([]slog.Handler, len(m.handlers))
	for i, handler := range m.handlers {
		newHandlers[i] = handler.WithGroup(name)
	}
	return &MultiHandler{handlers: newHandlers}
}

// 便捷方法
func Debug(msg string, args ...any) {
	Log.Debug(msg, args...)
}

func Info(msg string, args ...any) {
	Log.Info(msg, args...)
}

func Warn(msg string, args ...any) {
	Log.Warn(msg, args...)
}

func Error(msg string, args ...any) {
	Log.Error(msg, args...)
}

func Fatal(msg string, args ...any) {
	Log.Error(msg, args...)
	os.Exit(1)
}

// 带上下文的便捷方法
func DebugContext(ctx context.Context, msg string, args ...any) {
	Log.DebugContext(ctx, msg, args...)
}

func InfoContext(ctx context.Context, msg string, args ...any) {
	Log.InfoContext(ctx, msg, args...)
}

func WarnContext(ctx context.Context, msg string, args ...any) {
	Log.WarnContext(ctx, msg, args...)
}

func ErrorContext(ctx context.Context, msg string, args ...any) {
	Log.ErrorContext(ctx, msg, args...)
}

// 结构化日志方法
func WithFields(fields map[string]any) *slog.Logger {
	args := make([]any, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}
	return Log.With(args...)
}

// 获取日志器实例
func GetLogger() *slog.Logger {
	return Log
}

// SetConsoleOutput 设置控制台输出开关
func SetConsoleOutput(enable bool) {
	consoleOutput = enable
	// 重新设置日志器
	SetupLoggerWithConsole("", enable)
}

// IsConsoleOutputEnabled 检查控制台输出是否启用
func IsConsoleOutputEnabled() bool {
	return consoleOutput
}

// unescapeString 处理转译符号，将 \n, \r, \" 等转换为实际字符
func unescapeString(s string) string {
	// 处理常见的转译符号
	s = strings.ReplaceAll(s, "\\n", "\n")
	s = strings.ReplaceAll(s, "\\r", "\r")
	s = strings.ReplaceAll(s, "\\t", "\t")
	s = strings.ReplaceAll(s, "\\\"", "\"")
	s = strings.ReplaceAll(s, "\\\\", "\\")

	// 处理 Unicode 转译符号 \u003c 等
	result := ""
	i := 0
	for i < len(s) {
		if i < len(s)-5 && s[i:i+2] == "\\u" {
			// 尝试解析 Unicode 转译
			if hexStr := s[i+2 : i+6]; len(hexStr) == 4 {
				if code, err := strconv.ParseInt(hexStr, 16, 32); err == nil {
					result += string(rune(code))
					i += 6
					continue
				}
			}
		}
		result += string(s[i])
		i++
	}

	return result
}
