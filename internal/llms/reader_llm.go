package llms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/arkin-developer/kbchat/pkg/utils"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type ReaderLLM struct {
	ChatModel    *openai.ChatModel
	SystemPrompt string
	UserPrompt   string
	Memory       *ConversationMemory
	Chain        *compose.Chain[map[string]any, *ReaderResult]
	FilesPath    string
}

type DocumentFragment struct {
	FilePath  string `json:"file_path" param:"type=string,desc=文档片段的文件绝对路径,required=true"`
	Content   string `json:"content" param:"type=string,desc=文件内容,required=true"`
	StartLine int    `json:"start_line" param:"type=integer,desc=起始行数,required=true"`
	EndLine   int    `json:"end_line" param:"type=integer,desc=结束行数,required=true"`
}

type ReaderResult struct {
	Fragments []DocumentFragment `json:"fragments" param:"type=array,desc=文档片段,required=true"`
}

// 工具请求结构体
type ListFilesRequest struct{}

type ReadFileRequest struct {
	FilePath  string `json:"file_path" param:"type=string,desc=文件路径,required=true"`
	StartLine int    `json:"start_line" param:"type=integer,desc=起始行数,required=false"`
	EndLine   int    `json:"end_line" param:"type=integer,desc=结束行数,required=false"`
}

type SearchFileRequest struct {
	FilePath     string `json:"file_path" param:"type=string,desc=文件路径,required=true"`
	Keyword      string `json:"keyword" param:"type=string,desc=关键词,required=true"`
	ContextLines int    `json:"context_lines" param:"type=integer,desc=上下文行数,required=false"`
}

type FindRelevantRequest struct {
	FilePath   string `json:"file_path" param:"type=string,desc=文件路径,required=true"`
	Query      string `json:"query" param:"type=string,desc=查询条件,required=true"`
	MaxResults int    `json:"max_results" param:"type=integer,desc=最大结果数,required=false"`
}

func NewReaderLLM() *ReaderLLM {
	readerLLM := &ReaderLLM{}
	readerLLM.SystemPrompt = readerLLM.GetSystemPrompt()
	readerLLM.Memory = NewConversationMemoryFromConfig()

	// 设置文件路径
	cfg := config.App
	readerLLM.FilesPath = cfg.UploadTempPath
	if readerLLM.FilesPath == "" {
		readerLLM.FilesPath = "./uploads" // 默认路径
	}

	// 创建 ChatModel 配置（包含 JSON Schema）
	chatModelConfig := readerLLM.createJSONSchemaConfig(&cfg, cfg.LLMMaxTokens, float32(cfg.LLMTemperature))

	chatModel, err := openai.NewChatModel(context.Background(), chatModelConfig)
	if err != nil {
		panic(err)
	}

	// 绑定工具 - 使用 BindTools 让模型选择是否使用工具
	err = chatModel.BindTools([]*schema.ToolInfo{
		utils.CreateToolInfoFromStructWithName(ListFilesRequest{}, "list_files_tool", "列出资料文件夹中的所有文件"),
		utils.CreateToolInfoFromStructWithName(ReadFileRequest{}, "read_file_content_tool", "读取文件内容，支持指定行数范围"),
		utils.CreateToolInfoFromStructWithName(SearchFileRequest{}, "search_in_file_tool", "在文件中搜索关键词，返回匹配的上下文"),
		utils.CreateToolInfoFromStructWithName(FindRelevantRequest{}, "find_relevant_content_tool", "根据查询条件智能定位相关内容"),
	})
	if err != nil {
		panic(err)
	}

	readerLLM.ChatModel = chatModel
	readerLLM.Chain = readerLLM.createChain()

	logger.Info("ReaderLLM初始化完成", "model", cfg.LLMModel, "files_path", readerLLM.FilesPath)
	return readerLLM
}

