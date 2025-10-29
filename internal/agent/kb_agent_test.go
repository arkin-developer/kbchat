package agent

import (
	"context"
	"testing"

	"github.com/arkin-developer/kbchat/internal/config"
)

// 测试命令：go test -v -run TestKBAgent ./internal/agent/
func TestKBAgent(t *testing.T) {
	// 加载配置
	_, err := config.Load()
	if err != nil {
		t.Skipf("跳过测试，需要设置环境变量: %v", err)
		return
	}

	// 创建 KBAgent
	agent := NewKBAgent()
	if agent == nil {
		t.Fatal("创建 KBAgent 失败")
	}

	// 执行查询模式
	ctx := context.Background()
	query := "韩立是如何进入七玄门的？记名弟子初次考验包含哪些关键路段与环节？"
	result, err := agent.Generate(ctx, query, "")
	if err != nil {
		t.Fatalf("执行 KBAgent 失败: %v", err)
	}

	// 验证结果
	t.Logf("最终状态: %+v", result)
	t.Logf("当前步骤: %s", result.CurrentStep)
	t.Logf("查询: %s", result.Query)
	t.Logf("模式: %s", result.Mode)
	t.Logf("错误信息: %s", result.Error)
	t.Logf("向量文档数量: %d", len(result.VectorDocs))
	t.Logf("文档片段数量: %d", len(result.DocumentFragments))
	t.Logf("重试次数: %d", result.RetryCount)

	// 基本验证
	if result.CurrentStep == "" {
		t.Error("最终状态步骤不能为空")
	}

	if result.Query != query {
		t.Errorf("期望查询为 %s，实际为 %s", query, result.Query)
	}

	if result.Mode != ModeQuery {
		t.Errorf("期望模式为 %s，实际为 %s", ModeQuery, result.Mode)
	}

	if result.Error != "" {
		t.Logf("警告: 执行过程中出现错误: %s", result.Error)
	}
}

// 测试命令：go test -v -run TestKBAgentBasic ./internal/agent/
func TestKBAgentBasic(t *testing.T) {
	// 加载配置
	_, err := config.Load()
	if err != nil {
		t.Skipf("跳过测试，需要设置环境变量: %v", err)
		return
	}

	agent := NewKBAgent()

	// 测试查询模式
	ctx := context.Background()
	query := "测试查询"
	result, err := agent.Generate(ctx, query, "")
	if err != nil {
		t.Errorf("执行失败: %v", err)
		return
	}

	// 验证基本状态
	if result.CurrentStep != "done" && result.CurrentStep != "error" {
		t.Errorf("期望最终状态为 done 或 error，实际为: %s", result.CurrentStep)
	}

	t.Logf("查询: %s", result.Query)
	t.Logf("模式: %s", result.Mode)
	t.Logf("最终步骤: %s", result.CurrentStep)
	t.Logf("向量文档数量: %d", len(result.VectorDocs))
	t.Logf("文档片段数量: %d", len(result.DocumentFragments))
	t.Logf("重试次数: %d", result.RetryCount)
	t.Logf("错误: %s", result.Error)
}
