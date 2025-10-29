package embedding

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

// 测试命令：go test -v -run TestNewEmbedder ./internal/embedding/
func TestNewEmbedder(t *testing.T) {
	embedder, err := NewEmbedder()
	if err != nil {
		t.Fatalf("NewEmbedder failed: %v", err)
	}

	embeddings, err := embedder.EmbedStrings(context.Background(), []string{"Hello, world!"})
	if err != nil {
		t.Fatalf("EmbedStrings failed: %v", err)
	}

	if len(embeddings) == 0 {
		t.Fatal("Expected embeddings, got empty result")
	}

	if len(embeddings[0]) == 0 {
		t.Fatal("Expected non-empty embedding vector")
	}

	t.Logf("Successfully generated embedding with %d dimensions", len(embeddings[0]))
}
