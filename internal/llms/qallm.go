package llms

import (
	"context"
	"fmt"
	"strings"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

// Qallm 知识库问答助手大模型
type Qallm struct {
	ChatModel    *openai.ChatModel
	SystemPrompt string
	Memory       *ConversationMemory
}

// GenerateResult 生成结果
type GenerateResult struct {
	Answer  string       `json:"answer"`
	Sources []SourceInfo `json:"sources"`
}

// SourceInfo 来源信息
type SourceInfo struct {
	Index    int                    `json:"index"`
	Content  string                 `json:"content"`
	Metadata map[string]interface{} `json:"metadata"`
}

// ContextDoc 知识库文档结构
type ContextDoc struct {
	PageContent string                 `json:"page_content"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// ReaderResult Reader 模型结果
type ReaderResult struct {
	Fragments []Fragment `json:"fragments"`
}

// Fragment Reader 模型片段
type Fragment struct {
	Content string `json:"content"`
}

// 构造函数
func NewQallm() *Qallm {
	qallm := &Qallm{}
	qallm.SystemPrompt = qallm.GetSystemPrompt()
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

// Generate 生成回复
func (q *Qallm) Generate(ctx context.Context, query string, contextDocs []ContextDoc, readerResult *ReaderResult) (*schema.Message, error) {
	q.Memory.AddUserMessage(query)
	messages := q.buildMessagesWithContext(query, contextDocs, readerResult)

	response, err := q.ChatModel.Generate(ctx, messages)
	if err != nil {
		return nil, err
	}

	q.Memory.AddAssistantMessage(response.Content)
	return response, nil
}

// Stream 流式生成回复
func (q *Qallm) Stream(ctx context.Context, query string, contextDocs []ContextDoc, readerResult *ReaderResult) (*schema.StreamReader[*schema.Message], error) {
	q.Memory.AddUserMessage(query)
	messages := q.buildMessagesWithContext(query, contextDocs, readerResult)

	stream, err := q.ChatModel.Stream(ctx, messages)
	if err != nil {
		return nil, err
	}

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

// buildMessagesWithContext 使用 FString 构建消息
func (q *Qallm) buildMessagesWithContext(query string, contextDocs []ContextDoc, readerResult *ReaderResult) []*schema.Message {
	contextText := q.buildContextText(contextDocs, readerResult)

	template := prompt.FromMessages(schema.FString,
		schema.SystemMessage(q.SystemPrompt),
		schema.MessagesPlaceholder("history", false),
		schema.UserMessage(`{context_text}用户问题：{query}`),
	)

	variables := map[string]any{
		"context_text": func() string {
			if contextText != "" {
				return "上下文信息：" + contextText + "\n\n"
			}
			return ""
		}(),
		"query":   query,
		"history": q.Memory.GetHistory(),
	}

	messages, err := template.Format(context.Background(), variables)
	if err != nil {
		panic(fmt.Sprintf("模板格式化失败: %v", err))
	}

	return messages
}

// buildContextText 构建上下文文本
func (q *Qallm) buildContextText(contextDocs []ContextDoc, readerResult *ReaderResult) string {
	if readerResult != nil && len(readerResult.Fragments) > 0 {
		var parts []string
		for i, fragment := range readerResult.Fragments {
			parts = append(parts, fmt.Sprintf("%d. %s", i+1, fragment.Content))
		}
		for i, doc := range contextDocs {
			parts = append(parts, fmt.Sprintf("%d. %s", len(readerResult.Fragments)+i+1, doc.PageContent))
		}
		return strings.Join(parts, "\n\n")
	}
	return q.buildContextTextFromDocs(contextDocs)
}

// buildContextTextFromDocs 从文档构建上下文文本
func (q *Qallm) buildContextTextFromDocs(contextDocs []ContextDoc) string {
	if len(contextDocs) == 0 {
		return ""
	}
	var parts []string
	for i, doc := range contextDocs {
		parts = append(parts, fmt.Sprintf("%d. %s", i+1, doc.PageContent))
	}
	return strings.Join(parts, "\n\n")
}
