package llms

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/arkin-developer/kbchat/pkg/utils"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/eino-contrib/jsonschema"
	orderedmap "github.com/wk8/go-ordered-map/v2"
)

// FinishedLLM 判断回答是否正确的大模型
type FinishedLLM struct {
	ChatModel    *openai.ChatModel
	SystemPrompt string
	UserPrompt   string
	Memory       *ConversationMemory
	Chain        *compose.Chain[map[string]any, *FinishedState]
}

// 模型结构化输出结构体（）
type FinishedState struct {
	Finished bool   `json:"finished" param:"type=boolean,desc=回答是否完成,required=true"`
	Reason   string `json:"reason" param:"type=string,desc=判断完成或未完成任务的原因,required=true"`
}

// 构造函数
func NewFinishedLLM() *FinishedLLM {
	finishedLLM := &FinishedLLM{}
	finishedLLM.SystemPrompt = finishedLLM.GetSystemPrompt()
	finishedLLM.UserPrompt = finishedLLM.getUserPrompt()
	cfg := config.App
	maxTokens := cfg.LLMMaxTokens
	temperature := cfg.LLMTemperature

	// 创建JSON Schema配置
	chatModelConfig := finishedLLM.createJSONSchemaConfig(&cfg, maxTokens, temperature)

	chatModel, err := openai.NewChatModel(context.Background(), chatModelConfig)
	if err != nil {
		panic(err)
	}

	// Bind tools to ChatModel
	err = chatModel.BindTools([]*schema.ToolInfo{
		utils.CreateToolInfoFromStructWithName(FinishedState{}, "format_finished_state", "格式化输出是否完成的状态结构体"),
	})
	if err != nil {
		panic(err)
	}

	finishedLLM.ChatModel = chatModel
	finishedLLM.Chain = finishedLLM.createChain()

	logger.Info("FinishedLLM初始化完成",
		"model", cfg.LLMModel,
	)

	return finishedLLM
}

// 获取系统提示词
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

func (fl *FinishedLLM) getUserPrompt() string {
	return `
用户问题：{query}
回答：{answer}

请使用工具判断回答是否正确。
`
}

// Generate 生成回复
func (fl *FinishedLLM) Generate(ctx context.Context, query string, answer string) (*FinishedState, error) {
	logger.Info("开始生成FinishedState",
		"query_length", len(query),
		"answer_length", len(answer),
	)

	compiled, err := fl.Chain.Compile(ctx)
	if err != nil {
		return nil, err
	}

	result, err := compiled.Invoke(ctx, map[string]any{
		"query":  query,
		"answer": answer,
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

// createJSONSchemaConfig 创建JSON Schema配置
func (fl *FinishedLLM) createJSONSchemaConfig(cfg *config.Settings, maxTokens int, temperature float32) *openai.ChatModelConfig {
	// 创建JSON Schema
	js := &jsonschema.Schema{
		Type: string(schema.Object),
		Properties: orderedmap.New[string, *jsonschema.Schema](
			orderedmap.WithInitialData(
				orderedmap.Pair[string, *jsonschema.Schema]{
					Key: "finished",
					Value: &jsonschema.Schema{
						Type: string(schema.Boolean),
					},
				},
				orderedmap.Pair[string, *jsonschema.Schema]{
					Key: "reason",
					Value: &jsonschema.Schema{
						Type: string(schema.String),
					},
				},
			),
		),
	}

	return &openai.ChatModelConfig{
		Model:       cfg.LLMModel,
		MaxTokens:   &maxTokens,
		Temperature: &temperature,
		APIKey:      cfg.SiliconcloudAPIKey,
		BaseURL:     cfg.SiliconcloudAPIBase,
		ResponseFormat: &openai.ChatCompletionResponseFormat{
			Type: openai.ChatCompletionResponseFormatTypeJSONSchema,
			JSONSchema: &openai.ChatCompletionResponseFormatJSONSchema{
				Name:        "finished_state",
				Description: "判断AI回答是否完成的状态",
				Strict:      false,
				JSONSchema:  js,
			},
		},
	}
}

// 创建 Chain
func (fl *FinishedLLM) createChain() *compose.Chain[map[string]any, *FinishedState] {
	chain := compose.NewChain[map[string]any, *FinishedState]().
		AppendChatTemplate(prompt.FromMessages(schema.FString,
			schema.SystemMessage(fl.SystemPrompt),
			schema.UserMessage(fl.UserPrompt),
		)).
		AppendChatModel(fl.ChatModel).
		AppendLambda(compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (*FinishedState, error) {
			// 调用工具格式化
			if len(msg.ToolCalls) > 0 {
				toolCall := msg.ToolCalls[0]
				if toolCall.Function.Name == "format_finished_state" {
					var args map[string]any
					err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args)
					if err != nil {
						logger.Error("工具调用参数解析失败", "error", err, "arguments", toolCall.Function.Arguments)
						return nil, err
					}
					logger.Info("工具调用参数解析成功", "tool_name", toolCall.Function.Name, "args", args)
					return &FinishedState{
						Finished: args["finished"].(bool),
						Reason:   args["reason"].(string),
					}, nil
				}
			}
			// 解析模型返回的内容
			if msg.Content != "" {
				logger.Info("开始解析模型返回内容", "content_length", len(msg.Content))
				result := &FinishedState{}
				err := json.Unmarshal([]byte(msg.Content), result)
				if err != nil {
					logger.Warn("JSON解析失败，尝试清理后重试", "error", err, "content", msg.Content)
					// JSON解析失败，尝试从文本中提取JSON
					cleanedContent := cleanJSONContent(msg.Content)
					logger.Info("JSON内容清理完成", "original_length", len(msg.Content), "cleaned_length", len(cleanedContent))
					err = json.Unmarshal([]byte(cleanedContent), result)
					if err != nil {
						logger.Error("JSON解析最终失败", "error", err, "cleaned_content", cleanedContent)
						return nil, err
					}
					logger.Info("JSON解析重试成功", "result", result)
				} else {
					logger.Info("JSON解析成功", "result", result)
				}
				return result, nil
			}

			logger.Error("未找到工具调用结果且模型返回内容为空")
			return nil, errors.New("未找到工具调用结果且模型返回内容为空")
		}))
	return chain
}

// cleanJSONContent 清理JSON内容，移除代码块标记和多余空白
func cleanJSONContent(content string) string {
	// 移除代码块标记
	content = strings.ReplaceAll(content, "```json", "")
	content = strings.ReplaceAll(content, "```", "")
	content = strings.TrimSpace(content)
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start != -1 && end != -1 && end > start {
		return content[start : end+1]
	}

	return content
}
