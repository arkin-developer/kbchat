package ducument

import (
	"path/filepath"
	"testing"
)

// 测试命令：go test -run TestReadFile ./internal/ducument/
func TestReadFile(t *testing.T) {
	t.Parallel()

	fp := NewFileParser()

	// 测试 TXT 文件读取
	txtPath := filepath.Join("..", "..", "upload", "凡人修仙传1.txt")
	content, err := fp.ReadFile(txtPath)
	if err != nil {
		t.Fatalf("ReadFile TXT failed: %v", err)
	}
	if len(content) == 0 {
		t.Fatalf("expected non-empty content for txt file")
	}
	t.Logf("TXT content length: %d", len(content))

	// 测试 MD 文件读取
	mdPath := filepath.Join("..", "..", "upload", "Player's Handbook.md")
	content, err = fp.ReadFile(mdPath)
	if err != nil {
		t.Fatalf("ReadFile MD failed: %v", err)
	}
	if len(content) == 0 {
		t.Fatalf("expected non-empty content for md file")
	}
	t.Logf("MD content length: %d", len(content))
}

// 测试命令：go test -run TestLoadDocuments ./internal/ducument/
func TestLoadDocuments(t *testing.T) {
	t.Parallel()

	fp := NewFileParser()

	// 测试 TXT 文档加载
	txtPath := filepath.Join("..", "..", "upload", "凡人修仙传1.txt")
	docs, err := fp.LoadDocuments(txtPath)
	if err != nil {
		t.Fatalf("LoadDocuments TXT failed: %v", err)
	}
	if len(docs) == 0 {
		t.Fatalf("expected >0 documents for txt file")
	}
	t.Logf("TXT documents count: %d", len(docs))

	// 测试 MD 文档加载和分割
	mdPath := filepath.Join("..", "..", "upload", "Player's Handbook.md")
	docs, err = fp.LoadDocuments(mdPath)
	if err != nil {
		t.Fatalf("LoadDocuments MD failed: %v", err)
	}
	if len(docs) == 0 {
		t.Fatalf("expected >0 documents for md file")
	}
	t.Logf("MD documents count: %d", len(docs))

	// 检查 MD 文档的元数据
	for i, doc := range docs {
		if doc.MetaData != nil {
			t.Logf("Document %d metadata: %+v", i, doc.MetaData)
		}
	}
}

// 测试命令：go test -run TestParseFile ./internal/ducument/
func TestParseFile(t *testing.T) {
	t.Parallel()

	fp := NewFileParser()

	// 测试通用解析方法（等同于 ReadFile）
	txtPath := filepath.Join("..", "..", "upload", "凡人修仙传1.txt")
	content, err := fp.ParseFile(txtPath)
	if err != nil {
		t.Fatalf("ParseFile TXT failed: %v", err)
	}
	if len(content) == 0 {
		t.Fatalf("expected non-empty content")
	}
	t.Logf("ParseFile TXT content length: %d", len(content))

	mdPath := filepath.Join("..", "..", "upload", "Player's Handbook.md")
	content, err = fp.ParseFile(mdPath)
	if err != nil {
		t.Fatalf("ParseFile MD failed: %v", err)
	}
	if len(content) == 0 {
		t.Fatalf("expected non-empty content")
	}
	t.Logf("ParseFile MD content length: %d", len(content))
}

// 测试命令：go test -run TestParseAndSplit ./internal/ducument/
func TestParseAndSplit(t *testing.T) {
	t.Parallel()

	fp := NewFileParser()

	// 测试 ParseAndSplit（等同于 LoadDocuments）
	txtPath := filepath.Join("..", "..", "upload", "凡人修仙传1.txt")
	docs, err := fp.ParseAndSplit(txtPath)
	if err != nil {
		t.Fatalf("ParseAndSplit TXT failed: %v", err)
	}
	if len(docs) == 0 {
		t.Fatalf("expected >0 documents for txt file")
	}
	t.Logf("ParseAndSplit TXT documents count: %d", len(docs))

	// 验证文档 ID 的唯一性
	seenIDs := make(map[string]bool)
	for i, doc := range docs {
		if seenIDs[doc.ID] {
			t.Fatalf("duplicate document ID: %s", doc.ID)
		}
		seenIDs[doc.ID] = true
		t.Logf("Document %d: ID=%s, Content length=%d", i, doc.ID, len(doc.Content))
	}

	mdPath := filepath.Join("..", "..", "upload", "Player's Handbook.md")
	docs, err = fp.ParseAndSplit(mdPath)
	if err != nil {
		t.Fatalf("ParseAndSplit MD failed: %v", err)
	}
	if len(docs) == 0 {
		t.Fatalf("expected >0 documents for md file")
	}
	t.Logf("ParseAndSplit MD documents count: %d", len(docs))

	// 验证 MD 文档的 ID 唯一性
	seenIDs = make(map[string]bool)
	for i, doc := range docs {
		if seenIDs[doc.ID] {
			t.Fatalf("duplicate document ID: %s", doc.ID)
		}
		seenIDs[doc.ID] = true
		t.Logf("Document %d: ID=%s, Content length=%d", i, doc.ID, len(doc.Content))
	}
}

// 测试命令：go test -run TestUnsupportedFileType ./internal/ducument/
func TestUnsupportedFileType(t *testing.T) {
	t.Parallel()

	fp := NewFileParser()

	// 测试不支持的文件类型
	unsupportedPath := "test.xyz"
	_, err := fp.ReadFile(unsupportedPath)
	if err == nil {
		t.Fatalf("expected error for unsupported file type")
	}

	// 检查错误类型
	if _, ok := err.(*UnsupportedFileTypeError); !ok {
		t.Fatalf("expected UnsupportedFileTypeError, got %T", err)
	}

	t.Logf("Correctly rejected unsupported file type: %v", err)
}
