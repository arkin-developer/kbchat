package agent

import (
	"context"
	"fmt"

	document "github.com/arkin-developer/kbchat/internal/ducument"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/arkin-developer/kbchat/internal/vectorstore"
	"github.com/cloudwego/eino/compose"

	"github.com/arkin-developer/kbchat/internal/llms"
)

// Mode 表示代理运行模式。
type Mode string

// 代理可用的运行模式常量。
const (
	ModeUpdate Mode = "Update"
	ModeQuery  Mode = "Query"
)

// KBState 表示工作流中的状态载体。
type KBState struct {
	CurrentStep       string
	Query             string
	FilePath          string // 仅在文件上传时才会有值
	QAAnswer          string
	VectorDocs        []string
	DocumentFragments []Fragment
	Mode              Mode // 仅存在两个模式 Update 和 Query
	FinishedState     *llms.FinishedState
	Error             string
	RetryCount        int
}

// NewKBState 创建默认初始状态。
func NewKBState() *KBState {
	return &KBState{
		CurrentStep:       "init",
		Query:             "",
		QAAnswer:          "",
		VectorDocs:        nil,
		DocumentFragments: nil,
		Mode:              ModeQuery,
		FinishedState:     nil,
		Error:             "",
		RetryCount:        0,
	}
}

// KBAgent 知识库代理，封装工作流、LLM 与向量库。
type KBAgent struct {
	graph       *compose.Graph[KBState, KBState]
	finishedLLM *llms.FinishedLLM
	qaLLM       *llms.Qallm
	readerAgent *ReaderAgent
	vectorStore *vectorstore.MilvusStore
	parser      *document.FileParser
	maxRetries  int
	maxSteps    int
}

// NewKBAgent 创建并初始化 KBAgent。
func NewKBAgent() *KBAgent {
	a := &KBAgent{
		maxRetries: 3,
		maxSteps:   10,
	}
	a.graph = a.createGraph()
	a.finishedLLM = llms.NewFinishedLLM()
	a.qaLLM = llms.NewQallm()
	a.readerAgent = NewReaderAgent()
	a.parser = document.NewFileParser()
	vectorStore, err := vectorstore.NewMilvusStore()
	if err != nil {
		logger.Error("创建向量存储失败", "error", err)
		panic(err)
	}
	a.vectorStore = vectorStore
	return a
}

// ClearContext 清空问答上下文（Qallm 历史消息）
func (a *KBAgent) ClearContext() {
	if a.qaLLM != nil {
		a.qaLLM.ClearMemory()
	}
}

// GetContextSize 获取上下文条数
func (a *KBAgent) GetContextSize() int {
	if a.qaLLM == nil {
		return 0
	}
	return a.qaLLM.GetMemorySize()
}

// GetContextHistory 获取格式化的上下文历史（角色+内容）
func (a *KBAgent) GetContextHistory() []string {
	if a.qaLLM == nil {
		return nil
	}
	msgs := a.qaLLM.GetHistory()
	result := make([]string, 0, len(msgs))
	for _, m := range msgs {
		result = append(result, fmt.Sprintf("[%s] %s", m.Role, m.Content))
	}
	return result
}

func (a *KBAgent) createGraph() *compose.Graph[KBState, KBState] {
	graph := compose.NewGraph[KBState, KBState]()

	// 添加节点
	graph.AddLambdaNode("embedding", compose.InvokableLambda(a.EmbeddingNode)) // 添加嵌入节点
	graph.AddLambdaNode("retrieve", compose.InvokableLambda(a.RetrieverNode))
	graph.AddLambdaNode("qa", compose.InvokableLambda(a.QAAnswerNode))
	graph.AddLambdaNode("finish_check", compose.InvokableLambda(a.CheckFinishedNode))
	graph.AddLambdaNode("reader", compose.InvokableLambda(a.ReaderAgentNode))
	graph.AddLambdaNode("error", compose.InvokableLambda(a.ErrorNode))

	// 添加边 - 基础流程
	// 从 START 开始使用条件边，根据 Mode 决定路由
	graph.AddBranch(compose.START, compose.NewGraphBranch(
		a.routeFromStart,
		map[string]bool{"embedding": true, "retrieve": true},
	))
	// 上传模式使用的 embedding 节点执行完成后直接结束
	graph.AddEdge("embedding", compose.END)
	// retrieve 节点后使用条件分支，根据检索结果决定下一步
	graph.AddBranch("retrieve", compose.NewGraphBranch(
		a.routeFromRetrieve,
		map[string]bool{"qa": true, "error": true},
	))
	graph.AddEdge("qa", "finish_check")

	// 条件分支 - 根据完成状态决定下一步
	graph.AddBranch("finish_check", compose.NewGraphBranch(
		a.routeFromFinishCheck,
		map[string]bool{compose.END: true, "reader": true},
	))

	// 条件分支 - 从读者节点支持循环和条件分支
	graph.AddBranch("reader", compose.NewGraphBranch(
		a.routeFromReader,
		map[string]bool{compose.END: true, "retrieve": true, "qa": true, "error": true},
	))

	// 条件分支 - 从问答节点决定下一步
	graph.AddBranch("qa", compose.NewGraphBranch(
		a.routeFromQA,
		map[string]bool{"finish_check": true, compose.END: true, "error": true},
	))

	// 错误处理边 - 错误节点直接结束
	graph.AddEdge("error", compose.END)

	return graph
}

