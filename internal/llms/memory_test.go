package llms

import (
	"testing"
)

// 测试命令：go test -v -run TestConversationMemory ./internal/llms/
func TestConversationMemory(t *testing.T) {
	// 创建内存管理器，最大保存5条消息
	memory := NewConversationMemory(5)

	// 模拟完整的对话场景
	t.Log("=== 测试对话内存管理 ===")

	// 1. 测试初始状态
	t.Logf("初始状态 - 大小: %d, 是否为空: %v", memory.Size(), memory.IsEmpty())
	if memory.Size() != 0 {
		t.Error("初始大小应该为0")
	}

	// 2. 模拟多轮对话
	conversations := []struct {
		user      string
		assistant string
	}{
		{"你好，我是小明", "你好小明！很高兴认识你。"},
		{"你能帮我解释一下人工智能吗？", "当然可以！人工智能是计算机科学的一个分支，致力于创建能够执行通常需要人类智能的任务的系统。"},
		{"那机器学习又是什么？", "机器学习是人工智能的一个重要分支，通过算法让计算机从数据中学习模式，而无需明确编程。"},
		{"深度学习呢？", "深度学习是机器学习的一个子领域，使用多层神经网络进行学习。在图像识别、自然语言处理等领域取得了突破性进展。"},
		{"谢谢你的解释！", "不客气！如果你还有其他问题，随时可以问我。"},
		{"我想了解更多关于神经网络的知识", "神经网络是深度学习的基础，模拟人脑神经元的工作方式。包括前馈神经网络、卷积神经网络、循环神经网络等类型。"},
	}

	// 添加对话
	for i, conv := range conversations {
		t.Logf("第%d轮对话:", i+1)
		t.Logf("  用户: %s", conv.user)
		t.Logf("  助手: %s", conv.assistant)

		memory.AddInteraction(conv.user, conv.assistant)

		t.Logf("  当前内存大小: %d/%d", memory.Size(), memory.GetMaxSize())
	}

	// 3. 测试历史记录
	history := memory.GetHistory()
	t.Logf("完整历史记录 (%d条):", len(history))
	for i, msg := range history {
		t.Logf("  %d. [%s] %s", i+1, msg.Role, msg.Content)
	}

	// 4. 测试获取最后N条消息
	last3 := memory.GetLastN(3)
	t.Logf("最后3条消息:")
	for i, msg := range last3 {
		t.Logf("  %d. [%s] %s", i+1, msg.Role, msg.Content)
	}

	// 5. 测试配置信息
	info := memory.GetConfigInfo()
	t.Logf("配置信息: %+v", info)

	// 6. 测试清空功能
	t.Log("=== 测试清空功能 ===")
	memory.Clear()
	t.Logf("清空后大小: %d, 是否为空: %v", memory.Size(), memory.IsEmpty())

	if memory.Size() != 0 {
		t.Error("清空后大小应该为0")
	}

	// 7. 测试从配置创建
	t.Log("=== 测试从配置创建 ===")
	configMemory := NewConversationMemoryFromConfig()
	t.Logf("配置内存管理器 - 最大大小: %d", configMemory.GetMaxSize())

	if configMemory == nil {
		t.Error("配置内存管理器不应该为nil")
	}
}
