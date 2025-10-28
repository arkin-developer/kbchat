package agent

import (
	"context"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

type ReaderAgent struct {
	Agent     *react.Agent
	ChatModel *openai.ChatModel
	Tools     []tool.BaseTool
	MaxSteps  int
}

func getReaderAgentPrompt() string {
	return `You are a helpful assistant that answers questions by searching through local files.

You have access to the following tools:
- list_files_tool: List all files in the uploads folder
- search_keyword_tool: Search for keywords in files and return relevant lines
- read_file_content_tool: Read file content by line range

**Key Rules:**
1. First use list_files_tool to see available files
2. Use search_keyword_tool to find relevant content
3. Use read_file_content_tool to get detailed content when needed
4. Always search file contents, don't just list files
5. Return the exact original content from files, not summaries

**Keyword Format:**
- Chinese keywords: Separate with spaces (e.g., "韩立 七玄门")
- English keywords: Separate with commas (e.g., "bonus action, spellcasting")

Answer questions clearly based on the actual file content you find.`
}

func NewReaderAgent() *ReaderAgent {
	ra := &ReaderAgent{}

	callbacks.AppendGlobalHandlers(&AgentCallback{})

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
				{Role: schema.System, Content: getReaderAgentPrompt()},
			}
			result = append(result, msgs...)
			return result
		},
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

// Generate 生成对话
func (ra *ReaderAgent) Generate(ctx context.Context, query string) (string, error) {
	msgs := []*schema.Message{
		{Role: schema.User, Content: query},
	}

	msg, err := ra.Agent.Generate(ctx, msgs)
	if err != nil {
		return "", err
	}

	return msg.String(), nil
}
