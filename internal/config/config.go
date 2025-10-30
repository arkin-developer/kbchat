package config

import (
	"errors"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// Settings 应用配置项集合。
type Settings struct {
	SiliconcloudAPIKey  string
	SiliconcloudAPIBase string

	LLMModel       string
	LLMTemperature float32
	LLMMaxTokens   int

	EmbeddingProvider string
	EmbeddingModel    string
	EmbeddingAPIKey   string
	EmbeddingAPIBase  string

	ChunkSize    int
	ChunkOverlap int

	SearchK int

	MemoryWindowSize int

	UploadTempPath string

	AppEnv   string
	LogLevel string

	AgentVerbose bool

	MilvusAddress    string
	MilvusUsername   string
	MilvusPassword   string
	MilvusCollection string
}

// App 保存加载后的全局配置。
var App Settings

// Load 读取环境变量与 .env，返回配置。
func Load() (Settings, error) {
	_ = godotenv.Load(".env")

	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.SetEnvPrefix("")
	v.AutomaticEnv()

	bind := func(keys ...string) {
		for _, k := range keys {
			_ = v.BindEnv(k)
		}
	}

	bind(
		"siliconcloud_api_key",
		"siliconcloud_api_base",
		"llm_model",
		"llm_temperature",
		"llm_max_tokens",
		"embedding_provider",
		"embedding_model",
		"embedding_api_key",
		"embedding_api_base",
		"chunk_size",
		"chunk_overlap",
		"search_k",
		"memory_window_size",
		"upload_temp_path",
		"app_env",
		"log_level",
		"agent_verbose",
		"milvus_address",
		"milvus_username",
		"milvus_password",
		"milvus_collection",
	)

	s := Settings{
		SiliconcloudAPIKey:  strings.TrimSpace(v.GetString("siliconcloud_api_key")),
		SiliconcloudAPIBase: strings.TrimSpace(v.GetString("siliconcloud_api_base")),
		LLMModel:            strings.TrimSpace(v.GetString("llm_model")),
		LLMTemperature:      float32(v.GetFloat64("llm_temperature")),
		LLMMaxTokens:        v.GetInt("llm_max_tokens"),
		EmbeddingProvider:   strings.TrimSpace(v.GetString("embedding_provider")),
		EmbeddingModel:      strings.TrimSpace(v.GetString("embedding_model")),
		EmbeddingAPIKey:     strings.TrimSpace(v.GetString("embedding_api_key")),
		EmbeddingAPIBase:    strings.TrimSpace(v.GetString("embedding_api_base")),
		ChunkSize:           v.GetInt("chunk_size"),
		ChunkOverlap:        v.GetInt("chunk_overlap"),
		SearchK:             v.GetInt("search_k"),
		MemoryWindowSize:    v.GetInt("memory_window_size"),
		UploadTempPath:      strings.TrimSpace(v.GetString("upload_temp_path")),
		AppEnv:              strings.TrimSpace(v.GetString("app_env")),
		LogLevel:            strings.TrimSpace(v.GetString("log_level")),
		AgentVerbose:        v.GetBool("agent_verbose"),
		MilvusAddress:       strings.TrimSpace(v.GetString("milvus_address")),
		MilvusUsername:      strings.TrimSpace(v.GetString("milvus_username")),
		MilvusPassword:      strings.TrimSpace(v.GetString("milvus_password")),
		MilvusCollection:    strings.TrimSpace(v.GetString("milvus_collection")),
	}

	if s.SiliconcloudAPIKey == "" {
		return Settings{}, errors.New("missing SILICONCLOUD_API_KEY")
	}

	if s.LLMModel == "" {
		return Settings{}, errors.New("missing LLM_MODEL")
	}

	App = s
	return s, nil
}

// MustLoad 加载配置，失败时直接 panic。
func MustLoad() Settings {
	s, err := Load()
	if err != nil {
		panic(err)
	}
	return s
}
