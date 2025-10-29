package agent

import (
	"context"

	"github.com/cloudwego/eino/compose"
)

// KBAgent 基于 Eino Chain/Graph 的知识库问答编排（状态机版）
// - 通过数据流动 + 条件分支实现状态机，无需全局状态管理
// - 状态信息携带在数据流中，通过分支节点控制流程
type KBAgent struct {
	chain *compose.Chain[map[string]any, map[string]any]
}

// FlowData 数据流中携带的状态信息
type FlowData struct {
	// 业务数据
	Query             string
	Mode              string
	FilePath          string
	VectorDocs        []string
	DocumentFragments []string
	QAAnswer          string

	// 状态机状态
	CurrentStep string // "init" | "process_file" | "retrieve" | "generate" | "check" | "read_local" | "refine" | "done"
	NeedMore    bool
	RetryCount  int
	MaxRetries  int

	// 结构化输出
	FinishedState     map[string]any
	RefineState       map[string]any
	RefineSuggestions string

	// 错误处理
	Error string
}

// NewKBAgent 构建状态机驱动的 Chain
// 通过数据流动 + 条件分支实现状态转换，无需全局状态管理
func NewKBAgent() *KBAgent {
	c := compose.NewChain[map[string]any, map[string]any]()

	// 1) 初始化状态机
	c.AppendLambda(compose.InvokableLambda(func(ctx context.Context, in map[string]any) (map[string]any, error) {
		// 初始化状态
		in["current_step"] = "init"
		in["need_more"] = false
		in["retry_count"] = 0
		in["max_retries"] = 3

		// 设置默认模式
		if _, ok := in["mode"]; !ok {
			in["mode"] = "query"
		}

		return in, nil
	}))

	// 2) 状态机主循环 - 根据当前步骤决定下一步
	mainLoop := compose.NewChainBranch(func(ctx context.Context, in map[string]any) (string, error) {
		step, _ := in["current_step"].(string)
		error, _ := in["error"].(string)

		// 错误处理
		if error != "" {
			return "error", nil
		}

		// 状态转换逻辑
		switch step {
		case "init":
			if mode, _ := in["mode"].(string); mode == "upload" {
				return "process_file", nil
			}
			return "retrieve", nil
		case "process_file":
			return "retrieve", nil
		case "retrieve":
			return "generate", nil
		case "generate":
			return "check", nil
		case "check":
			finished, _ := in["finished_state"].(map[string]any)
			if fin, _ := finished["finished"].(bool); fin {
				return "done", nil
			}
			return "read_local", nil
		case "read_local":
			return "refine", nil
		case "refine":
			refine, _ := in["refine_state"].(map[string]any)
			if enough, _ := refine["enough"].(bool); enough {
				return "generate", nil // 回到生成
			}
			retryCount, _ := in["retry_count"].(int)
			maxRetries, _ := in["max_retries"].(int)
			if retryCount >= maxRetries {
				return "done", nil
			}
			return "read_local", nil // 继续读取
		case "done":
			return "done", nil
		default:
			return "error", nil
		}
	})

	// 3) 各状态节点实现
	mainLoop.AddLambda("process_file", compose.InvokableLambda(func(ctx context.Context, in map[string]any) (map[string]any, error) {
		in["current_step"] = "process_file"
		// TODO: 文件处理逻辑
		// - 使用 ducument.FileParser + TextProcessor 切分
		// - 使用 MilvusStore.Upsert 写入向量库
		in["file_processed"] = true
		return in, nil
	}))

	mainLoop.AddLambda("retrieve", compose.InvokableLambda(func(ctx context.Context, in map[string]any) (map[string]any, error) {
		in["current_step"] = "retrieve"
		// TODO: 向量检索逻辑
		// - 使用 MilvusStore.Search 检索
		in["vector_docs"] = []string{"检索到的文档片段"}
		return in, nil
	}))

	mainLoop.AddLambda("generate", compose.InvokableLambda(func(ctx context.Context, in map[string]any) (map[string]any, error) {
		in["current_step"] = "generate"
		// TODO: 答案生成逻辑
		// - 使用 QALLM 生成答案
		in["qa_answer"] = "基于检索上下文的回答"
		return in, nil
	}))

	mainLoop.AddLambda("check", compose.InvokableLambda(func(ctx context.Context, in map[string]any) (map[string]any, error) {
		in["current_step"] = "check"
		// TODO: 完成检查逻辑
		// - 使用 FinishedLLM 判断是否完成
		in["finished_state"] = map[string]any{
			"finished": false,
			"reason":   "需要更多上下文",
		}
		return in, nil
	}))

	mainLoop.AddLambda("read_local", compose.InvokableLambda(func(ctx context.Context, in map[string]any) (map[string]any, error) {
		in["current_step"] = "read_local"
		// TODO: 本地文档阅读逻辑
		// - 使用 ReaderLLM 搜索本地文档
		in["document_fragments"] = []string{"本地文档片段"}
		return in, nil
	}))

	mainLoop.AddLambda("refine", compose.InvokableLambda(func(ctx context.Context, in map[string]any) (map[string]any, error) {
		in["current_step"] = "refine"
		// TODO: 材料验证逻辑
		// - 使用 RefineLLM 验证材料是否足够
		in["refine_state"] = map[string]any{
			"enough":      false,
			"reason":      "需要更具体的片段",
			"suggestions": "关键词A, 关键词B",
		}
		in["refine_suggestions"] = "关键词A, 关键词B"

		// 增加重试计数
		retryCount, _ := in["retry_count"].(int)
		in["retry_count"] = retryCount + 1

		return in, nil
	}))

	mainLoop.AddLambda("done", compose.InvokableLambda(func(ctx context.Context, in map[string]any) (map[string]any, error) {
		in["current_step"] = "done"
		// 最终输出处理
		return in, nil
	}))

	mainLoop.AddLambda("error", compose.InvokableLambda(func(ctx context.Context, in map[string]any) (map[string]any, error) {
		in["current_step"] = "error"
		// 错误处理
		return in, nil
	}))

	c.AppendBranch(mainLoop)

	return &KBAgent{chain: c}
}

// Generate 运行当前编排
// 输入：{"query": string, "mode": "upload"|"query", "file_path": string}
// 输出：整包状态（含 qa_answer/finished_state/refine_state 等）
func (a *KBAgent) Generate(ctx context.Context, input map[string]any) (map[string]any, error) {
	r, err := a.chain.Compile(ctx)
	if err != nil {
		return nil, err
	}
	return r.Invoke(ctx, input)
}

// GetCurrentStep 获取当前状态机步骤（用于调试）
func (a *KBAgent) GetCurrentStep(data map[string]any) string {
	if step, ok := data["current_step"].(string); ok {
		return step
	}
	return "unknown"
}

// IsFinished 检查状态机是否完成
func (a *KBAgent) IsFinished(data map[string]any) bool {
	step, _ := data["current_step"].(string)
	return step == "done" || step == "error"
}

// GetRetryCount 获取重试次数
func (a *KBAgent) GetRetryCount(data map[string]any) int {
	if count, ok := data["retry_count"].(int); ok {
		return count
	}
	return 0
}
