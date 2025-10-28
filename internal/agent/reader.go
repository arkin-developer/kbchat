package agent

import (
	"context"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	flowagent "github.com/cloudwego/eino/flow/agent"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

type ReaderAgent struct {
	Agent     *react.Agent
	ChatModel *openai.ChatModel
	Tools     []tool.BaseTool
	MaxStep   int
	Verbose   bool
}

func NewReaderAgent() *ReaderAgent {
	ra := &ReaderAgent{
		Verbose: config.App.AgentVerbose,
		MaxStep: 15,
	}

	// 初始化ChatModel
	logger.Info("初始化ChatModel", "api_base", config.App.SiliconcloudAPIBase, "model", config.App.LLMModel)
	chatModel, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		Model:       config.App.LLMModel,
		MaxTokens:   &config.App.LLMMaxTokens,
		Temperature: &config.App.LLMTemperature,
		APIKey:      config.App.SiliconcloudAPIKey,
		BaseURL:     config.App.SiliconcloudAPIBase,
	})
	if err != nil {
		panic(err)
	}
	// 传入大模型，工具的描述信息
	chatModel.BindTools(
		[]*schema.ToolInfo{
			ListFileFuncInfo(),
			SearchKeywordFuncInfo(),
			ReadFileContentFuncInfo(),
		},
	)

	// 传给Agent，实际执行的函数
	tools := []tool.BaseTool{
		&ListFileFunc{},
		&SearchKeywordFunc{},
		&ReadFileContentFunc{},
	}

	agentConfig := &react.AgentConfig{
		Model:       chatModel,
		ToolsConfig: compose.ToolsNodeConfig{Tools: tools},
		MessageModifier: func(ctx context.Context, msgs []*schema.Message) []*schema.Message {
			result := []*schema.Message{
				{Role: schema.System, Content: ra.GetSystemPrompt()},
			}
			result = append(result, msgs...)
			return result
		},
		MaxStep: ra.MaxStep,
	}
	agent, err := react.NewAgent(context.Background(), agentConfig)
	if err != nil {
		panic(err)
	}

	ra.Agent = agent
	ra.ChatModel = chatModel
	ra.Tools = tools

	logger.Info("ReaderAgent初始化完成")
	return ra
}

func (ra *ReaderAgent) GetSystemPrompt() string {
	return `你是一名通过“本地文件检索→定位片段→引用原文”来回答问题的助手。

你可以使用以下工具：
- list_files_tool：列出上传目录中的所有文件
- search_keyword_tool：在文件中按关键词搜索并返回相关行
- read_file_content_tool：按行范围读取文件内容

【工作准则】
1. 先列出可用文件，再进行关键词搜索，最后精读需要的片段
2. 必须基于文件原文作答，避免臆测，不输出无法证实的信息
3. 引用时尽量附上文件名与大致行号范围（若可得）
4. 当已有足够证据即可作答时，停止继续调用工具
5. 优先少量多次检索；必要时再读取较大范围的内容

【关键词格式】
- 中文关键词：用空格分隔（如："项目 依赖 管理"）
- 英文关键词：用逗号分隔（如："error handling, retry policy"）

【强制响应格式】（每次回复均需包含）
思考：[当前判断、信息缺口、下一步计划]
行动：[将采取的具体动作，如调用某个工具及理由]

示例（通用）：
思考：我需要先了解有哪些文件可用，以便缩小搜索范围。
行动：调用 list_files_tool，然后基于文件名与主题挑选关键词进行搜索。

请严格遵循以上流程与格式，并仅依据检索到的真实文件内容回答问题。`
}

// Generate 生成对话
func (ra *ReaderAgent) Generate(ctx context.Context, query string) (string, error) {
	msgs := []*schema.Message{
		{Role: schema.User, Content: query},
	}

	// 通过开关决定是否注入思考过程回调（参考官方按调用注入的做法）
	if ra.Verbose {
		cbOpt := flowagent.WithComposeOptions(compose.WithCallbacks(NewAgentCallback(true)))
		msg, err := ra.Agent.Generate(ctx, msgs, cbOpt)
		if err != nil {
			return "", err
		}
		return msg.String(), nil
	}

	msg, err := ra.Agent.Generate(ctx, msgs)
	if err != nil {
		return "", err
	}

	return msg.String(), nil
}
