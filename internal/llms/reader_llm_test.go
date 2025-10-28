package llms

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

// 测试命令：go test -v -run TestReaderLLM ./internal/llms/
func TestReaderLLM(t *testing.T) {
	// 加载配置
	err := godotenv.Load("../../.env")
	if err != nil {
		t.Logf("加载 .env 文件失败: %v", err)
		t.Skip("跳过集成测试：无法加载环境变量")
	}

	_, err = config.Load()
	if err != nil {
		t.Logf("配置加载失败: %v", err)
		t.Skip("跳过集成测试：配置加载失败")
	}

	// 设置上传路径
	originalPath := config.App.UploadTempPath
	projectRoot, _ := os.Getwd()
	projectRoot = filepath.Join(projectRoot, "..", "..")
	uploadPath := filepath.Join(projectRoot, "upload")
	config.App.UploadTempPath = uploadPath
	t.Logf("设置上传路径为: %s", uploadPath)
	defer func() {
		config.App.UploadTempPath = originalPath
	}()

	readerLLM := NewReaderLLM()
	ctx := context.Background()

	// 清空记忆
	readerLLM.ClearMemory()
	t.Log("已清空初始记忆")

	// 核心问题
	query := "韩立是如何进入七玄门的？记名弟子初次考验包含哪些关键路段与环节？"
	t.Logf("核心问题: %s", query)

	// 循环5次对话
	for i := 1; i <= 5; i++ {
		t.Logf("=== 第 %d 次对话 ===", i)

		result, err := readerLLM.Generate(ctx, query, "")
		if err != nil {
			t.Logf("第%d次Generate失败: %v", i, err)
		} else {
			t.Logf("第%d次Generate成功，获取到 %d 个片段", i, len(result.Fragments))

			// 显示片段详情
			for j, fragment := range result.Fragments {
				t.Logf("  片段 %d: %s (第%d-%d行)", j+1, fragment.FilePath, fragment.StartLine, fragment.EndLine)
				if len(fragment.Content) > 0 {
					content := fragment.Content
					if len(content) > 100 {
						content = content[:100] + "..."
					}
					t.Logf("    内容: %s", content)
				} else {
					t.Logf("    内容: (空)")
				}
			}
		}

		// 显示当前记忆状态
		memory := readerLLM.Memory.GetHistory()
		t.Logf("当前记忆中有 %d 条记录", len(memory))

		// 添加延迟，让测试更慢一些
		time.Sleep(1 * time.Second)
	}

	// 显示最终完整记忆
	t.Log("=== 最终完整记忆内容 ===")
	finalMemory := readerLLM.Memory.GetHistory()
	t.Logf("记忆中共有 %d 条记录:", len(finalMemory))

	for i, msg := range finalMemory {
		t.Logf("记录 %d:", i+1)
		t.Logf("  类型: %s", getMessageType(msg))
		t.Logf("  内容: %s", getMessageContent(msg))
		t.Logf("  ---")
	}

	if len(finalMemory) > 0 {
		t.Logf("✅ 记忆功能正常，共保存了 %d 条对话记录", len(finalMemory))
	} else {
		t.Log("❌ 记忆功能异常，没有保存任何对话记录")
	}
}

// 辅助函数：获取消息类型
func getMessageType(msg interface{}) string {
	switch v := msg.(type) {
	case *schema.Message:
		switch v.Role {
		case schema.User:
			return "User"
		case schema.Assistant:
			return "Assistant"
		case schema.System:
			return "System"
		default:
			return "Unknown"
		}
	default:
		return "Unknown"
	}
}

// 辅助函数：获取消息内容
func getMessageContent(msg interface{}) string {
	switch v := msg.(type) {
	case *schema.Message:
		if v.Content != "" {
			return v.Content
		}
		if len(v.ToolCalls) > 0 {
			toolInfo := "工具调用: "
			for i, tool := range v.ToolCalls {
				if i > 0 {
					toolInfo += ", "
				}
				toolInfo += tool.Function.Name
			}
			return toolInfo
		}
		return "空内容"
	default:
		return "无法解析的消息类型"
	}
}
