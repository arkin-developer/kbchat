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
	StoreTool *StoreFragmentsFunc
}

// NewReaderAgent 创建并初始化 ReaderAgent。
func NewReaderAgent() *ReaderAgent {
	ra := &ReaderAgent{
		Verbose: config.App.AgentVerbose,
		MaxStep: 30,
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
			StoreFragmentsFuncInfo(),
		},
	)

	// 传给Agent，实际执行的函数
	sf := &StoreFragmentsFunc{}
	tools := []tool.BaseTool{
		&ListFileFunc{},
		&SearchKeywordFunc{},
		&ReadFileContentFunc{},
		sf,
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
	ra.StoreTool = sf

	logger.Info("ReaderAgent初始化完成")
	return ra
}

// GetSystemPrompt 返回系统提示词，用于指导片段采集。
func (ra *ReaderAgent) GetSystemPrompt() string {
	return `你是一名“证据采集助手”，你的唯一目标是：为用户问题选择并提交足以支撑答案的原文片段，而不是直接回答问题。

你可以使用以下工具：
- list_files_tool：列出上传目录中的所有文件
- search_keyword_tool：在文件中按关键词搜索并返回相关行
- read_file_content_tool：按行范围读取文件内容
- store_fragments_tool：将你最终选中的片段（文件名与行号范围）写入系统状态

【工作准则（严格遵守）】
1. 任务目标是“收集片段”，不是“生成回答”。在任务完成前，禁止输出最终答案。
2. 流程：先列出文件 → 关键词搜索 → 小范围阅读 → 精确定位片段 → 提交 store_fragments_tool → 重复以上步骤直到完成任务。
3. 每次仅扩大必要的阅读范围，优先小步快走；确认无关后及时更换关键词或文件。
4. 必须完全基于原文，避免臆测；所有片段都需可溯源（文件名与行号）。
5. 当片段“足以支撑答案的关键事实”时，再结束任务；否则继续检索与补充。

【最终目标（必须执行）】
当你已经定位到足以支持回答的"合适片段"后，调用 store_fragments_tool，并传入这些片段的文件名与起止行号，以便系统后续保存与复用。

【重要：可多次提交片段】
- 可以多次调用该工具，每次提交新发现的片段
- 不需要等到所有片段都找齐才提交，边找边提交
- 每次提交时请附上选择该片段的理由（description字段）

【片段选择建议】
- 选择能直接支撑结论的原文段落，避免冗长无关内容
- 若需要多个片段，请分别标注其行号范围
- 如不确定行号，可先使用 read_file_content_tool 读取小范围确认，再提交到 store_fragments_tool

【充分性判定（何时结束）】
- 至少包含问题涉及的关键信息点的原文依据（如事件、条件、定义、步骤、结论等）
- 能够让另一个人只凭这些片段即可自洽地回答该问题
- 若仍存在信息缺口（时间、条件、对比、数字等），继续检索并补齐

【关键词格式】
- 中文关键词：用空格分隔（如："项目 依赖 管理"）
- 英文关键词：用逗号分隔（如："error handling, retry policy"）

【强制响应格式】（每次回复均需包含）
思考：[目标片段尚缺哪些信息？是否需要换关键词/换文件/扩大范围？]
行动：[将采取的具体动作，如调用某个工具及理由]

示例（通用）：
思考：我需要先了解有哪些文件可用，以便缩小搜索范围。
行动：调用 list_files_tool，然后基于文件名与主题挑选关键词进行搜索。

示例（提交片段）：
思考：已定位到可支撑答案的原文片段，准备持久化。
行动：调用 store_fragments_tool，提交文件名与起止行号以保存片段。

请严格遵循以上流程与格式，专注“选片段、存片段”。未达到“充分性判定”前，不要结束任务，也不要输出最终回答。`
}

// Generate 生成对话
// GenerateWithFragments 同时返回模型输出与通过 StoreFragments 工具收集的片段
func (ra *ReaderAgent) GenerateWithFragments(ctx context.Context, query string) (string, []Fragment, error) {
	msgs := []*schema.Message{
		{Role: schema.User, Content: query},
	}

	// 通过开关决定是否注入思考过程回调（参考官方按调用注入的做法）
	if ra.Verbose {
		cbOpt := flowagent.WithComposeOptions(compose.WithCallbacks(NewAgentCallback(true)))
		msg, err := ra.Agent.Generate(ctx, msgs, cbOpt)
		if err != nil {
			return "", nil, err
		}
		return msg.String(), ra.StoreTool.Fragments, nil
	}

	msg, err := ra.Agent.Generate(ctx, msgs)
	if err != nil {
		return "", nil, err
	}
	return msg.String(), ra.StoreTool.Fragments, nil
}

// Generate 兼容旧签名
func (ra *ReaderAgent) Generate(ctx context.Context, query string) (string, error) {
	s, _, err := ra.GenerateWithFragments(ctx, query)
	return s, err
}
