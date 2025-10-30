package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "kbchat",
	Short: "kbchat 命令行工具",
	Long:  "kbchat 命令行工具：支持子命令与配置扩展",
}

// Execute 运行根命令入口。
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(startCmd)
}

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "启动知识库问答系统 CLI",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("🚀 启动知识库问答系统 CLI 界面...")
		fmt.Println("==================================================")

		// 1) 检查是否在项目根目录（以 go.mod 作为标志）
		if _, err := os.Stat("go.mod"); err != nil {
			fmt.Println("❌ 错误: 请在项目根目录运行该命令（未找到 go.mod）")
			return nil
		}

		// 2) 检查 .env 文件是否存在（仅提示，不强制）
		if _, err := os.Stat(".env"); err != nil {
			fmt.Println("⚠️  警告: 未找到 .env 文件，请确保已配置环境变量（参考 README.md）")
		}

		// 3) 加载配置（环境变量为准，.env 作为辅助）
		settings, err := config.Load()
		if err != nil {
			fmt.Printf("❌ 配置加载失败: %v\n", err)
			return err
		}

		// 4) 确保临时上传文件夹存在
		uploadPath := settings.UploadTempPath
		if uploadPath == "" {
			uploadPath = "upload"
		}
		if !filepath.IsAbs(uploadPath) {
			// 统一转换为相对当前工作目录的路径
			uploadPath = filepath.Join(".", uploadPath)
		}
		if err := os.MkdirAll(uploadPath, 0o755); err != nil {
			fmt.Printf("⚠️  警告: 无法创建临时上传文件夹: %v\n", err)
		} else {
			fmt.Printf("✅ 临时上传文件夹就绪: %s\n", uploadPath)
		}

		fmt.Println("🎯 CLI 就绪。可在此基础上添加交互式子命令或参数。")
		fmt.Println("==================================================")
		fmt.Println("👋 CLI 已退出")
		return nil
	},
}