// GetSystemPrompt 获取系统提示词
func (rl *ReaderLLM) GetSystemPrompt() string {
	return `
你是一个专门查询资料的助手，用户输入问题，你根据问题去本地文件去查询资料，直到查询到关键信息为止。

你有以下工具可以使用：
1. list_files_tool: 列出资料文件夹中的所有文件路径(无参数)
2. read_file_content_tool: 读取文件内容，支持指定行数范围(file_path, start_line, end_line)
3. search_in_file_tool: 在文件中搜索关键词，返回匹配的上下文(file_path, keyword, context_lines)  
4. find_relevant_content_tool: 根据查询条件智能定位相关内容(file_path, query, max_results)

注意：仅仅列出文件是不够的，你必须进一步搜索文件内容来回答用户的问题。

使用策略：
1. 首先使用 list_files_tool 查看有哪些文件可用
2. 根据用户问题，选择合适的文件进行查询
3. 使用 search_in_file_tool 或 find_relevant_content_tool 定位相关内容
4. 如果需要详细内容，使用 read_file_content_tool 读取具体内容
5. 你可以根据查询记录去决策下一步的动作，例如查询行数范围是否需要调整，或者使用其他工具来获取更多信息
6. 每次对片段的整理必须符合DocumentFragment的格式，并返回给用户
7. 你含有上下文记录，你可以根据上下文信息来决策下一步的动作，例如查询行数范围是否需要调整，或者使用其他工具来获取更多信息

重要：列出文件后，必须进一步使用其他工具来搜索和读取文件内容，不能只停留在列出文件这一步。

重要：你必须主动使用这些工具来查找相关原文，然后将找到的原文（精准匹配原文）整理返回给用户。

注意：最终输出的时候是多个片段，格式为
ReaderResult 格式：{
    "fragments": [DocumentFragment]
}
DocumentFragment格式：
{
    "file_path": "文件绝对路径",
    "content": "文件内容",
    "start_line": "起始行数",
    "end_line": "结束行数"
}

警告：不要生成虚假的文件路径或内容，必须通过工具调用获取真实数据。

强制要求：你必须使用工具来查询文件，不能直接返回空结果。如果第一次查询没有结果，请尝试其他工具或调整查询参数。
`
}

// GetUserPrompt 获取用户提示词
func (rl *ReaderLLM) GetUserPrompt(query string, suggestions string) string {
	userPrompt := "用户的问题：" + query
	if suggestions != "" {
		userPrompt += "建议：" + suggestions
	}
	return userPrompt

}

func (rl *ReaderLLM) createChain() *compose.Chain[map[string]any, *ReaderResult] {
	return compose.NewChain[map[string]any, *ReaderResult]().
		AppendChatTemplate(prompt.FromMessages(schema.FString,
			schema.SystemMessage(rl.SystemPrompt),
			schema.MessagesPlaceholder("history", false),
			schema.UserMessage("{query}"),
		)).
		AppendChatModel(rl.ChatModel).
		AppendLambda(compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (*ReaderResult, error) {
			logger.Info("处理消息", "tool_calls_count", len(msg.ToolCalls), "content", msg.Content)

			// 优先处理工具调用
			if len(msg.ToolCalls) > 0 {
				toolCall := msg.ToolCalls[0]
				logger.Info("执行工具调用", "tool_name", toolCall.Function.Name, "arguments", toolCall.Function.Arguments)

				var args map[string]any
				if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
					logger.Error("工具调用参数解析失败", "error", err, "arguments", toolCall.Function.Arguments)
					return nil, err
				}

				switch toolCall.Function.Name {
				case "list_files_tool":
					return rl.listFilesTool(ctx, args)
				case "read_file_content_tool":
					return rl.readFileContentTool(ctx, args)
				case "search_in_file_tool":
					return rl.searchInFileTool(ctx, args)
				case "find_relevant_content_tool":
					return rl.findRelevantContentTool(ctx, args)
				default:
					logger.Error("未知工具调用", "tool_name", toolCall.Function.Name)
					return nil, errors.New("未知工具调用")
				}
			}

			// 处理JSON Schema响应
			if msg.Content != "" {
				logger.Info("解析JSON Schema响应", "content", msg.Content)
				result := &ReaderResult{}
				if err := json.Unmarshal([]byte(msg.Content), result); err != nil {
					cleanedContent := cleanReaderJSONContent(msg.Content)
					if err := json.Unmarshal([]byte(cleanedContent), result); err != nil {
						logger.Error("JSON解析失败", "error", err, "content", cleanedContent)
						return &ReaderResult{Fragments: []DocumentFragment{}}, nil
					}
				}
				logger.Info("JSON Schema解析成功", "fragments_count", len(result.Fragments))
				return result, nil
			}

			return &ReaderResult{Fragments: []DocumentFragment{}}, nil
		}))
}

// Generate 根据问题生成回答
func (rl *ReaderLLM) Generate(ctx context.Context, query string, suggestions string) (*ReaderResult, error) {
	logger.Info("开始生成ReaderResult", "query_length", len(query), "suggestions_length", len(suggestions))

	compiled, err := rl.Chain.Compile(ctx)
	if err != nil {
		return nil, err
	}

	rl.UserPrompt = rl.GetUserPrompt(query, suggestions)

	// 构建变量，包含历史消息
	variables := map[string]any{
		"query":   rl.UserPrompt,
		"history": rl.Memory.GetHistory(),
	}

	result, err := compiled.Invoke(ctx, variables)
	if err != nil {
		return nil, err
	}

	// 将结果序列化为文本
	resultText := rl.serializeResult(result)
	logger.Info("ReaderResult", "result_text", resultText)

	// 保存对话到 memory
	rl.Memory.AddInteraction(rl.UserPrompt, resultText)

	return result, nil
}

