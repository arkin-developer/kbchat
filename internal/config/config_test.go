package config

import (
	"testing"
)

func TestLoad_FromEnv(t *testing.T) {
	t.Setenv("SILICONCLOUD_API_KEY", "test-key")
	t.Setenv("SILICONCLOUD_API_BASE", "https://api.example.com")

	t.Setenv("LLM_MODEL", "gpt-4o")
	t.Setenv("LLM_TEMPERATURE", "0.7")
	t.Setenv("LLM_MAX_TOKENS", "1024")

	t.Setenv("EMBEDDING_PROVIDER", "openai")
	t.Setenv("EMBEDDING_MODEL", "text-embedding-3-large")

	t.Setenv("CHUNK_SIZE", "500")
	t.Setenv("CHUNK_OVERLAP", "50")

	t.Setenv("SEARCH_K", "4")
	t.Setenv("MEMORY_WINDOW_SIZE", "8")

	t.Setenv("APP_ENV", "test")
	t.Setenv("LOG_LEVEL", "debug")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	t.Logf("SILICONCLOUD_API_KEY=%s", got.SiliconcloudAPIKey)
	t.Logf("SILICONCLOUD_API_BASE=%s", got.SiliconcloudAPIBase)
	t.Logf("LLM: model=%s temp=%.2f maxTokens=%d", got.LLMModel, got.LLMTemperature, got.LLMMaxTokens)
	t.Logf("EMBEDDING: provider=%s model=%s", got.EmbeddingProvider, got.EmbeddingModel)
	t.Logf("CHUNK: size=%d overlap=%d", got.ChunkSize, got.ChunkOverlap)
	t.Logf("SEARCH_K=%d MEMORY_WINDOW_SIZE=%d", got.SearchK, got.MemoryWindowSize)
	t.Logf("APP: env=%s log=%s", got.AppEnv, got.LogLevel)

	if got.SiliconcloudAPIKey != "test-key" {
		t.Fatalf("SiliconcloudAPIKey want %q, got %q", "test-key", got.SiliconcloudAPIKey)
	}
	if got.LLMModel != "gpt-4o" {
		t.Fatalf("LLMModel want %q, got %q", "gpt-4o", got.LLMModel)
	}
	if got.LLMMaxTokens != 1024 {
		t.Fatalf("LLMMaxTokens want %d, got %d", 1024, got.LLMMaxTokens)
	}
	if got.SearchK != 4 {
		t.Fatalf("SearchK want %d, got %d", 4, got.SearchK)
	}
	if got.AppEnv != "test" {
		t.Fatalf("AppEnv want %q, got %q", "test", got.AppEnv)
	}
}
