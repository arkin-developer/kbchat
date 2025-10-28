package config

import (
	"errors"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Settings struct {
	SiliconcloudAPIKey  string
	SiliconcloudAPIBase string

	LLMModel       string
	LLMTemperature float32
	LLMMaxTokens   int

	EmbeddingProvider string
	EmbeddingModel    string

	ChunkSize    int
	ChunkOverlap int

	SearchK int

	MemoryWindowSize int

	UploadTempPath string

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
		"search_k",
		"memory_window_size",
		"upload_temp_path",
		"app_env",
		"log_level",
	)

	s := Settings{
		SiliconcloudAPIKey:  strings.TrimSpace(v.GetString("siliconcloud_api_key")),
		SiliconcloudAPIBase: strings.TrimSpace(v.GetString("siliconcloud_api_base")),
		LLMModel:            strings.TrimSpace(v.GetString("llm_model")),
		LLMTemperature:      float32(v.GetFloat64("llm_temperature")),
		LLMMaxTokens:        v.GetInt("llm_max_tokens"),
		EmbeddingProvider:   strings.TrimSpace(v.GetString("embedding_provider")),
		EmbeddingModel:      strings.TrimSpace(v.GetString("embedding_model")),
		ChunkSize:           v.GetInt("chunk_size"),
		ChunkOverlap:        v.GetInt("chunk_overlap"),
		SearchK:             v.GetInt("search_k"),
		MemoryWindowSize:    v.GetInt("memory_window_size"),
		UploadTempPath:      strings.TrimSpace(v.GetString("upload_temp_path")),
		AppEnv:              strings.TrimSpace(v.GetString("app_env")),
		LogLevel:            strings.TrimSpace(v.GetString("log_level")),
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

func MustLoad() Settings {
	s, err := Load()
	if err != nil {
		panic(err)
	}
	return s
}