// serializeResult 将ReaderResult序列化为文本
func (rl *ReaderLLM) serializeResult(result *ReaderResult) string {
	if result == nil {
		return "无结果"
	}

	if len(result.Fragments) == 0 {
		return "未找到相关片段"
	}

	var text strings.Builder
	text.WriteString("找到相关片段:\n")

	for i, fragment := range result.Fragments {
		text.WriteString(fmt.Sprintf("片段 %d:\n", i+1))
		text.WriteString(fmt.Sprintf("  文件: %s\n", fragment.FilePath))
		text.WriteString(fmt.Sprintf("  行数: %d-%d\n", fragment.StartLine, fragment.EndLine))
		text.WriteString(fmt.Sprintf("  内容: %s\n", fragment.Content))
		text.WriteString("\n")
	}

	return text.String()
}

// listFilesTool 列出资料文件夹中的所有文件
func (rl *ReaderLLM) listFilesTool(ctx context.Context, args map[string]any) (*ReaderResult, error) {
	logger.Info("执行listFilesTool", "files_path", rl.FilesPath)

	_ = ctx
	_ = args

	if _, err := os.Stat(rl.FilesPath); os.IsNotExist(err) {
		logger.Error("文件夹不存在", "path", rl.FilesPath)
		return &ReaderResult{Fragments: []DocumentFragment{}}, nil
	}

	var files []DocumentFragment
	err := filepath.WalkDir(rl.FilesPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			relPath, _ := filepath.Rel(rl.FilesPath, path)
			absPath, _ := filepath.Abs(path)
			info, _ := d.Info()

			// 获取文件大小
			size := info.Size()
			modified := info.ModTime().Format("2006-01-02 15:04:05")

			files = append(files, DocumentFragment{
				FilePath:  absPath,
				Content:   fmt.Sprintf("文件: %s (大小: %d 字节, 修改时间: %s)\n这是文件列表，需要进一步搜索文件内容来回答用户问题", relPath, size, modified),
				StartLine: 0,
				EndLine:   0,
			})
		}
		return nil
	})

	if err != nil {
		logger.Error("遍历文件夹失败", "error", err)
		return &ReaderResult{Fragments: []DocumentFragment{}}, nil
	}

	logger.Info("列出文件完成", "file_count", len(files))
	return &ReaderResult{Fragments: files}, nil
}

// readFileContentTool 读取文件内容，支持指定行数范围
func (rl *ReaderLLM) readFileContentTool(ctx context.Context, args map[string]any) (*ReaderResult, error) {
	_ = ctx

	filePath, _ := args["file_path"].(string)
	startLine, _ := args["start_line"].(float64)
	endLine, _ := args["end_line"].(float64)

	// 如果文件路径是相对路径，则基于FilesPath构建绝对路径
	if !filepath.IsAbs(filePath) {
		filePath = filepath.Join(rl.FilesPath, filePath)
	}

	logger.Info("执行readFileContentTool", "file_path", filePath, "start_line", startLine, "end_line", endLine)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		logger.Error("文件不存在", "file_path", filePath)
		return &ReaderResult{Fragments: []DocumentFragment{}}, nil
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		logger.Error("读取文件失败", "error", err, "file_path", filePath)
		return &ReaderResult{Fragments: []DocumentFragment{}}, nil
	}

	lines := strings.Split(string(content), "\n")
	totalLines := len(lines)

	startIdx := int(startLine) - 1
	if startIdx < 0 {
		startIdx = 0
	}

	endIdx := int(endLine)
	if endIdx <= 0 || endIdx > totalLines {
		endIdx = totalLines
	}

	if startIdx >= endIdx {
		return &ReaderResult{Fragments: []DocumentFragment{}}, nil
	}

	selectedLines := lines[startIdx:endIdx]
	contentStr := strings.Join(selectedLines, "\n")

	fragment := DocumentFragment{
		FilePath:  filePath,
		Content:   contentStr,
		StartLine: startIdx + 1,
		EndLine:   endIdx,
	}

	logger.Info("读取文件内容完成", "file_path", filePath, "total_lines", totalLines, "selected_lines", len(selectedLines))
	return &ReaderResult{Fragments: []DocumentFragment{fragment}}, nil
}

