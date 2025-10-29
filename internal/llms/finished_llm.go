package llms

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/arkin-developer/kbchat/pkg/utils"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// FinishedLLM 判断回答是否正确的大模型
type FinishedLLM struct {
	ChatModel    *openai.ChatModel
	SystemPrompt string
	UserPrompt   string
	Chain        *compose.Chain[map[string]any, *FinishedState]
}

// 模型结构化输出结构体（）
type FinishedState struct {
	Finished bool   `json:"finished" param:"type=boolean,desc=回答是否完成,required=true"`
	Reason   string `json:"reason" param:"type=string,desc=判断完成或未完成任务的原因，如果未完成，需要说明具体原因，如果完成，reason为空,required=true"`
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

重要：你必须使用 format_finished_state 工具来返回判断结果，不要直接返回文本。

判断标准：
1. 如果回答完整且准确，设置 finished=true
2. 如果回答不完整、不准确、为空或明确表示无法回答，设置 finished=false
3. 如果回答中提到"找不到相关信息"、"无法回答"、"需要更多信息"等，设置 finished=false
4. 在 reason 字段中说明判断原因

请根据用户问题和AI回答的质量来判断是否完成，并使用工具返回结果。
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

// createJSONSchemaConfig 创建ChatModel配置
func (fl *FinishedLLM) createJSONSchemaConfig(cfg *config.Settings, maxTokens int, temperature float32) *openai.ChatModelConfig {
	return &openai.ChatModelConfig{
		Model:       cfg.LLMModel,
		MaxTokens:   &maxTokens,
		Temperature: &temperature,
		APIKey:      cfg.SiliconcloudAPIKey,
		BaseURL:     cfg.SiliconcloudAPIBase,
		// 移除 ResponseFormat，DeepSeek API 不支持 JSONSchema 格式
		// 改为使用工具调用方式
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
						logger.Warn("JSON解析失败，使用文本分析作为回退", "error", err)
						// 如果还是失败，使用文本分析作为回退
						return parseFinishedStateFromText(msg.Content), nil
					}
					logger.Info("JSON解析重试成功", "result", result)
				} else {
					logger.Info("JSON解析成功", "result", result)
				}
				return result, nil
			}

			logger.Warn("未找到工具调用且内容为空，使用默认值（未完成）")
			// 作为最后的回退，返回未完成状态
			return &FinishedState{
				Finished: false,
				Reason:   "无法获取判断结果：未找到工具调用且内容为空",
			}, nil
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

// parseFinishedStateFromText 从文本中智能判断是否完成（回退机制）
func parseFinishedStateFromText(content string) *FinishedState {
	content = strings.ToLower(content)

	// 检查是否表示未完成的关键词
	unfinishedKeywords := []string{
		"无法", "不能", "需要", "缺少", "没有提供", "无法获取",
		"找不到", "未找到", "不能判断", "无法判断", "需要更多",
		"不确定", "不完整", "不准确",
	}

	// 检查未完成关键词
	for _, keyword := range unfinishedKeywords {
		if strings.Contains(content, keyword) {
			return &FinishedState{
				Finished: false,
				Reason:   "从文本分析：检测到未完成的关键词 - " + keyword,
			}
		}
	}

	// 如果内容很短（通常是错误消息），默认未完成
	if len(content) < 50 {
		return &FinishedState{
			Finished: false,
			Reason:   "从文本分析：内容过短，无法判断是否完成",
		}
	}

	// 默认：如果没有工具调用，说明可能缺少必要信息，返回未完成
	return &FinishedState{
		Finished: false,
		Reason:   "从文本分析：无法明确判断，默认为未完成",
	}
}
