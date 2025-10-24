package llms

import (
	"context"
	"fmt"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

// FinishedLLM 判断回答是否正确的大模型
type FinishedLLM struct {
	ChatModel    *openai.ChatModel
	SystemPrompt string
	Memory       *ConversationMemory
}

// 模型结构化输出结构体
type FinishedState struct {
	Finished bool   `json:"finished"`
	Reason   string `json:"reason"`
}

// 构造函数
func NewFinishedLLM() *FinishedLLM {
	finishedLLM := &FinishedLLM{}
	finishedLLM.SystemPrompt = finishedLLM.GetSystemPrompt()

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
	finishedLLM.ChatModel = chatModel
	return finishedLLM
}

// 获取提示词
func (fl *FinishedLLM) GetSystemPrompt() string {
	return `
你是一个智能助手，用于判断AI智能体是否已经完成了对用户问题的回答。

判断标准：
1. 如果回答完整且准确，返回 finished=True
2. 如果回答不完整、不准确或明确表示无法回答，返回 finished=False
3. 如果回答中提到"找不到相关信息"、"无法回答"等，返回 finished=False
4. 根据判断原因，返回 reason 字段，reason 字段为判断原因的描述；
5. 务必使得返回结构为 FinishedState(finished=bool, reason=str)。

请根据用户问题和AI回答的质量来判断是否完成。
`
}

func (fl *FinishedLLM) buildMessages(query string, answer string) []*schema.Message {
	template := prompt.FromMessages(schema.FString,
		schema.SystemMessage(fl.SystemPrompt),
		schema.UserMessage(`
用户问题：{query}
回答：{answer}

请判断回答是否正确，并返回 FinishedState(finished=bool, reason=str)。`),
	)
	variables := map[string]any{
		"query":  query,
		"answer": answer,
	}
	messages, err := template.Format(context.Background(), variables)
	if err != nil {
		panic(fmt.Sprintf("模板格式化失败: %v", err))
	}
	return messages
}
