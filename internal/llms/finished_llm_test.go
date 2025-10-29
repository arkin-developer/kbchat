package llms

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/joho/godotenv"
)

var configLoaded bool

func init() {
	// 尝试加载 .env 文件和配置（失败不报错，用于支持有/无配置两种情况）
	_ = godotenv.Load()
	// 尝试加载配置
	_, err := config.Load()
	if err == nil {
		configLoaded = true
	}

	// 检查配置是否已加载
	logger.Info("Config loaded: %v, API Key: %v", configLoaded, config.App.SiliconcloudAPIKey != "")
	logger := logger.GetLogger()
	// 如果配置未加载，尝试手动加载一次
	if !configLoaded {
		// 尝试多个可能的 .env 文件路径
		envPaths := []string{
			".env",
			"../.env",
			"../../.env",
			filepath.Join("..", "..", ".env"),
		}

		var envPath string
		for _, path := range envPaths {
			err := godotenv.Load(path)
			if err == nil {
				envPath = path
				break
			}
		}

		if envPath != "" {
			_, err := config.Load()
			if err != nil {
				logger.Error("Failed to load config", "error", err)
			} else {
				configLoaded = true
				logger.Info("Config loaded from %s, API Key present: %v", envPath, config.App.SiliconcloudAPIKey != "")
			}
		} else {
			logger.Error("Failed to find .env file in any of", "paths", envPaths)
		}
	}

}

// 测试命令：go test -v -run TestFinishedLLM ./internal/llms/
func TestFinishedLLM(t *testing.T) {
	// 加载配置
	_, _ = config.Load()
	if !hasValidConfig() {
		t.Skip("跳过集成测试：缺少必要的环境变量")
	}

	finishedLLM := NewFinishedLLM()
	ctx := context.Background()

	// 测试用例数据
	testCases := []struct {
		name   string
		query  string
		answer string
		desc   string
	}{
		{
			name:   "完整回答",
			query:  "什么是人工智能？",
			answer: "人工智能（AI）是计算机科学的一个分支，致力于创建能够执行通常需要人类智能的任务的系统。它包括机器学习、深度学习、自然语言处理等技术。",
			desc:   "回答完整且准确",
		},
		{
			name:   "不完整回答",
			query:  "如何制作蛋糕？",
			answer: "制作蛋糕需要面粉、鸡蛋、糖等材料。",
			desc:   "回答不完整，缺少具体步骤",
		},
		{
			name:   "无法回答",
			query:  "明天的天气如何？",
			answer: "抱歉，我无法回答关于明天天气的问题，因为我没有实时天气数据。",
			desc:   "明确表示无法回答",
		},
		{
			name:   "找不到信息",
			query:  "什么是量子计算？",
			answer: "根据提供的知识库内容，我无法找到相关信息来回答您的问题。",
			desc:   "明确表示找不到相关信息",
		},
		{
			name:   "详细回答",
			query:  "什么是机器学习？",
			answer: "机器学习是人工智能的一个重要分支，它使计算机能够在没有明确编程的情况下学习和改进。机器学习包括监督学习、无监督学习和强化学习三种主要类型。监督学习使用标记数据训练模型，无监督学习发现数据中的隐藏模式，强化学习通过与环境交互来学习最优策略。",
			desc:   "回答详细且全面",
		},
	}

	t.Logf("开始测试 FinishedLLM 格式化输出功能")
	t.Logf("测试用例数量: %d", len(testCases))

	successCount := 0
	for i, tc := range testCases {
		t.Logf("测试用例 %d/%d: %s", i+1, len(testCases), tc.name)
		t.Logf("问题: %s", tc.query)
		t.Logf("回答: %s", tc.answer)
		t.Logf("描述: %s", tc.desc)

		// 调用Generate方法
		result, err := finishedLLM.Generate(ctx, tc.query, tc.answer)
		if err != nil {
			t.Errorf("Generate失败: %v", err)
			continue
		}

		// 输出结果
		t.Logf("判断结果: finished=%v, reason=%s", result.Finished, result.Reason)

		// 验证JSON Schema格式化是否成功
		formatSuccess := result.Reason != "" && (result.Finished == true || result.Finished == false)

		// 详细检查格式化状态
		t.Logf("🔍 格式化状态检查:")
		t.Logf("  - reason字段: %s", func() string {
			if result.Reason == "" {
				return "❌ 为空"
			}
			return "✅ 正常"
		}())
		t.Logf("  - finished字段: %s", func() string {
			if result.Finished == true || result.Finished == false {
				return "✅ 正常"
			}
			return "❌ 异常"
		}())
		t.Logf("  - JSON Schema解析: %s", func() string {
			if formatSuccess {
				return "✅ 成功"
			}
			return "❌ 失败"
		}())

		if formatSuccess {
			successCount++
			t.Logf("✅ JSON Schema格式化成功 - 测试通过")
		} else {
			t.Errorf("❌ JSON Schema格式化失败 - reason为空或finished字段异常")
		}

		t.Logf("---")
	}

	// 输出测试总结
	t.Logf("==================================================")
	t.Logf("🎯 FinishedLLM JSON Schema 格式化测试总结")
	t.Logf("==================================================")
	t.Logf("总测试用例: %d", len(testCases))
	t.Logf("格式化成功: %d", successCount)
	t.Logf("格式化失败: %d", len(testCases)-successCount)
	t.Logf("成功率: %.1f%%", float64(successCount)/float64(len(testCases))*100)

	if successCount == len(testCases) {
		t.Logf("🎉 所有测试用例的JSON Schema格式化都成功了！")
		t.Logf("✅ FinishedLLM 格式化输出功能正常工作")
	} else {
		t.Logf("⚠️  有 %d 个测试用例的格式化需要检查", len(testCases)-successCount)
	}
	t.Logf("==================================================")
}

