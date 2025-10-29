package embedding

import (
	"context"
	"time"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/cloudwego/eino/components/embedding"
)

type Config struct {
	APIKey         string
	Model          string
	BaseURL        string
	APIVersion     string
	ByAzure        bool
	Timeout        time.Duration
	EncodingFormat *string
	Dimensions     *int
	User           *string
}

type Embedder struct {
	embedder embedding.Embedder
}

func NewEmbedder() (*Embedder, error) {
	model := config.App.EmbeddingModel
	apiKey := config.App.EmbeddingAPIKey
	apiBase := config.App.EmbeddingAPIBase

	openaiCfg := &openai.EmbeddingConfig{
		APIKey:  apiKey,
		Model:   model,
		Timeout: 30 * time.Second,
		ByAzure: false,
		BaseURL: apiBase,
	}

	emb, err := openai.NewEmbedder(context.Background(), openaiCfg)
	if err != nil {
		return nil, err
	}

	return &Embedder{embedder: emb}, nil
}

// GetEmbedder 获取内部嵌入器（用于传递给其他组件）
func (e *Embedder) GetEmbedder() embedding.Embedder {
	return e.embedder
}

func (e *Embedder) EmbedStrings(ctx context.Context, texts []string, opts ...interface{}) ([][]float64, error) {
	return e.embedder.EmbedStrings(ctx, texts)
}
