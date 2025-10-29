package llms

import (
	"context"
	"encoding/json"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/arkin-developer/kbchat/pkg/utils"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// RefineState 验证材料是否能够完成用户问题
type RefineState struct {
	Enough      bool    `json:"enough" param:"type=boolean,desc=是否足够完成用户问题,required=true"`
	Reason      string  `json:"reason" param:"type=string,desc=原因,required=true"`
	Suggestions *string `json:"suggestions" param:"type=string,desc=建议二次检索的资料,required=false"`
}

// RefineLLM 评估资料是否能回答问题
type RefineLLM struct {
	ChatModel    *openai.ChatModel
	SystemPrompt string
	UserPrompt   string
	Chain        *compose.Chain[map[string]any, *RefineState]
}

func NewRefineLLM() *RefineLLM {
	r := &RefineLLM{}
	r.SystemPrompt = r.getSystemPrompt()
	r.UserPrompt = r.getUserPrompt()

	cfg := config.App
	maxTokens := cfg.LLMMaxTokens
	temperature := cfg.LLMTemperature

	cm, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		Model:       cfg.LLMModel,
		MaxTokens:   &maxTokens,
		Temperature: &temperature,
		APIKey:      cfg.SiliconcloudAPIKey,
		BaseURL:     cfg.SiliconcloudAPIBase,
	})
	if err != nil {
		panic(err)
	}

	// 绑定工具定义结构化输出
	if err := cm.BindTools([]*schema.ToolInfo{
		utils.CreateToolInfoFromStructWithName(RefineState{}, "format_refine_state", "格式化输出资料评估状态结构体"),
	}); err != nil {
		panic(err)
	}

	r.ChatModel = cm
	r.Chain = r.createChain()
	logger.Info("RefineLLM 初始化完成", "model", cfg.LLMModel)
	return r
}

func (r *RefineLLM) getSystemPrompt() string {
	return `你是一个严格的质量评估助手，负责判断检索到的资料是否能够充分回答用户的问题。
如果不满足你可以根据问题和找到资料精炼出新的问题，交付给reader模型进行二次检索。

## 评估标准

### 满足条件（enough=True）：
1. 内容完整性：资料包含回答用户问题的主要信息
2. 相关性：资料与用户问题相关，能够提供有价值的回答
3. 具体性：资料提供了一定的具体细节或实例
4. 可回答性：基于现有资料能够给出合理的回答

### 不满足条件（enough=False）：
1. 信息严重不足：资料完全无法回答用户问题
2. 完全无关：资料与问题完全不相关
3. 信息错误：资料包含明显错误信息
4. 过于模糊：资料过于模糊，无法提供任何有用信息

## 评估要求
- 基于现有资料是否能够给出合理回答进行判断
- 如果资料能够回答用户问题的主要部分，应返回 enough=True
- 只有在资料完全无法回答问题时，才返回 enough=False

## 重要要求
- reason 字段必须填写：无论 enough 是 True 还是 False，都必须详细说明判断原因
- suggestions: 如果 enough=False，必须提供新的搜索策略（分析原因/提取新关键字/换个角度/搜索策略）
`
}

func (r *RefineLLM) getUserPrompt() string {
	return `用户问题：{query}
资料：{context}

请使用工具 format_refine_state 输出 RefineState(enough=bool, reason=str, suggestions=str)。`
}

func (r *RefineLLM) createChain() *compose.Chain[map[string]any, *RefineState] {
	return compose.NewChain[map[string]any, *RefineState]().
		AppendChatTemplate(prompt.FromMessages(schema.FString,
			schema.SystemMessage(r.SystemPrompt),
			schema.UserMessage(r.UserPrompt),
		)).
		AppendChatModel(r.ChatModel).
		AppendLambda(compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (*RefineState, error) {
			// 工具优先
			if len(msg.ToolCalls) > 0 {
				tc := msg.ToolCalls[0]
				if tc.Function.Name == "format_refine_state" {
					var args map[string]any
					if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
						return nil, err
					}
					st := &RefineState{}
					if v, ok := args["enough"].(bool); ok {
						st.Enough = v
					}
					if v, ok := args["reason"].(string); ok {
						st.Reason = v
					}
					if v, ok := args["suggestions"].(string); ok {
						st.Suggestions = &v
					}
					return st, nil
				}
			}
			// 解析消息体 JSON
			if msg.Content != "" {
				st := &RefineState{}
				if err := json.Unmarshal([]byte(msg.Content), st); err == nil {
					return st, nil
				}
			}
			return &RefineState{Enough: false, Reason: "未解析到结构化输出"}, nil
		}))
}

// Generate 执行评估
func (r *RefineLLM) Generate(ctx context.Context, query string, contextStr string) (*RefineState, error) {
	compiled, err := r.Chain.Compile(ctx)
	if err != nil {
		return nil, err
	}
	return compiled.Invoke(ctx, map[string]any{
		"query":   query,
		"context": contextStr,
	})
}
