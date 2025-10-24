package llms

import (
	"context"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
)

type Qallm struct {
	ChatModel      *openai.ChatModel
	SystemPrompt   string
	PromptTemplate *PromptTemplate
	Memory         *ConversationMemory
}

func NewQallm() *Qallm {
	qallm := &Qallm{}
	qallm.SystemPrompt = qallm.GetSystemPrompt()
	qallm.PromptTemplate = NewPromptTemplate()
	qallm.Memory = NewConversationMemoryFromConfig() // 从配置读取最大保存条数

	cfg := config.App
	maxTokens := cfg.LLMMaxTokens
	temperature := cfg.LLMTemperature

	chatModel, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		Model:       cfg.LLMModel,
		MaxTokens:   &maxTokens,
		Temperature: &temperature,
		APIKey:      cfg.SiliconcloudAPIKey,
		BaseURL:     cfg.SiliconcloudAPIBase,
	})
	if err != nil {
		panic(err)
	}
	qallm.ChatModel = chatModel
	return qallm
}

// 获取提示词
func (q *Qallm) GetSystemPrompt() string {
	return `
你是一个知识库问答助手，你只能基于提供的知识库内容回答用户问题。
严格遵循以下规则：
1. 只能使用提供的知识库内容来回答问题，不得使用自身知识或外部信息；
2. 如果知识库中没有相关信息，请明确告知"根据提供的知识库内容，我无法找到相关信息来回答您的问题"；
3. 回答时必须明确引用来源，使用[1]、[2]等规范格式标注知识库中的具体内容；
4. 保持回答的准确性和简洁性，确保所有信息都来自知识库；
5. 不得编造、推测或添加知识库中不存在的信息。`
}

// Generate 生成回复（支持历史消息）
func (q *Qallm) Generate(ctx context.Context, contextText, query string) (*schema.Message, error) {
	// 添加用户消息到历史
	q.Memory.AddUserMessage(query)

	// 使用历史消息格式化模板
	messages, err := q.PromptTemplate.FormatWithHistory(ctx, contextText, query, q.Memory.GetHistory())
	if err != nil {
		return nil, err
	}

	// 生成回复
	response, err := q.ChatModel.Generate(ctx, messages)
	if err != nil {
		return nil, err
	}

	// 添加助手回复到历史
	q.Memory.AddAssistantMessage(response.Content)

	return response, nil
}

// Stream 流式生成回复（支持历史消息）
func (q *Qallm) Stream(ctx context.Context, contextText, query string) (*schema.StreamReader[*schema.Message], error) {
	// 添加用户消息到历史
	q.Memory.AddUserMessage(query)

	// 使用历史消息格式化模板
	messages, err := q.PromptTemplate.FormatWithHistory(ctx, contextText, query, q.Memory.GetHistory())
	if err != nil {
		return nil, err
	}

	// 流式生成回复
	stream, err := q.ChatModel.Stream(ctx, messages)
	if err != nil {
		return nil, err
	}

	// 注意：流式回复需要特殊处理，这里返回原始流
	// 实际使用中需要收集完整回复后再添加到历史
	return stream, nil
}

// ClearMemory 清空历史消息
func (q *Qallm) ClearMemory() {
	q.Memory.Clear()
}

// GetMemorySize 获取历史消息数量
func (q *Qallm) GetMemorySize() int {
	return q.Memory.Size()
}
