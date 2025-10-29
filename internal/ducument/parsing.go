package ducument

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	fileloader "github.com/cloudwego/eino-ext/components/document/loader/file"
	pdfparser "github.com/cloudwego/eino-ext/components/document/parser/pdf"
	mdsplitter "github.com/cloudwego/eino-ext/components/document/transformer/splitter/markdown"
	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/schema"
)

// FileParser 文件解析器，支持 txt、pdf、md 三种格式
type FileParser struct {
	ctx context.Context
}

// NewFileParser 创建新的文件解析器
func NewFileParser() *FileParser {
	return &FileParser{
		ctx: context.Background(),
	}
}

// =============================================================================
// 第一部分：文件读取
// =============================================================================

// stripText 清理文本，移除多余的空白字符
func (fp *FileParser) stripText(text string) string {
	text = strings.TrimSpace(text)
	// 将多个连续空白字符替换为单个空格
	text = strings.ReplaceAll(text, "  ", " ")
	return text
}

// ReadFile 读取文件内容（不进行分段处理）
func (fp *FileParser) ReadFile(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))

	var loader document.Loader
	var err error

	switch ext {
	case ".txt":
		loader, err = fileloader.NewFileLoader(fp.ctx, &fileloader.FileLoaderConfig{
			UseNameAsID: true,
		})
	case ".md":
		loader, err = fileloader.NewFileLoader(fp.ctx, &fileloader.FileLoaderConfig{
			UseNameAsID: true,
		})
	case ".pdf":
		parser, parseErr := pdfparser.NewPDFParser(fp.ctx, &pdfparser.Config{
			ToPages: false, // 不按页面分割，返回完整文档
		})
		if parseErr != nil {
			return "", parseErr
		}
		loader, err = fileloader.NewFileLoader(fp.ctx, &fileloader.FileLoaderConfig{
			UseNameAsID: true,
			Parser:      parser,
		})
	default:
		return "", &UnsupportedFileTypeError{FileType: ext}
	}

	if err != nil {
		return "", err
	}

	docs, err := loader.Load(fp.ctx, document.Source{URI: path})
	if err != nil {
		return "", err
	}

	var content strings.Builder
	for _, doc := range docs {
		if content.Len() > 0 {
			content.WriteString("\n")
		}
		content.WriteString(doc.Content)
	}

	return fp.stripText(content.String()), nil
}

// =============================================================================
// 第二部分：文档解析（包含加载和分段）
// =============================================================================

// LoadDocuments 加载并解析文档，返回分段后的文档列表（用于向量化）
func (fp *FileParser) LoadDocuments(path string) ([]*schema.Document, error) {
	ext := strings.ToLower(filepath.Ext(path))

	// 1. 加载文档
	docs, err := fp.loadDocuments(path, ext)
	if err != nil {
		return nil, err
	}

	// 2. 分段处理
	finalDocs, err := fp.splitDocuments(docs, ext, path)
	if err != nil {
		return nil, err
	}

	return finalDocs, nil
}

// loadDocuments 加载文档（不进行分段）
func (fp *FileParser) loadDocuments(path, ext string) ([]*schema.Document, error) {
	var loader document.Loader
	var err error

	switch ext {
	case ".txt":
		loader, err = fileloader.NewFileLoader(fp.ctx, &fileloader.FileLoaderConfig{
			UseNameAsID: true,
		})
	case ".md":
		loader, err = fileloader.NewFileLoader(fp.ctx, &fileloader.FileLoaderConfig{
			UseNameAsID: true,
		})
	case ".pdf":
		parser, parseErr := pdfparser.NewPDFParser(fp.ctx, &pdfparser.Config{
			ToPages: false, // 不按页面分割，返回完整文档
		})
		if parseErr != nil {
			return nil, parseErr
		}
		loader, err = fileloader.NewFileLoader(fp.ctx, &fileloader.FileLoaderConfig{
			UseNameAsID: true,
			Parser:      parser,
		})
	default:
		return nil, &UnsupportedFileTypeError{FileType: ext}
	}

	if err != nil {
		return nil, err
	}

	docs, err := loader.Load(fp.ctx, document.Source{URI: path})
	if err != nil {
		return nil, err
	}

	return docs, nil
}

