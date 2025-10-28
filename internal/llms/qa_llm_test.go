package llms

import (
	"context"
	"testing"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/joho/godotenv"
)

// 测试命令：go test -v -run TestQallmGenerate ./internal/llms/
func TestQallmGenerate(t *testing.T) {
	loadConfigForTest(t)
	if !hasValidConfig() {
		t.Skip("跳过集成测试：缺少必要的环境变量")
	}

	qallm := NewQallm()
	ctx := context.Background()

	// 模拟知识库文档
	contextDocs := []ContextDoc{
		{
			PageContent: "人工智能（AI）是计算机科学的一个分支，致力于创建能够执行通常需要人类智能的任务的系统。AI系统可以学习、推理、感知和决策。",
			Metadata: map[string]interface{}{
				"source": "AI基础文档",
				"page":   1,
				"type":   "基础概念",
			},
		},
		{
			PageContent: "机器学习是人工智能的一个重要分支，通过算法让计算机从数据中学习模式，而无需明确编程。包括监督学习、无监督学习和强化学习。",
			Metadata: map[string]interface{}{
				"source": "机器学习文档",
				"page":   2,
				"type":   "技术分支",
			},
		},
		{
			PageContent: "深度学习是机器学习的一个子领域，使用多层神经网络进行学习。在图像识别、自然语言处理等领域取得了突破性进展。",
			Metadata: map[string]interface{}{
				"source": "深度学习文档",
				"page":   3,
				"type":   "高级技术",
			},
		},
	}

	// 模拟 Reader 结果
	readerResult := &ReaderResult{
		Fragments: []DocumentFragment{
			{
				Content: "神经网络是深度学习的基础，模拟人脑神经元的工作方式。",
			},
			{
				Content: "卷积神经网络（CNN）特别适合处理图像数据。",
			},
		},
	}

	// 测试查询
	query := "什么是人工智能？它包含哪些主要技术？"

	t.Logf("测试查询: %s", query)
	t.Logf("知识库文档数量: %d", len(contextDocs))
	t.Logf("Reader 结果数量: %d", len(readerResult.Fragments))

	response, err := qallm.Generate(ctx, query, contextDocs, readerResult)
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
	t.Logf("当前内存大小: %d", qallm.GetMemorySize())
}

// 测试命令：go test -v -run TestQallmStream ./internal/llms/
func TestQallmStream(t *testing.T) {
	loadConfigForTest(t)
	if !hasValidConfig() {
		t.Skip("跳过集成测试：缺少必要的环境变量")
	}

	qallm := NewQallm()
	ctx := context.Background()

	// 模拟更丰富的知识库文档
	contextDocs := []ContextDoc{
		{
			PageContent: "自然语言处理（NLP）是人工智能的一个重要分支，专注于让计算机理解、解释和生成人类语言。包括文本分析、机器翻译、情感分析等应用。",
			Metadata: map[string]interface{}{
				"source": "NLP技术文档",
				"page":   1,
				"type":   "技术应用",
			},
		},
		{
			PageContent: "计算机视觉是AI的另一个重要分支，使计算机能够识别和理解图像和视频内容。应用包括人脸识别、自动驾驶、医学影像分析等。",
			Metadata: map[string]interface{}{
				"source": "计算机视觉文档",
				"page":   2,
				"type":   "技术应用",
			},
		},
		{
			PageContent: "强化学习是一种机器学习方法，通过与环境交互来学习最优行为策略。在游戏AI、机器人控制、推荐系统等领域有重要应用。",
			Metadata: map[string]interface{}{
				"source": "强化学习文档",
				"page":   3,
				"type":   "学习方法",
			},
		},
		{
			PageContent: "大语言模型（LLM）如GPT、BERT等，在自然语言处理领域取得了革命性进展，能够进行文本生成、问答、对话等任务。",
			Metadata: map[string]interface{}{
				"source": "大语言模型文档",
				"page":   4,
				"type":   "前沿技术",
			},
		},
	}

	// 模拟 Reader 结果
	readerResult := &ReaderResult{
		Fragments: []DocumentFragment{
			{
				FilePath:  "transformer.txt",
				Content:   "Transformer架构是当前大语言模型的核心技术，通过注意力机制处理序列数据。",
				StartLine: 1,
				EndLine:   10,
			},
			{
				FilePath:  "pretrained-finetuning.txt",
				Content:   "预训练-微调范式使得大模型能够在特定任务上快速适应。",
				StartLine: 11,
				EndLine:   20,
			},
			{
				FilePath:  "multimodal-ai.txt",
				Content:   "多模态AI能够同时处理文本、图像、音频等多种数据类型。",
				StartLine: 21,
				EndLine:   30,
			},
		},
	}

	query := "请详细介绍AI的主要应用领域和技术特点"

	t.Logf("测试流式查询: %s", query)
	t.Logf("知识库文档数量: %d", len(contextDocs))
	t.Logf("Reader 结果数量: %d", len(readerResult.Fragments))

	stream, err := qallm.Stream(ctx, query, contextDocs, readerResult)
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
	t.Logf("当前内存大小: %d", qallm.GetMemorySize())
}

// 配置检查函数
func hasValidConfig() bool {
	cfg := config.App
	return cfg.SiliconcloudAPIKey != "" && cfg.LLMModel != ""
}

// 加载配置函数
func loadConfigForTest(t *testing.T) {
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
