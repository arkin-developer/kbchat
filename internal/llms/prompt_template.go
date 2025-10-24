package llms

import (
	"context"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

// PromptTemplate 提示模板管理器
type PromptTemplate struct {
	template prompt.ChatTemplate
}

// NewPromptTemplate 创建新的提示模板
func NewPromptTemplate() *PromptTemplate {
	// 使用 FString 格式创建模板，类似 Python 的 f-string
	template := prompt.FromMessages(schema.FString,
		// 系统提示
		schema.SystemMessage("你是一个知识库问答助手，你只能基于提供的知识库内容回答用户问题。\n严格遵循以下规则：\n1. 只能使用提供的知识库内容来回答问题，不得使用自身知识或外部信息；\n2. 如果知识库中没有相关信息，请明确告知\"根据提供的知识库内容，我无法找到相关信息来回答您的问题\"；\n3. 回答时必须明确引用来源，使用[1]、[2]等规范格式标注知识库中的具体内容；\n4. 保持回答的准确性和简洁性，确保所有信息都来自知识库；\n5. 不得编造、推测或添加知识库中不存在的信息。"),

		// 用户消息模板 - 对应你的 user_prompt
		schema.UserMessage("上下文信息：{context_text}\n用户问题：{query}"),
	)

	return &PromptTemplate{
		template: template,
	}
}

// Format 格式化模板，生成消息列表
func (pt *PromptTemplate) Format(ctx context.Context, contextText, query string) ([]*schema.Message, error) {
	variables := map[string]any{
		"context_text": contextText,
		"query":        query,
	}

	return pt.template.Format(ctx, variables)
}

// FormatWithHistory 带历史对话的格式化
func (pt *PromptTemplate) FormatWithHistory(ctx context.Context, contextText, query string, history []*schema.Message) ([]*schema.Message, error) {
	// 创建带历史对话的模板
	template := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个知识库问答助手，你只能基于提供的知识库内容回答用户问题。\n严格遵循以下规则：\n1. 只能使用提供的知识库内容来回答问题，不得使用自身知识或外部信息；\n2. 如果知识库中没有相关信息，请明确告知\"根据提供的知识库内容，我无法找到相关信息来回答您的问题\"；\n3. 回答时必须明确引用来源，使用[1]、[2]等规范格式标注知识库中的具体内容；\n4. 保持回答的准确性和简洁性，确保所有信息都来自知识库；\n5. 不得编造、推测或添加知识库中不存在的信息。"),

		// 插入历史对话
		schema.MessagesPlaceholder("history", false),

		// 用户消息模板
		schema.UserMessage("上下文信息：{context_text}\n用户问题：{query}"),
	)

	variables := map[string]any{
		"context_text": contextText,
		"query":        query,
		"history":      history,
	}

	return template.Format(ctx, variables)
}

// FormatSimple 简单格式化，只包含用户问题
func (pt *PromptTemplate) FormatSimple(ctx context.Context, query string) ([]*schema.Message, error) {
	variables := map[string]any{
		"context_text": "", // 空上下文
		"query":        query,
	}

	return pt.template.Format(ctx, variables)
}
