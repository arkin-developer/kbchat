package logger

import (
	"context"
	"testing"
	"time"
)

// 测试命令：go test -v -run TestLogger ./internal/logger/
func TestLogger(t *testing.T) {
	// 测试基本日志功能
	t.Log("=== 测试基本日志功能 ===")

	Debug("测试调试信息")
	Info("测试信息日志")
	Warn("测试警告日志")
	Error("测试错误日志")

	// 测试结构化日志
	t.Log("=== 测试结构化日志 ===")

	Info("用户登录", "user_id", 123, "ip", "192.168.1.1", "timestamp", time.Now())
	Warn("API调用失败", "endpoint", "/api/users", "status_code", 500, "duration", "2.5s")
	Error("数据库连接失败", "host", "localhost", "port", 5432, "error", "connection timeout")

	// 测试WithFields方法
	t.Log("=== 测试WithFields方法 ===")

	fields := map[string]any{
		"service":    "user-service",
		"version":    "1.0.0",
		"request_id": "req-123",
	}

	WithFields(fields).Info("处理用户请求", "action", "create_user", "user_name", "john_doe")
	WithFields(fields).Error("处理失败", "error", "validation failed", "field", "email")

	// 测试上下文日志
	t.Log("=== 测试上下文日志 ===")

	ctx := context.WithValue(context.Background(), "request_id", "req-456")
	InfoContext(ctx, "处理请求", "method", "POST", "path", "/api/users")
	ErrorContext(ctx, "请求处理失败", "error", "invalid input")

	// 测试不同日志级别
	t.Log("=== 测试不同日志级别 ===")

	// 模拟不同场景的日志
	Log.Info("应用启动", "version", "1.0.0", "port", 8080)
	Log.Warn("配置警告", "key", "database_url", "message", "使用默认配置")
	Log.Error("启动失败", "service", "database", "error", "connection refused")

	// 测试性能日志
	t.Log("=== 测试性能日志 ===")

	start := time.Now()
	time.Sleep(10 * time.Millisecond) // 模拟处理时间
	duration := time.Since(start)

	Log.Info("请求处理完成",
		"duration", duration.String(),
		"status", "success",
		"memory_usage", "45MB",
	)

	t.Log("日志测试完成，请检查控制台输出和logs目录下的日志文件")
}
