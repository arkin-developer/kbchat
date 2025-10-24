package llms

import (
	"context"
	"fmt"
	"strings"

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

		// 用户消息模板 - 对应 Python 的 user_prompt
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

// FormatContextDocs 格式化知识库文档上下文（对应 Python 的 context_docs 处理）
func (pt *PromptTemplate) FormatContextDocs(ctx context.Context, contextDocs []ContextDoc, query string, history []*schema.Message) ([]*schema.Message, error) {
	// 构建上下文文本，对应 Python 的 context_text 构建逻辑
	contextText := pt.buildContextText(contextDocs)

	// 使用带历史的格式化
	return pt.FormatWithHistory(ctx, contextText, query, history)
}

// buildContextText 构建上下文文本（对应 Python 的 context_text 构建）
func (pt *PromptTemplate) buildContextText(contextDocs []ContextDoc) string {
	if len(contextDocs) == 0 {
		return ""
	}

	// 对应 Python 的: context_text = "\n\n".join([f"{i+1}. {doc.page_content}" for i, doc in enumerate(context_docs)])
	var parts []string
	for i, doc := range contextDocs {
		parts = append(parts, fmt.Sprintf("%d. %s", i+1, doc.PageContent))
	}

	return strings.Join(parts, "\n\n")
}

// ContextDoc 知识库文档结构（对应 Python 的 doc 对象）
type ContextDoc struct {
	PageContent string                 `json:"page_content"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// FormatWithReaderResult 带 Reader 结果的格式化（对应 Python 的 reader_result 处理）
func (pt *PromptTemplate) FormatWithReaderResult(ctx context.Context, contextDocs []ContextDoc, readerResult *ReaderResult, query string, history []*schema.Message) ([]*schema.Message, error) {
	var contextText string

	if readerResult != nil && len(readerResult.Fragments) > 0 {
		// 如果 reader 模型查询到了资料，则将资料合并向量数据库查询到的信息一起加入到上下文信息中
		// 对应 Python 的复杂逻辑
		var parts []string

		// 添加 reader 结果
		for i, fragment := range readerResult.Fragments {
			parts = append(parts, fmt.Sprintf("%d. %s", i+1, fragment.Content))
		}

		// 添加向量数据库结果
		for i, doc := range contextDocs {
			parts = append(parts, fmt.Sprintf("%d. %s", len(readerResult.Fragments)+i+1, doc.PageContent))
		}

		contextText = strings.Join(parts, "\n\n")
	} else {
		// 只有向量数据库结果
		contextText = pt.buildContextText(contextDocs)
	}

	// 使用带历史的格式化
	return pt.FormatWithHistory(ctx, contextText, query, history)
}

// ReaderResult Reader 模型结果（对应 Python 的 ReaderResult）
type ReaderResult struct {
	Fragments []Fragment `json:"fragments"`
}

// Fragment Reader 模型片段（对应 Python 的 fragment）
type Fragment struct {
	Content string `json:"content"`
}
