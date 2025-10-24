package llms

import (
	"context"
	"os"
	"testing"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/joho/godotenv"
)

func TestConfigLoading(t *testing.T) {
	t.Parallel()

	// 测试配置加载
	_, err := config.Load()
	if err != nil {
		t.Logf("配置加载失败: %v", err)
		t.Log("请确保 .env 文件存在且包含必要的环境变量")
		return
	}

	cfg := config.App
	t.Logf("配置加载成功:")
	t.Logf("  - API Key: %s", maskAPIKey(cfg.SiliconcloudAPIKey))
	t.Logf("  - API Base: %s", cfg.SiliconcloudAPIBase)
	t.Logf("  - Model: %s", cfg.LLMModel)
	t.Logf("  - Temperature: %f", cfg.LLMTemperature)
	t.Logf("  - Max Tokens: %d", cfg.LLMMaxTokens)
	t.Logf("  - Memory Window Size: %d", cfg.MemoryWindowSize)

	// 验证必要配置
	if cfg.SiliconcloudAPIKey == "" {
		t.Error("SILICONCLOUD_API_KEY 未设置")
	}
	if cfg.LLMModel == "" {
		t.Error("LLM_MODEL 未设置")
	}
}

func TestEnvVars(t *testing.T) {
	t.Parallel()

	// 先加载 .env 文件（从项目根目录）
	err := godotenv.Load("../../.env")
	if err != nil {
		t.Logf("加载 .env 文件失败: %v", err)
		// 尝试从当前目录加载
		err = godotenv.Load(".env")
		if err != nil {
			t.Logf("从当前目录加载 .env 文件也失败: %v", err)
		}
	}

	// 直接检查环境变量
	t.Log("检查环境变量:")
	t.Logf("  - SILICONCLOUD_API_KEY: %s", os.Getenv("SILICONCLOUD_API_KEY"))
	t.Logf("  - LLM_MODEL: %s", os.Getenv("LLM_MODEL"))
	t.Logf("  - SILICONCLOUD_API_BASE: %s", os.Getenv("SILICONCLOUD_API_BASE"))
	t.Logf("  - LLM_TEMPERATURE: %s", os.Getenv("LLM_TEMPERATURE"))
	t.Logf("  - LLM_MAX_TOKENS: %s", os.Getenv("LLM_MAX_TOKENS"))
	t.Logf("  - MEMORY_WINDOW_SIZE: %s", os.Getenv("MEMORY_WINDOW_SIZE"))
}

func TestNewQallm(t *testing.T) {
	t.Parallel()

	qallm := NewQallm()

	if qallm == nil {
		t.Fatal("NewQallm() returned nil")
	}

	if qallm.ChatModel == nil {
		t.Error("ChatModel should not be nil")
	}

	if qallm.PromptTemplate == nil {
		t.Error("PromptTemplate should not be nil")
	}

	if qallm.Memory == nil {
		t.Error("Memory should not be nil")
	}

	if qallm.SystemPrompt == "" {
		t.Error("SystemPrompt should not be empty")
	}
}

func TestQallmGenerate(t *testing.T) {
	// 注意：这是集成测试，需要真实的 API 配置
	// 先加载 .env 文件
	err := godotenv.Load("../../.env")
	if err != nil {
		t.Logf("加载 .env 文件失败: %v", err)
		t.Skip("跳过集成测试：无法加载环境变量")
	}

	// 强制加载配置
	_, err = config.Load()
	if err != nil {
		t.Logf("配置加载失败: %v", err)
		t.Skip("跳过集成测试：配置加载失败")
	}

	// 显示当前配置
	loadConfigForTest(t)

	if !hasValidConfig() {
		t.Skip("跳过集成测试：缺少必要的环境变量")
	}

	qallm := NewQallm()
	ctx := context.Background()

	// 测试基本生成功能
	contextText := "人工智能（AI）是计算机科学的一个分支，致力于创建能够执行通常需要人类智能的任务的系统。"
	query := "什么是人工智能？"

	t.Logf("测试查询: %s", query)
	t.Logf("上下文: %s", contextText)

	response, err := qallm.Generate(ctx, contextText, query)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if response == nil {
		t.Fatal("Response should not be nil")
	}

	if response.Content == "" {
		t.Error("Response content should not be empty")
	}

	t.Logf("AI 回复: %s", response.Content)
	t.Logf("回复长度: %d", len(response.Content))
}

func TestQallmStream(t *testing.T) {
	// 注意：这是集成测试，需要真实的 API 配置
	// 加载配置
	loadConfigForTest(t)

	if !hasValidConfig() {
		t.Skip("跳过集成测试：缺少必要的环境变量")
	}

	qallm := NewQallm()
	ctx := context.Background()

	contextText := "人工智能（AI）是计算机科学的一个分支，致力于创建能够执行通常需要人类智能的任务的系统。"
	query := "请简单介绍一下AI的应用领域"

	t.Logf("测试流式查询: %s", query)

	stream, err := qallm.Stream(ctx, contextText, query)
	if err != nil {
		t.Fatalf("Stream failed: %v", err)
	}

	if stream == nil {
		t.Fatal("Stream should not be nil")
	}

	defer stream.Close()

	// 收集流式输出
	var fullResponse string
	chunkCount := 0

	for {
		msg, err := stream.Recv()
		if err != nil {
			break
		}
		chunkCount++
		fullResponse += msg.Content
		t.Logf("流式输出块 %d: %s", chunkCount, msg.Content)
	}

	t.Logf("完整回复: %s", fullResponse)
	t.Logf("总块数: %d", chunkCount)
}