// 路由函数：从 START 决定下一步（根据 Mode）
func (a *KBAgent) routeFromStart(ctx context.Context, state KBState) (string, error) {
	if state.Mode == ModeUpdate {
		return "embedding", nil // 更新模式需要嵌入
	}
	return "retrieve", nil // 查询模式直接检索
}

// 路由函数：从检索节点决定下一步
func (a *KBAgent) routeFromRetrieve(ctx context.Context, state KBState) (string, error) {
	if state.Error != "" {
		return "error", nil // 有错误
	}
	return "qa", nil // 正常流程，继续到问答节点
}

// routeFromEmbedding 已不再使用（embedding 节点已直接结束）

// 路由函数：从完成检查节点决定下一步
func (a *KBAgent) routeFromFinishCheck(ctx context.Context, state KBState) (string, error) {
	if state.FinishedState != nil && state.FinishedState.Finished {
		return compose.END, nil // 完成，结束
	}
	return "reader", nil // 未完成，继续本地检索
}

// 路由函数：从读者节点决定下一步
func (a *KBAgent) routeFromReader(ctx context.Context, state KBState) (string, error) {
	if state.RetryCount >= a.maxRetries {
		return compose.END, nil // 达到最大重试次数
	}
	if state.Error != "" {
		return "error", nil // 有错误
	}
	if len(state.DocumentFragments) == 0 {
		return "retrieve", nil // 未找到片段，回到向量检索
	}
	return "qa", nil // 找到片段，生成回答
}

// 路由函数：从问答节点决定下一步
func (a *KBAgent) routeFromQA(ctx context.Context, state KBState) (string, error) {
	if state.Error != "" {
		return "error", nil // 有错误
	}
	return "finish_check", nil // 正常流程
}

// Generate 执行工作流，返回最终状态。
func (a *KBAgent) Generate(ctx context.Context, query string, filePath string) (KBState, error) {
	// 编译图
	compiled, err := a.graph.Compile(ctx)
	if err != nil {
		return KBState{}, fmt.Errorf("编译图失败: %w", err)
	}

	state := KBState{
		Query:    query,
		FilePath: filePath,
	}

	if filePath != "" {
		state.Mode = ModeUpdate
	} else {
		state.Mode = ModeQuery
	}

	// 执行图
	result, err := compiled.Invoke(ctx, state)
	if err != nil {
		return KBState{}, fmt.Errorf("执行图失败: %w", err)
	}

	return result, nil
}

// error node
func (a *KBAgent) ErrorNode(ctx context.Context, state KBState) (KBState, error) {
	logger.Error("kb_agent: 进入错误状态", "error", state.Error)

	newState := state
	newState.CurrentStep = "error"
	newState.Error = state.Error
	newState.RetryCount = state.RetryCount + 1
	if newState.RetryCount > a.maxRetries {
		newState.CurrentStep = "done"
	}
	// 错误节点不返回错误，让图继续执行到结束
	return newState, nil
}

// embedding node
func (a *KBAgent) EmbeddingNode(ctx context.Context, state KBState) (KBState, error) {
	logger.Info("kb_agent: 嵌入节点", "query", state.Query)

	newState := state
	newState.CurrentStep = "embedding"

	if state.Mode == ModeUpdate {
		if state.FilePath == "" {
			return newState, fmt.Errorf("kb_agent: 文件路径为空")
		}
		fragments, err := a.parser.LoadDocuments(state.FilePath)
		if err != nil {
			logger.Error("加载文件失败", "error", err)
			return newState, fmt.Errorf("加载文件失败: %w", err)
		}
		_, err = a.vectorStore.BatchUpsertAsync(ctx, fragments, 10, func(progress float64, processed, total int) {
			logger.Info("入库进度", "progress", progress, "processed", processed, "total", total)
		})
		if err != nil {
			logger.Error("批量入库失败", "error", err)
			return newState, fmt.Errorf("批量入库失败: %w", err)
		}
		// 上传模式完成后直接标记为完成，避免进入检索/问答
		newState.FinishedState = &llms.FinishedState{Finished: true}
	}
	return newState, nil
}

