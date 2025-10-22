package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Settings struct {
	SiliconcloudAPIKey  string
	SiliconcloudAPIBase string

	LLMModel       string
	LLMTemperature float64
	LLMMaxTokens   int

	EmbeddingProvider string
	EmbeddingModel    string

	ChunkSize    int
	ChunkOverlap int

	VectorStorePath string

	SearchK int

	MemoryWindowSize int

	LangsmithAPIKey    string
	LangsmithProject   string
	LangchainTracingV2 string
	LangchainDebug     string

	AppEnv   string
	LogLevel string
}

var App Settings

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
		"chunk_size",
		"chunk_overlap",
		"vector_store_path",
		"search_k",
		"memory_window_size",
		"langsmith_api_key",
		"langsmith_project",
		"langchain_tracing_v2",
		"langchain_debug",
		"app_env",
		"log_level",
	)

	s := Settings{
		SiliconcloudAPIKey:  strings.TrimSpace(v.GetString("siliconcloud_api_key")),
		SiliconcloudAPIBase: strings.TrimSpace(v.GetString("siliconcloud_api_base")),
		LLMModel:            strings.TrimSpace(v.GetString("llm_model")),
		LLMTemperature:      v.GetFloat64("llm_temperature"),
		LLMMaxTokens:        v.GetInt("llm_max_tokens"),
		EmbeddingProvider:   strings.TrimSpace(v.GetString("embedding_provider")),
		EmbeddingModel:      strings.TrimSpace(v.GetString("embedding_model")),
		ChunkSize:           v.GetInt("chunk_size"),
		ChunkOverlap:        v.GetInt("chunk_overlap"),
		VectorStorePath:     strings.TrimSpace(v.GetString("vector_store_path")),
		SearchK:             v.GetInt("search_k"),
		MemoryWindowSize:    v.GetInt("memory_window_size"),
		LangsmithAPIKey:     strings.TrimSpace(v.GetString("langsmith_api_key")),
		LangsmithProject:    strings.TrimSpace(v.GetString("langsmith_project")),
		LangchainTracingV2:  strings.TrimSpace(v.GetString("langchain_tracing_v2")),
		LangchainDebug:      strings.TrimSpace(v.GetString("langchain_debug")),
		AppEnv:              strings.TrimSpace(v.GetString("app_env")),
		LogLevel:            strings.TrimSpace(v.GetString("log_level")),
	}

	if s.SiliconcloudAPIKey == "" {
		return Settings{}, errors.New("missing SILICONCLOUD_API_KEY")
	}

	if s.LLMModel == "" {
		return Settings{}, errors.New("missing LLM_MODEL")
	}

	// export LangSmith-related envs
	if s.LangchainTracingV2 != "" {
		_ = os.Setenv("LANGCHAIN_TRACING_V2", s.LangchainTracingV2)
	}
	if s.LangsmithAPIKey != "" {
		_ = os.Setenv("LANGCHAIN_API_KEY", s.LangsmithAPIKey)
	}
	if s.LangsmithProject != "" {
		_ = os.Setenv("LANGCHAIN_PROJECT", s.LangsmithProject)
	}

	App = s
	return s, nil
}

func MustLoad() Settings {
	s, err := Load()
	if err != nil {
		panic(err)
	}
	return s
}
