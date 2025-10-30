package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/arkin-developer/kbchat/internal/agent"
	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(consoleCmd)
}

var consoleCmd = &cobra.Command{
	Use:   "console",
	Short: "交互式控制台（非流式）",
	RunE: func(cmd *cobra.Command, args []string) error {
		// 加载配置
		settings := config.MustLoad()

		// 准备上传目录
		uploadPath := settings.UploadTempPath
		if uploadPath == "" {
			uploadPath = "upload"
		}
		if !filepath.IsAbs(uploadPath) {
			uploadPath = filepath.Join(".", uploadPath)
		}
		if err := os.MkdirAll(uploadPath, 0o755); err != nil {
			fmt.Printf("⚠️  警告: 无法创建临时上传文件夹: %v\n", err)
		}

		// 初始化 Agent
		a := agent.NewKBAgent()

		in := bufio.NewReader(os.Stdin)
		fmt.Println("==============================")
		fmt.Println(" 知识库问答系统 - 控制台（非流式）")
		fmt.Println(" 输入数字选择功能，或直接输入问题")
		fmt.Println(" 1) 上传文档到知识库")
		fmt.Println(" 2) 清除上下文")
		fmt.Println(" 3) 查看上下文")
		fmt.Println(" 0) 退出")
		fmt.Println("==============================")

		for {
			fmt.Print("\n> ")
			line, _ := in.ReadString('\n')
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			switch line {
			case "0", "exit", "quit", "q":
				fmt.Println("👋 再见！")
				return nil
			case "1":
				// 上传文件
				fmt.Print("请输入文件路径: ")
				path, _ := in.ReadString('\n')
				path = strings.TrimSpace(path)
				if path == "" {
					fmt.Println("❌ 路径为空")
					continue
				}
				if _, err := os.Stat(path); err != nil {
					fmt.Printf("❌ 文件不存在: %v\n", err)
					continue
				}
				ctx := context.Background()
				state, err := a.Generate(ctx, "", path)
				if err != nil {
					fmt.Printf("❌ 上传失败: %v\n", err)
					continue
				}
				if state.Error != "" {
					fmt.Printf("⚠️  警告: %s\n", state.Error)
				}
				fmt.Println("✅ 文档已处理并入库（Update 模式）")
			case "2":
				// 清除上下文
				before := a.GetContextSize()
				a.ClearContext()
				fmt.Printf("✅ 已清除上下文（之前 %d 条，当前 0 条）\n", before)
			case "3":
				// 查看上下文
				history := a.GetContextHistory()
				if len(history) == 0 {
					fmt.Println("（无上下文）")
					break
				}
				fmt.Printf("共有 %d 条上下文，最近 20 条如下：\n", len(history))
				start := 0
				if len(history) > 20 {
					start = len(history) - 20
				}
				for i := start; i < len(history); i++ {
					fmt.Printf("%2d. %s\n", i+1, history[i])
				}
			default:
				// 直接作为问题处理
				query := line
				ctx := context.Background()
				state, err := a.Generate(ctx, query, "")
				if err != nil {
					fmt.Printf("❌ 执行失败: %v\n", err)
					continue
				}
				if state.Error != "" {
					fmt.Printf("⚠️  警告: %s\n", state.Error)
				}
				if state.QAAnswer == "" {
					fmt.Println("无回答输出。")
				} else {
					fmt.Println("—— 回答 ——")
					fmt.Println(state.QAAnswer)
				}
			}
		}
	},
}