// 向量retriever
func (a *KBAgent) RetrieverNode(ctx context.Context, state KBState) (KBState, error) {
	logger.Info("kb_agent: 向量检索节点", "query", state.Query)

	newState := state
	newState.CurrentStep = "retriever"

	docs, err := a.vectorStore.Search(ctx, state.Query, 5)
	if err != nil {
		logger.Error("向量检索失败", "error", err)
		return newState, fmt.Errorf("向量检索失败: %w", err)
	}
	// 处理成字符串
	for _, doc := range docs {
		newState.VectorDocs = append(newState.VectorDocs, doc.Content)
	}
	return newState, nil
}

// 问答节点
func (a *KBAgent) QAAnswerNode(ctx context.Context, state KBState) (KBState, error) {
	logger.Info("kb_agent: 问答节点", "query", state.Query)

	newState := state
	newState.CurrentStep = "qa"

	contextDocs := make([]llms.ContextDoc, len(state.VectorDocs))
	for i, doc := range state.VectorDocs {
		contextDocs[i] = llms.ContextDoc{
			PageContent: doc,
		}
	}
	// 判断DocumentFragments 是否为空，空使用向量
	if len(state.DocumentFragments) == 0 {
		contextDocs = make([]llms.ContextDoc, len(state.VectorDocs))
		for i, doc := range state.VectorDocs {
			contextDocs[i] = llms.ContextDoc{
				PageContent: doc,
				Metadata: map[string]interface{}{
					"source": "向量检索",
				},
			}
		}
	} else {
		contextDocs = make([]llms.ContextDoc, len(state.DocumentFragments))
		for i, fragment := range state.DocumentFragments {
			contextDocs[i] = llms.ContextDoc{
				PageContent: fragment.Content,
				Metadata: map[string]interface{}{
					"source":      fragment.FileName,
					"start_line":  fragment.StartLine,
					"end_line":    fragment.EndLine,
					"description": fragment.Description,
				},
			}
		}
	}

	// 调用 LLM 生成答案
	if len(contextDocs) > 0 {
		answerMsg, err := a.qaLLM.Generate(ctx, state.Query, contextDocs)
		if err != nil {
			logger.Error("生成答案失败", "error", err)
			return newState, fmt.Errorf("生成答案失败: %w", err)
		}
		newState.QAAnswer = answerMsg.Content
		logger.Info("生成答案成功", "answer_length", len(answerMsg.Content))
	} else {
		logger.Warn("没有上下文文档，无法生成答案")
		newState.QAAnswer = "抱歉，没有找到相关信息来回答您的问题。"
	}

	return newState, nil
}

// 检查完成状态节点
func (a *KBAgent) CheckFinishedNode(ctx context.Context, state KBState) (KBState, error) {
	logger.Info("kb_agent: 检查完成状态节点", "query", state.Query)

	newState := state
	newState.CurrentStep = "finish_check"

	finished, err := a.finishedLLM.Generate(ctx, state.Query, state.QAAnswer)
	if err != nil {
		logger.Error("检查完成状态失败", "error", err)
		// 设置错误状态，让图路由到错误节点
		newState.Error = fmt.Sprintf("检查完成状态失败: %v", err)
		return newState, nil
	}

	newState.FinishedState = finished

	if finished.Finished {
		logger.Info("任务完成，准备结束")
		newState.CurrentStep = "done"
	} else {
		logger.Info("任务未完成，继续本地检索")
		newState.CurrentStep = "reader"
	}

	return newState, nil
}

// 本地文件检索
func (a *KBAgent) ReaderAgentNode(ctx context.Context, state KBState) (KBState, error) {
	logger.Info("kb_agent: 本地文件检索节点", "query", state.Query)

	newState := state
	newState.CurrentStep = "reader"

	// 检查重试次数
	if state.RetryCount >= a.maxRetries {
		logger.Warn("达到最大重试次数，结束检索")
		newState.CurrentStep = "done"
		return newState, nil
	}

	_, err := a.readerAgent.Generate(ctx, state.Query)
	if err != nil {
		logger.Error("本地检索失败", "error", err)
		newState.Error = fmt.Sprintf("本地检索失败: %v", err)
		newState.RetryCount++
		return newState, nil
	}

	newState.DocumentFragments = a.readerAgent.StoreTool.Fragments

	// 检查是否找到了有用的片段
	if len(newState.DocumentFragments) == 0 {
		logger.Warn("未找到相关片段，增加重试次数")
		newState.RetryCount++
		newState.CurrentStep = "retrieve" // 回到向量检索
	} else {
		logger.Info("找到片段，准备生成最终回答", "fragments_count", len(newState.DocumentFragments))
		newState.CurrentStep = "qa" // 重新生成回答
	}

	return newState, nil
}

func (a *KBAgent) GetCurrentStep(state KBState) string {
	return state.CurrentStep
}

func (a *KBAgent) IsFinished(state KBState) bool {
	return state.CurrentStep == "done"
}

func (a *KBAgent) GetRetryCount(state KBState) int {
	return state.RetryCount
}
