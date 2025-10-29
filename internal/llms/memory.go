package llms

import (
	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/cloudwego/eino/schema"
)

// ConversationMemory Eino 建议的历史对话管理器
// 这是一个简单而有效的历史消息管理工具，符合 Eino 框架的设计理念
type ConversationMemory struct {
	history []*schema.Message
	maxSize int
}

// NewConversationMemory 创建新的对话内存管理器
func NewConversationMemory(maxSize int) *ConversationMemory {
	return &ConversationMemory{
		history: make([]*schema.Message, 0),
		maxSize: maxSize,
	}
}

// NewConversationMemoryFromConfig 从配置创建对话内存管理器
func NewConversationMemoryFromConfig() *ConversationMemory {
	cfg := config.App
	maxSize := cfg.MemoryWindowSize

	// 如果配置中没有设置，使用默认值
	if maxSize <= 0 {
		maxSize = 20 // 默认保存20条消息
		logger.Warn("使用默认内存窗口大小", "default_size", maxSize)
	}

	logger.Info("创建对话内存管理器", "max_size", maxSize)
	return &ConversationMemory{
		history: make([]*schema.Message, 0),
		maxSize: maxSize,
	}
}

// AddMessage 添加消息到历史
func (cm *ConversationMemory) AddMessage(msg *schema.Message) {
	cm.history = append(cm.history, msg)

	// 如果超过最大长度，移除最旧的消息
	if len(cm.history) > cm.maxSize {
		cm.history = cm.history[1:]
	}
}

// AddUserMessage 添加用户消息
func (cm *ConversationMemory) AddUserMessage(content string) {
	cm.AddMessage(&schema.Message{
		Role:    schema.User,
		Content: content,
	})
}

// AddAssistantMessage 添加助手消息
func (cm *ConversationMemory) AddAssistantMessage(content string) {
	cm.AddMessage(&schema.Message{
		Role:    schema.Assistant,
		Content: content,
	})
}

// AddSystemMessage 添加系统消息
func (cm *ConversationMemory) AddSystemMessage(content string) {
	cm.AddMessage(&schema.Message{
		Role:    schema.System,
		Content: content,
	})
}

// AddInteraction 添加一轮对话（用户输入 + 助手回复）
func (cm *ConversationMemory) AddInteraction(userInput, assistantOutput string) {
	cm.AddUserMessage(userInput)
	cm.AddAssistantMessage(assistantOutput)
}

// GetHistory 获取历史消息
func (cm *ConversationMemory) GetHistory() []*schema.Message {
	return cm.history
}

// GetLastN 获取最后N条消息
func (cm *ConversationMemory) GetLastN(n int) []*schema.Message {
	if n >= len(cm.history) {
		return cm.history
	}
	return cm.history[len(cm.history)-n:]
}

// Clear 清空历史
func (cm *ConversationMemory) Clear() {
	cm.history = make([]*schema.Message, 0)
}

// Size 获取当前历史消息数量
func (cm *ConversationMemory) Size() int {
	return len(cm.history)
}

// IsEmpty 检查历史是否为空
func (cm *ConversationMemory) IsEmpty() bool {
	return len(cm.history) == 0
}

// GetMaxSize 获取最大保存条数
func (cm *ConversationMemory) GetMaxSize() int {
	return cm.maxSize
}

// SetMaxSize 设置最大保存条数
func (cm *ConversationMemory) SetMaxSize(maxSize int) {
	cm.maxSize = maxSize

	// 如果当前历史超过新的最大条数，删除最旧的消息
	for len(cm.history) > cm.maxSize {
		cm.history = cm.history[1:]
	}
}

// GetConfigInfo 获取配置信息
func (cm *ConversationMemory) GetConfigInfo() map[string]interface{} {
	return map[string]interface{}{
		"max_size":  cm.maxSize,
		"current":   len(cm.history),
		"remaining": cm.maxSize - len(cm.history),
		"is_full":   len(cm.history) >= cm.maxSize,
	}
}
