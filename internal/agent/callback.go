package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/schema"
)

type AgentCallback struct {
	callbacks.HandlerBuilder
	verbose bool
}

// NewAgentCallback 创建新的回调处理器
func NewAgentCallback(verbose bool) *AgentCallback {
	return &AgentCallback{
		verbose: verbose,
	}
}

func (cb *AgentCallback) OnStart(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
	switch cb.NodeKind(info) {
	case "tools":
		cb.printToolsSelect(input)
	case "tool":
		cb.printToolExecution(info, input)
	}
	return ctx
}

func (cb *AgentCallback) OnEnd(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
	switch cb.NodeKind(info) {
	case "chat_model":
		cb.printChatModelThink(output)
	case "tool":
		cb.printToolResult(output)
	}
	return ctx
}

func (cb *AgentCallback) OnError(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
	// 在这里添加你的 OnError 逻辑
	return ctx
}

func (cb *AgentCallback) OnEndWithStreamOutput(ctx context.Context, info *callbacks.RunInfo,
	output *schema.StreamReader[callbacks.CallbackOutput]) context.Context {
	// 在这里添加你的 OnEndWithStreamOutput 逻辑
	return ctx
}

func (cb *AgentCallback) OnStartWithStreamInput(ctx context.Context, info *callbacks.RunInfo,
	input *schema.StreamReader[callbacks.CallbackInput]) context.Context {
	// 在这里添加你的 OnStartWithStreamInput 逻辑
	return ctx
}

// IsChatModel 判断是否为 ChatModel 节点
func (cb *AgentCallback) IsChatModel(info *callbacks.RunInfo) bool {
	return info != nil && info.Name == "ChatModel"
}

// IsToolsAggregator 判断是否为 Tools 聚合节点
func (cb *AgentCallback) IsToolsAggregator(info *callbacks.RunInfo) bool {
	return info != nil && info.Name == "Tools"
}

// IsTool 判断是否为具体的 tool 节点（如 list_files_tool / search_keyword_tool 等）
func (cb *AgentCallback) IsTool(info *callbacks.RunInfo) bool {
	if info == nil {
		return false
	}
	// 约定：具体工具节点名称包含 "tool" 字样
	return strings.Contains(info.Name, "tool") && !cb.IsToolsAggregator(info)
}

// NodeKind 返回节点类型："chat_model" | "tools" | "tool" | "other"
func (cb *AgentCallback) NodeKind(info *callbacks.RunInfo) string {
	switch {
	case cb.IsChatModel(info):
		return "chat_model"
	case cb.IsToolsAggregator(info):
		return "tools"
	case cb.IsTool(info):
		return "tool"
	default:
		return "other"
	}
}

// printChatModelThink 打印 ChatModel 的思考内容
func (cb *AgentCallback) printChatModelThink(output callbacks.CallbackOutput) {
	// 兼容多种输出形态
	switch v := output.(type) {
	case []*schema.Message:
		for i := len(v) - 1; i >= 0; i-- {
			if v[i].Role == schema.Assistant && v[i].Content != "" {
				cb.printThinkLines(v[i].Content)
				return
			}
		}
	case *schema.Message:
		if v.Role == schema.Assistant && v.Content != "" {
			cb.printThinkLines(v.Content)
			return
		}
	default:
		// 尝试通过反射获取 Message 字段（兼容 *model.CallbackOutput）
		rv := reflect.ValueOf(output)
		if rv.Kind() == reflect.Ptr {
			rv = rv.Elem()
		}
		mf := rv.FieldByName("Message")
		if mf.IsValid() && mf.CanInterface() {
			if msg, ok := mf.Interface().(*schema.Message); ok && msg != nil && msg.Role == schema.Assistant {
				cb.printThinkLines(msg.Content)
				return
			}
		}
	}
}