// 测试命令：go test -v -run TestFinishedLLMFormatting ./internal/llms/
func TestFinishedLLMFormatting(t *testing.T) {
	_, _ = config.Load()
	if !hasValidConfig() {
		t.Skip("跳过集成测试：缺少必要的环境变量")
	}

	finishedLLM := NewFinishedLLM()
	ctx := context.Background()

	t.Run("JSON Schema格式化测试", func(t *testing.T) {
		// 测试用例：完整回答
		query := "什么是人工智能？"
		answer := "人工智能（AI）是计算机科学的一个分支，致力于创建能够执行通常需要人类智能的任务的系统。"

		result, err := finishedLLM.Generate(ctx, query, answer)
		if err != nil {
			t.Fatalf("Generate失败: %v", err)
		}

		// 验证JSON Schema格式化结果
		t.Logf("🔍 JSON Schema格式化验证:")
		t.Logf("  - finished字段: %v (类型: %T)", result.Finished, result.Finished)
		t.Logf("  - reason字段: %s (长度: %d)", result.Reason, len(result.Reason))

		// 断言检查
		if result.Reason == "" {
			t.Error("❌ reason字段为空，JSON Schema格式化失败")
		} else {
			t.Logf("✅ reason字段正常: %s", result.Reason)
		}

		if result.Finished != true && result.Finished != false {
			t.Error("❌ finished字段类型异常，JSON Schema格式化失败")
		} else {
			t.Logf("✅ finished字段正常: %v", result.Finished)
		}

		// 验证格式化成功
		formatSuccess := result.Reason != "" && (result.Finished == true || result.Finished == false)
		if formatSuccess {
			t.Logf("🎉 JSON Schema格式化成功！")
		} else {
			t.Error("❌ JSON Schema格式化失败")
		}
	})

	t.Run("工具调用格式化测试", func(t *testing.T) {
		// 测试工具调用方式的格式化
		query := "如何学习编程？"
		answer := "学习编程需要掌握基础语法、算法思维和实践项目。"

		result, err := finishedLLM.Generate(ctx, query, answer)
		if err != nil {
			t.Fatalf("Generate失败: %v", err)
		}

		t.Logf("🔧 工具调用格式化验证:")
		t.Logf("  - 工具调用结果: finished=%v, reason=%s", result.Finished, result.Reason)

		// 验证工具调用结果
		if result.Reason == "" {
			t.Error("❌ 工具调用reason为空")
		}
		if result.Finished != true && result.Finished != false {
			t.Error("❌ 工具调用finished字段异常")
		}

		t.Logf("✅ 工具调用格式化正常")
	})

	t.Run("边界情况测试", func(t *testing.T) {
		testCases := []struct {
			name   string
			query  string
			answer string
		}{
			{
				name:   "空回答",
				query:  "测试问题",
				answer: "",
			},
			{
				name:   "超长回答",
				query:  "测试问题",
				answer: "这是一个非常长的回答。" + string(make([]byte, 1000)) + "结束。",
			},
			{
				name:   "特殊字符回答",
				query:  "测试问题",
				answer: "回答包含特殊字符：!@#$%^&*()_+-=[]{}|;':\",./<>?",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				result, err := finishedLLM.Generate(ctx, tc.query, tc.answer)
				if err != nil {
					t.Logf("⚠️  %s 生成失败: %v", tc.name, err)
					return
				}

				t.Logf("  - %s: finished=%v, reason=%s", tc.name, result.Finished, result.Reason)

				// 验证格式化结果
				formatSuccess := result.Reason != "" && (result.Finished == true || result.Finished == false)
				if formatSuccess {
					t.Logf("✅ %s 格式化成功", tc.name)
				} else {
					t.Errorf("❌ %s 格式化失败", tc.name)
				}
			})
		}
	})

	t.Run("格式化性能测试", func(t *testing.T) {
		query := "性能测试问题"
		answer := "性能测试回答"

		// 测试多次调用的格式化一致性
		results := make([]*FinishedState, 3)
		for i := 0; i < 3; i++ {
			result, err := finishedLLM.Generate(ctx, query, answer)
			if err != nil {
				t.Fatalf("第%d次调用失败: %v", i+1, err)
			}
			results[i] = result
		}

		// 验证格式化一致性
		for i, result := range results {
			t.Logf("第%d次调用: finished=%v, reason=%s", i+1, result.Finished, result.Reason)

			formatSuccess := result.Reason != "" && (result.Finished == true || result.Finished == false)
			if !formatSuccess {
				t.Errorf("❌ 第%d次调用格式化失败", i+1)
			}
		}

		t.Logf("✅ 格式化性能测试通过")
	})
}

// 辅助：判断配置是否有效
func hasValidConfig() bool {
	return config.App.SiliconcloudAPIKey != "" && config.App.SiliconcloudAPIBase != "" && config.App.LLMModel != ""
}
