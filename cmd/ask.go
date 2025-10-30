package cmd

import (
    "context"
    "errors"
    "fmt"
    "os"

    "github.com/arkin-developer/kbchat/internal/agent"
    "github.com/arkin-developer/kbchat/internal/config"
    "github.com/spf13/cobra"
)

var (
    flagQuery string
    flagFile  string
)

func init() {
    rootCmd.AddCommand(askCmd)
    askCmd.Flags().StringVarP(&flagQuery, "query", "q", "", "查询问题文本")
    askCmd.Flags().StringVarP(&flagFile, "file", "f", "", "需要上传/更新的文件路径")
}

var askCmd = &cobra.Command{
    Use:   "ask",
    Short: "问答/更新入口：提供 query 或 file 触发处理",
    RunE: func(cmd *cobra.Command, args []string) error {
        if flagQuery == "" && flagFile == "" {
            return errors.New("请提供 --query 或 --file 其中至少一个")
        }

        // 加载配置（确保关键环境变量存在）
        _ = config.MustLoad()

        // 初始化 Agent 并执行
        a := agent.NewKBAgent()

        ctx := context.Background()
        state, err := a.Generate(ctx, flagQuery, flagFile)
        if err != nil {
            fmt.Fprintf(os.Stderr, "❌ 执行失败: %v\n", err)
            return err
        }

        // 输出结果
        if state.Error != "" {
            fmt.Fprintf(os.Stderr, "⚠️  过程错误: %s\n", state.Error)
        }
        if state.QAAnswer != "" {
            fmt.Println("—— 回答 ——")
            fmt.Println(state.QAAnswer)
        } else {
            fmt.Println("无回答输出。")
        }
        return nil
    },
}