func TestQallmMemory(t *testing.T) {
	t.Parallel()

	qallm := NewQallm()

	// 测试内存管理
	t.Logf("初始内存大小: %d", qallm.GetMemorySize())

	if qallm.GetMemorySize() != 0 {
		t.Error("Initial memory size should be 0")
	}

	// 清空内存
	qallm.ClearMemory()
	t.Log("内存已清空")

	if qallm.GetMemorySize() != 0 {
		t.Error("Memory size should be 0 after clear")
	}

	t.Logf("清空后内存大小: %d", qallm.GetMemorySize())
}

func TestQallmWithMemory(t *testing.T) {
	// 集成测试：测试历史消息功能
	// 加载配置
	loadConfigForTest(t)

	if !hasValidConfig() {
		t.Skip("跳过集成测试：缺少必要的环境变量")
	}

	qallm := NewQallm()
	ctx := context.Background()
	contextText := "人工智能（AI）是计算机科学的一个分支，致力于创建能够执行通常需要人类智能的任务的系统。"

	// 第一轮对话
	t.Log("=== 第一轮对话 ===")
	query1 := "什么是人工智能？"
	response1, err := qallm.Generate(ctx, contextText, query1)
	if err != nil {
		t.Fatalf("第一轮对话失败: %v", err)
	}
	t.Logf("问题1: %s", query1)
	t.Logf("回答1: %s", response1.Content)
	t.Logf("当前内存大小: %d", qallm.GetMemorySize())

	// 第二轮对话（应该能记住之前的对话）
	t.Log("=== 第二轮对话 ===")
	query2 := "它有什么应用？"
	response2, err := qallm.Generate(ctx, contextText, query2)
	if err != nil {
		t.Fatalf("第二轮对话失败: %v", err)
	}
	t.Logf("问题2: %s", query2)
	t.Logf("回答2: %s", response2.Content)
	t.Logf("当前内存大小: %d", qallm.GetMemorySize())

	// 第三轮对话
	t.Log("=== 第三轮对话 ===")
	query3 := "请详细解释一下机器学习"
	response3, err := qallm.Generate(ctx, contextText, query3)
	if err != nil {
		t.Fatalf("第三轮对话失败: %v", err)
	}
	t.Logf("问题3: %s", query3)
	t.Logf("回答3: %s", response3.Content)
	t.Logf("当前内存大小: %d", qallm.GetMemorySize())

	// 验证历史消息数量
	expectedSize := 6 // 3个问题 + 3个回答
	if qallm.GetMemorySize() != expectedSize {
		t.Errorf("期望内存大小 %d，实际 %d", expectedSize, qallm.GetMemorySize())
	}
}

func TestQallmSystemPrompt(t *testing.T) {
	t.Parallel()

	qallm := NewQallm()
	prompt := qallm.GetSystemPrompt()

	t.Logf("系统提示词长度: %d", len(prompt))
	t.Logf("系统提示词内容: %s", prompt)

	if prompt == "" {
		t.Error("System prompt should not be empty")
	}

	// 检查提示词是否包含关键信息
	expectedKeywords := []string{
		"知识库",
		"问答助手",
		"引用来源",
		"不得编造",
	}

	for _, keyword := range expectedKeywords {
		if !contains(prompt, keyword) {
			t.Errorf("System prompt should contain keyword: %s", keyword)
		} else {
			t.Logf("✓ 找到关键词: %s", keyword)
		}
	}
}

// 配置检查函数
func hasValidConfig() bool {
	// 直接检查 config.App 中的配置
	cfg := config.App
	return cfg.SiliconcloudAPIKey != "" && cfg.LLMModel != ""
}

// 加载配置函数
func loadConfigForTest(t *testing.T) {
	// 直接使用 config.App
	cfg := config.App
	t.Logf("当前配置:")
	t.Logf("  - API Key: %s", maskAPIKey(cfg.SiliconcloudAPIKey))
	t.Logf("  - API Base: %s", cfg.SiliconcloudAPIBase)
	t.Logf("  - Model: %s", cfg.LLMModel)
	t.Logf("  - Temperature: %f", cfg.LLMTemperature)
	t.Logf("  - Max Tokens: %d", cfg.LLMMaxTokens)
	t.Logf("  - Memory Window Size: %d", cfg.MemoryWindowSize)
}

// 掩码 API Key 用于日志显示
func maskAPIKey(apiKey string) string {
	if len(apiKey) <= 8 {
		return "***"
	}
	return apiKey[:4] + "***" + apiKey[len(apiKey)-4:]
}

// 辅助函数
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// 示例函数
func ExampleQallm() {
	// 创建 Qallm 实例
	qallm := NewQallm()

	// 基本使用
	ctx := context.Background()
	contextText := "人工智能是计算机科学的一个分支。"
	query := "什么是人工智能？"

	// 生成回复
	response, err := qallm.Generate(ctx, contextText, query)
	if err != nil {
		// 处理错误
		return
	}

	// 输出回复
	_ = response.Content
}

func ExampleQallm_withMemory() {
	// 创建 Qallm 实例（自动包含历史消息管理）
	qallm := NewQallm()
	ctx := context.Background()

	// 第一轮对话
	contextText := "人工智能是计算机科学的一个分支。"
	response1, _ := qallm.Generate(ctx, contextText, "什么是人工智能？")
	_ = response1.Content

	// 第二轮对话（自动使用历史）
	response2, _ := qallm.Generate(ctx, contextText, "它有什么应用？")
	_ = response2.Content

	// 查看历史消息数量
	memorySize := qallm.GetMemorySize()
	_ = memorySize
}
