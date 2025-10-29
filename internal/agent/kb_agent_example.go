package agent

import (
	"context"
	"fmt"
)

// ExampleUsage 展示如何使用 Eino 状态机模式
func ExampleUsage() {
	ctx := context.Background()
	agent := NewKBAgent()

	// 示例1：查询模式
	fmt.Println("=== 查询模式示例 ===")
	queryInput := map[string]any{
		"query": "什么是机器学习？",
		"mode":  "query",
	}

	result, err := agent.Generate(ctx, queryInput)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}

	fmt.Printf("当前步骤: %s\n", agent.GetCurrentStep(result))
	fmt.Printf("是否完成: %t\n", agent.IsFinished(result))
	fmt.Printf("重试次数: %d\n", agent.GetRetryCount(result))
	fmt.Printf("答案: %s\n", result["qa_answer"])

	// 示例2：上传模式
	fmt.Println("\n=== 上传模式示例 ===")
	uploadInput := map[string]any{
		"query":     "文档中提到了什么？",
		"mode":      "upload",
		"file_path": "/path/to/document.pdf",
	}

	result2, err := agent.Generate(ctx, uploadInput)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}

	fmt.Printf("当前步骤: %s\n", agent.GetCurrentStep(result2))
	fmt.Printf("文件已处理: %t\n", result2["file_processed"])
	fmt.Printf("答案: %s\n", result2["qa_answer"])
}

// 状态机流程图：
/*
init -> process_file (if upload) -> retrieve -> generate -> check
  |                                                      |
  v                                                      v
query mode                                           done (if finished)
  |                                                      |
  v                                                      v
retrieve -> generate -> check -> read_local -> refine -> generate (if enough)
  |                                                      |
  v                                                      v
done (if max retries)                               read_local (if not enough)
*/