func (cb *AgentCallback) printThinkLines(content string) {
	if content == "" {
		return
	}
	// 优先提取以 Thought/思考 开头的行，否则直接整段打印
	printed := false
	for _, line := range strings.Split(content, "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "Thought:") {
			fmt.Printf("> think: %s\n", strings.TrimSpace(strings.TrimPrefix(s, "Thought:")))
			printed = true
		} else if strings.HasPrefix(s, "思考：") || strings.HasPrefix(s, "思考:") {
			s2 := strings.TrimPrefix(s, "思考：")
			s2 = strings.TrimPrefix(s2, "思考:")
			fmt.Printf("> think: %s\n", strings.TrimSpace(s2))
			printed = true
		}
	}
	if !printed {
		fmt.Printf("> think: %s\n", strings.TrimSpace(content))
	}
}

// printToolsSelect 打印工具选择（Tools 聚合节点）
func (cb *AgentCallback) printToolsSelect(input callbacks.CallbackInput) {
	if msgs, ok := input.([]*schema.Message); ok {
		// 查找包含 ToolCalls 的 assistant 消息
		for i := len(msgs) - 1; i >= 0; i-- {
			m := msgs[i]
			if m.Role == schema.Assistant && len(m.ToolCalls) > 0 {
				for _, tc := range m.ToolCalls {
					args := strings.TrimSpace(tc.Function.Arguments)
					if json.Valid([]byte(args)) {
						// 压缩成一行
						var tmp map[string]any
						if err := json.Unmarshal([]byte(args), &tmp); err == nil {
							b, _ := json.Marshal(tmp)
							args = string(b)
						}
					}
					fmt.Printf("> tools select: %s, %s\n", tc.Function.Name, args)
				}
				return
			}
		}
	}
}

// printToolExecution 打印具体工具执行
func (cb *AgentCallback) printToolExecution(info *callbacks.RunInfo, input callbacks.CallbackInput) {
	name := info.Name
	args := ""
	if msgs, ok := input.([]*schema.Message); ok {
		for i := len(msgs) - 1; i >= 0; i-- {
			m := msgs[i]
			if len(m.ToolCalls) > 0 {
				// 匹配同名工具
				for _, tc := range m.ToolCalls {
					if strings.EqualFold(tc.Function.Name, name) || strings.Contains(strings.ToLower(name), strings.ToLower(tc.Function.Name)) {
						args = strings.TrimSpace(tc.Function.Arguments)
						break
					}
				}
				break
			}
		}
	} else {
		// 兜底：如果输入已是参数字符串
		if s, ok := input.(string); ok {
			args = s
		}
	}
	if args == "" {
		fmt.Printf("> tool execution: %s\n", name)
		return
	}
	// 压缩 JSON 参数到一行
	if json.Valid([]byte(args)) {
		var tmp map[string]any
		if err := json.Unmarshal([]byte(args), &tmp); err == nil {
			b, _ := json.Marshal(tmp)
			args = string(b)
		}
	}
	fmt.Printf("> tool execution: %s, %s\n", name, args)
}

// printToolResult 打印工具返回，限制 300 字
func (cb *AgentCallback) printToolResult(output callbacks.CallbackOutput) {
	content := ""
	switch v := output.(type) {
	case string:
		content = v
	case []byte:
		content = string(v)
	case map[string]any:
		b, _ := json.Marshal(v)
		content = string(b)
	case []*schema.Message:
		for _, m := range v {
			if m.Role == schema.Tool {
				content = m.Content
				break
			}
		}
	default:
		// 反射尝试提取 Message 或 Content 字段
		rv := reflect.ValueOf(output)
		if rv.IsValid() {
			if rv.Kind() == reflect.Ptr {
				rv = rv.Elem()
			}
			if rv.IsValid() && rv.Kind() == reflect.Struct {
				if f := rv.FieldByName("Message"); f.IsValid() && f.CanInterface() {
					if msg, ok := f.Interface().(*schema.Message); ok && msg != nil {
						content = msg.Content
					}
				}
				if content == "" {
					if f := rv.FieldByName("Content"); f.IsValid() && f.Kind() == reflect.String {
						content = f.String()
					}
				}
			}
		}
	}
	if len(content) > 300 {
		content = content[:300] + "..."
	}
	if strings.TrimSpace(content) != "" {
		fmt.Printf("> tool result: %s\n", content)
	}
}
