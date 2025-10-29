package agent

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/joho/godotenv"
)

var configLoaded bool

func init() {
	// 尝试加载 .env 文件和配置（失败不报错，用于支持有/无配置两种情况）
	_ = godotenv.Load()
	// 尝试加载配置
	_, err := config.Load()
	if err == nil {
		configLoaded = true
	}

	// 检查配置是否已加载
	logger.Info("Config loaded: %v, API Key: %v", configLoaded, config.App.SiliconcloudAPIKey != "")
	logger := logger.GetLogger()
	// 如果配置未加载，尝试手动加载一次
	if !configLoaded {
		// 尝试多个可能的 .env 文件路径
		envPaths := []string{
			".env",
			"../.env",
			"../../.env",
			filepath.Join("..", "..", ".env"),
		}

		var envPath string
		for _, path := range envPaths {
			err := godotenv.Load(path)
			if err == nil {
				envPath = path
				break
			}
		}

		if envPath != "" {
			_, err := config.Load()
			if err != nil {
				logger.Error("Failed to load config", "error", err)
			} else {
				configLoaded = true
				logger.Info("Config loaded from %s, API Key present: %v", envPath, config.App.SiliconcloudAPIKey != "")
			}
		} else {
			logger.Error("Failed to find .env file in any of", "paths", envPaths)
		}
	}

}

// 测试命令：go test -v -run TestReaderAgent ./internal/agent/
func TestReaderAgent(t *testing.T) {
	// 禁用日志的终端输出，仅保存到文件
	logger.SetConsoleOutput(false)
	defer logger.SetConsoleOutput(true) // 测试结束后恢复
	ra := NewReaderAgent()

	if len(ra.Tools) == 0 {
		t.Fatal("未找到任何工具")
	}

	// 测试 Info 方法
	info, err := ra.Tools[0].Info(context.Background())
	if err != nil {
		t.Fatalf("获取工具信息失败: %v", err)
	}
	t.Logf("工具名称: %s", info.Name)

	// 验证所有工具都已注册
	t.Logf("已注册 %d 个工具:", len(ra.Tools))
	for i, tool := range ra.Tools {
		toolInfo, _ := tool.Info(context.Background())
		t.Logf("  工具 %d: %s", i+1, toolInfo.Name)
	}
}

// 测试命令：go test -v -run TestReaderAgentGenerate ./internal/agent/
// 注意：此测试需要网络连接，会调用真实的 LLM API
// 需要确保 .env 文件中有有效的 SILICONCLOUD_API_KEY
func TestReaderAgentGenerate(t *testing.T) {

	if !configLoaded || config.App.SiliconcloudAPIKey == "" {
		t.Skip("跳过测试：未配置 SILICONCLOUD_API_KEY，请在 .env 文件中设置")
	}

	// 禁用日志的终端输出，仅保存到文件
	logger.SetConsoleOutput(false)
	defer logger.SetConsoleOutput(true) // 测试结束后恢复

	ra := NewReaderAgent()

	// 测试生成并收集片段（以采集证据为目标）
	// query := "韩立是如何进入七玄门的？记名弟子初次考验包含哪些关键路段与环节？"
	// query := "墨大夫的真实来历与核心目的是什么？他与韩立关系的转折点发生在哪些事件上？"
	// query := "落日峰“死契血斗”前后的关键人物与转折是什么？韩立如何扭转战局？"
	// query := "简述短休息（Short Rest）与长休息（Long Rest）的主要区别与效果。"
	query := "韩立是如何进入七玄门的？记名弟子初次考验包含哪些关键路段与环节？"
	t.Logf("输入查询: %s", query)

	answer, frags, err := ra.GenerateWithFragments(context.Background(), query)
	if err != nil {
		t.Fatalf("生成失败: %v", err)
	}

	t.Logf("模型输出(预览): %s", func() string {
		if len(answer) > 120 {
			return answer[:120] + "..."
		}
		return answer
	}())

	// 打印收集到的片段
	t.Logf("收集到 %d 个片段:", len(frags))
	for i, f := range frags {
		preview := f.Content
		if len(preview) > 100 {
			preview = preview[:100] + "..."
		}
		t.Logf("片段 %d | 文件=%s | 行=%d-%d | 内容预览=%s", i+1, f.FileName, f.StartLine, f.EndLine, preview)
	}
}
