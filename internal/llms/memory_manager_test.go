package llms

import (
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestNewConversationMemory(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		maxSize int
	}{
		{"正常大小", 10},
		{"零大小", 0},
		{"大尺寸", 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			memory := NewConversationMemory(tt.maxSize)

			if memory == nil {
				t.Fatal("NewConversationMemory returned nil")
			}

			if memory.maxSize != tt.maxSize {
				t.Errorf("Expected maxSize %d, got %d", tt.maxSize, memory.maxSize)
			}

			if memory.history == nil {
				t.Error("History should not be nil")
			}

			if len(memory.history) != 0 {
				t.Error("Initial history should be empty")
			}
		})
	}
}

func TestNewConversationMemoryFromConfig(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemoryFromConfig()

	if memory == nil {
		t.Fatal("NewConversationMemoryFromConfig returned nil")
	}

	if memory.maxSize <= 0 {
		t.Error("MaxSize should be greater than 0")
	}
}

func TestConversationMemory_AddMessage(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(3)

	// 添加消息
	msg1 := &schema.Message{Role: schema.User, Content: "Hello"}
	memory.AddMessage(msg1)

	if memory.Size() != 1 {
		t.Errorf("Expected size 1, got %d", memory.Size())
	}

	// 添加更多消息，测试自动删除
	msg2 := &schema.Message{Role: schema.Assistant, Content: "Hi"}
	msg3 := &schema.Message{Role: schema.User, Content: "How are you?"}
	msg4 := &schema.Message{Role: schema.Assistant, Content: "I'm fine"}

	memory.AddMessage(msg2)
	memory.AddMessage(msg3)
	memory.AddMessage(msg4)

	if memory.Size() != 3 {
		t.Errorf("Expected size 3, got %d", memory.Size())
	}

	// 检查最旧的消息是否被删除
	history := memory.GetHistory()
	if history[0].Content != "Hi" {
		t.Error("Oldest message should be removed")
	}
}

func TestConversationMemory_AddUserMessage(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(5)

	memory.AddUserMessage("Hello")

	if memory.Size() != 1 {
		t.Errorf("Expected size 1, got %d", memory.Size())
	}

	history := memory.GetHistory()
	if history[0].Role != schema.User {
		t.Error("Message role should be User")
	}

	if history[0].Content != "Hello" {
		t.Error("Message content should be 'Hello'")
	}
}

func TestConversationMemory_AddAssistantMessage(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(5)

	memory.AddAssistantMessage("Hello there!")

	if memory.Size() != 1 {
		t.Errorf("Expected size 1, got %d", memory.Size())
	}

	history := memory.GetHistory()
	if history[0].Role != schema.Assistant {
		t.Error("Message role should be Assistant")
	}

	if history[0].Content != "Hello there!" {
		t.Error("Message content should be 'Hello there!'")
	}
}

func TestConversationMemory_AddSystemMessage(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(5)

	memory.AddSystemMessage("You are a helpful assistant")

	if memory.Size() != 1 {
		t.Errorf("Expected size 1, got %d", memory.Size())
	}

	history := memory.GetHistory()
	if history[0].Role != schema.System {
		t.Error("Message role should be System")
	}

	if history[0].Content != "You are a helpful assistant" {
		t.Error("Message content should be 'You are a helpful assistant'")
	}
}

func TestConversationMemory_AddInteraction(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(10)

	memory.AddInteraction("Hello", "Hi there!")

	if memory.Size() != 2 {
		t.Errorf("Expected size 2, got %d", memory.Size())
	}

	history := memory.GetHistory()
	if history[0].Role != schema.User || history[0].Content != "Hello" {
		t.Error("First message should be user message 'Hello'")
	}

	if history[1].Role != schema.Assistant || history[1].Content != "Hi there!" {
		t.Error("Second message should be assistant message 'Hi there!'")
	}
}

