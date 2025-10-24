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