// splitDocuments 对文档进行分段处理
func (fp *FileParser) splitDocuments(docs []*schema.Document, ext, path string) ([]*schema.Document, error) {
	var finalDocs []*schema.Document

	if ext == ".md" {
		// Markdown 文件按标题分段
		splitter, err := mdsplitter.NewHeaderSplitter(fp.ctx, &mdsplitter.HeaderConfig{
			Headers: map[string]string{
				"#":   "h1",
				"##":  "h2",
				"###": "h3",
			},
			TrimHeaders: false,
		})
		if err != nil {
			return nil, err
		}

		parts, err := splitter.Transform(fp.ctx, docs)
		if err != nil {
			return nil, err
		}
		finalDocs = parts
	} else {
		// 其他文件类型按固定长度分段
		finalDocs = fp.splitByLength(docs, 1000) // 每段1000字符
	}

	// 为所有分割后的文档设置唯一 ID
	baseName := filepath.Base(path)
	for i, doc := range finalDocs {
		if doc.ID == "" {
			doc.ID = fmt.Sprintf("%s_%d", baseName, i)
		} else {
			// 如果已有 ID，添加索引确保唯一性
			doc.ID = fmt.Sprintf("%s_%d", doc.ID, i)
		}
	}

	return finalDocs, nil
}

// =============================================================================
// 便捷方法
// =============================================================================

// ParseFile 解析文件并返回纯文本内容（不分段）
func (fp *FileParser) ParseFile(path string) (string, error) {
	return fp.ReadFile(path)
}

// ParseAndSplit 解析文件并返回分段后的文档列表
func (fp *FileParser) ParseAndSplit(path string) ([]*schema.Document, error) {
	return fp.LoadDocuments(path)
}

// =============================================================================
// 内部辅助方法
// =============================================================================

// splitByLength 按固定长度分割文档
func (fp *FileParser) splitByLength(docs []*schema.Document, maxLength int) []*schema.Document {
	var result []*schema.Document

	for _, doc := range docs {
		content := doc.Content
		if len(content) <= maxLength {
			// 内容不长，直接添加
			result = append(result, doc)
			continue
		}

		// 按长度分割
		start := 0
		chunkIndex := 0
		for start < len(content) {
			end := start + maxLength
			if end > len(content) {
				end = len(content)
			}

			// 尝试在句号、问号、感叹号处分割
			if end < len(content) {
				lastPunctuation := -1
				// 使用 rune 来处理中文字符
				runes := []rune(content[start:end])
				for i := len(runes) - 1; i >= 0; i-- {
					r := runes[i]
					if r == '。' || r == '！' || r == '？' ||
						r == '.' || r == '!' || r == '?' {
						// 计算在原始字符串中的位置
						lastPunctuation = start + len(string(runes[:i+1]))
						break
					}
				}
				if lastPunctuation > start {
					end = lastPunctuation
				}
			}

			chunk := &schema.Document{
				ID:       fmt.Sprintf("%s_chunk_%d", doc.ID, chunkIndex),
				Content:  strings.TrimSpace(content[start:end]),
				MetaData: doc.MetaData,
			}
			result = append(result, chunk)

			start = end
			chunkIndex++
		}
	}

	return result
}

// =============================================================================
// 错误处理
// =============================================================================

// UnsupportedFileTypeError 不支持的文件类型错误
type UnsupportedFileTypeError struct {
	FileType string
}

func (e *UnsupportedFileTypeError) Error() string {
	return fmt.Sprintf("不支持的文件类型: %s，支持的类型: .txt, .md, .pdf", e.FileType)
}