// searchInFileTool 在文件中搜索关键词，返回匹配的上下文
func (rl *ReaderLLM) searchInFileTool(ctx context.Context, args map[string]any) (*ReaderResult, error) {
	_ = ctx

	filePath, _ := args["file_path"].(string)
	keyword, _ := args["keyword"].(string)
	contextLines, _ := args["context_lines"].(float64)

	if contextLines <= 0 {
		contextLines = 3
	}

	// 如果文件路径是相对路径，则基于FilesPath构建绝对路径
	if !filepath.IsAbs(filePath) {
		filePath = filepath.Join(rl.FilesPath, filePath)
	}

	logger.Info("执行searchInFileTool", "file_path", filePath, "keyword", keyword, "context_lines", contextLines)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		logger.Error("文件不存在", "file_path", filePath)
		return &ReaderResult{Fragments: []DocumentFragment{}}, nil
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		logger.Error("读取文件失败", "error", err, "file_path", filePath)
		return &ReaderResult{Fragments: []DocumentFragment{}}, nil
	}

	lines := strings.Split(string(content), "\n")
	var fragments []DocumentFragment

	for i, line := range lines {
		if strings.Contains(strings.ToLower(line), strings.ToLower(keyword)) {
			startIdx := i - int(contextLines)
			if startIdx < 0 {
				startIdx = 0
			}
			endIdx := i + int(contextLines) + 1
			if endIdx > len(lines) {
				endIdx = len(lines)
			}

			contextLines := lines[startIdx:endIdx]
			contentStr := strings.Join(contextLines, "\n")

			fragments = append(fragments, DocumentFragment{
				FilePath:  filePath,
				Content:   contentStr,
				StartLine: startIdx + 1,
				EndLine:   endIdx,
			})
		}
	}

	logger.Info("搜索文件完成", "file_path", filePath, "keyword", keyword, "matches", len(fragments))
	return &ReaderResult{Fragments: fragments}, nil
}

// findRelevantContentTool 根据查询条件智能定位相关内容
func (rl *ReaderLLM) findRelevantContentTool(ctx context.Context, args map[string]any) (*ReaderResult, error) {
	_ = ctx

	filePath, _ := args["file_path"].(string)
	query, _ := args["query"].(string)
	maxResults, _ := args["max_results"].(float64)

	if maxResults <= 0 {
		maxResults = 5
	}

	// 如果文件路径是相对路径，则基于FilesPath构建绝对路径
	if !filepath.IsAbs(filePath) {
		filePath = filepath.Join(rl.FilesPath, filePath)
	}

	logger.Info("执行findRelevantContentTool", "file_path", filePath, "query", query, "max_results", maxResults)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		logger.Error("文件不存在", "file_path", filePath)
		return &ReaderResult{Fragments: []DocumentFragment{}}, nil
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		logger.Error("读取文件失败", "error", err, "file_path", filePath)
		return &ReaderResult{Fragments: []DocumentFragment{}}, nil
	}

	lines := strings.Split(string(content), "\n")
	queryWords := strings.Fields(strings.ToLower(query))

	type ScoredLine struct {
		Score   int
		LineNum int
		Content string
	}

	var scoredLines []ScoredLine

	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		lineLower := strings.ToLower(line)
		score := 0
		for _, word := range queryWords {
			if strings.Contains(lineLower, word) {
				score++
			}
		}

		if score > 0 {
			scoredLines = append(scoredLines, ScoredLine{
				Score:   score,
				LineNum: i + 1,
				Content: line,
			})
		}
	}

	// 按相关性排序
	sort.Slice(scoredLines, func(i, j int) bool {
		return scoredLines[i].Score > scoredLines[j].Score
	})

	var fragments []DocumentFragment
	for i, scoredLine := range scoredLines {
		if i >= int(maxResults) {
			break
		}

		fragments = append(fragments, DocumentFragment{
			FilePath:  filePath,
			Content:   scoredLine.Content,
			StartLine: scoredLine.LineNum,
			EndLine:   scoredLine.LineNum,
		})
	}

	logger.Info("查找相关内容完成", "file_path", filePath, "query", query, "results", len(fragments))
	return &ReaderResult{Fragments: fragments}, nil
}

// ClearMemory 清空对话记忆
func (rl *ReaderLLM) ClearMemory() {
	if rl.Memory != nil {
		rl.Memory.Clear()
		logger.Info("已清空ReaderLLM记忆")
	}
}

// createJSONSchemaConfig 创建JSON Schema配置
func (rl *ReaderLLM) createJSONSchemaConfig(cfg *config.Settings, maxTokens int, temperature float32) *openai.ChatModelConfig {
	return &openai.ChatModelConfig{
		Model:       cfg.LLMModel,
		MaxTokens:   &maxTokens,
		Temperature: &temperature,
		APIKey:      cfg.SiliconcloudAPIKey,
		BaseURL:     cfg.SiliconcloudAPIBase,
	}
}

// cleanReaderJSONContent 清理JSON内容，移除代码块标记和多余空白
func cleanReaderJSONContent(content string) string {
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