func TestConversationMemory_GetHistory(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(5)

	// 空历史
	history := memory.GetHistory()
	if len(history) != 0 {
		t.Error("Empty memory should return empty history")
	}

	// 添加消息后
	memory.AddUserMessage("Test")
	history = memory.GetHistory()
	if len(history) != 1 {
		t.Error("History should contain 1 message")
	}
}

func TestConversationMemory_GetLastN(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(10)

	// 添加多条消息
	for i := 0; i < 5; i++ {
		memory.AddUserMessage("Message " + string(rune(i+'0')))
	}

	// 获取最后3条
	last3 := memory.GetLastN(3)
	if len(last3) != 3 {
		t.Errorf("Expected 3 messages, got %d", len(last3))
	}

	// 获取超过总数的
	last10 := memory.GetLastN(10)
	if len(last10) != 5 {
		t.Errorf("Expected 5 messages, got %d", len(last10))
	}
}

func TestConversationMemory_Clear(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(5)

	// 添加消息
	memory.AddUserMessage("Test")
	memory.AddAssistantMessage("Response")

	if memory.Size() != 2 {
		t.Error("Memory should have 2 messages")
	}

	// 清空
	memory.Clear()

	if memory.Size() != 0 {
		t.Error("Memory should be empty after clear")
	}

	if !memory.IsEmpty() {
		t.Error("Memory should be empty")
	}
}

func TestConversationMemory_Size(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(5)

	if memory.Size() != 0 {
		t.Error("Initial size should be 0")
	}

	memory.AddUserMessage("Test")
	if memory.Size() != 1 {
		t.Error("Size should be 1 after adding message")
	}
}

func TestConversationMemory_IsEmpty(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(5)

	if !memory.IsEmpty() {
		t.Error("New memory should be empty")
	}

	memory.AddUserMessage("Test")
	if memory.IsEmpty() {
		t.Error("Memory should not be empty after adding message")
	}
}

func TestConversationMemory_GetMaxSize(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(10)

	if memory.GetMaxSize() != 10 {
		t.Errorf("Expected max size 10, got %d", memory.GetMaxSize())
	}
}

func TestConversationMemory_SetMaxSize(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(10)

	// 添加一些消息
	for i := 0; i < 5; i++ {
		memory.AddUserMessage("Message " + string(rune(i+'0')))
	}

	// 设置更小的最大尺寸
	memory.SetMaxSize(3)

	if memory.GetMaxSize() != 3 {
		t.Errorf("Expected max size 3, got %d", memory.GetMaxSize())
	}

	if memory.Size() != 3 {
		t.Errorf("Expected size 3, got %d", memory.Size())
	}
}

func TestConversationMemory_GetConfigInfo(t *testing.T) {
	t.Parallel()

	memory := NewConversationMemory(5)

	info := memory.GetConfigInfo()

	if info["max_size"] != 5 {
		t.Error("Config info should contain correct max_size")
	}

	if info["current"] != 0 {
		t.Error("Config info should contain correct current size")
	}

	if info["remaining"] != 5 {
		t.Error("Config info should contain correct remaining")
	}

	if info["is_full"] != false {
		t.Error("Config info should indicate not full")
	}

	// 添加消息后测试
	memory.AddUserMessage("Test")
	info = memory.GetConfigInfo()

	if info["current"] != 1 {
		t.Error("Config info should reflect current size")
	}
}

// 示例函数
func ExampleConversationMemory() {
	// 创建内存管理器
	memory := NewConversationMemory(10)

	// 添加对话
	memory.AddInteraction("你好", "你好！有什么可以帮助你的吗？")
	memory.AddInteraction("什么是AI？", "AI是人工智能的缩写。")

	// 获取历史
	history := memory.GetHistory()
	_ = history

	// 获取最后2条消息
	last2 := memory.GetLastN(2)
	_ = last2
}

func ExampleNewConversationMemoryFromConfig() {
	// 从配置创建内存管理器
	memory := NewConversationMemoryFromConfig()

	// 添加消息
	memory.AddUserMessage("Hello")
	memory.AddAssistantMessage("Hi there!")

	// 查看配置信息
	info := memory.GetConfigInfo()
	_ = info
}
