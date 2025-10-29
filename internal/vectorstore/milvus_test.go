package vectorstore

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/ducument"
	"github.com/arkin-developer/kbchat/internal/logger"
	"github.com/joho/godotenv"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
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

// 测试命令：go test -run TestMilvusStore ./internal/vectorstore/
func TestMilvusStore(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 测试创建 MilvusStore（需要设置相应的环境变量）
	store, err := NewMilvusStore()
	if err != nil {
		t.Skipf("跳过测试，需要设置环境变量: %v", err)
		return
	}
	defer store.Close()

	// 测试获取信息
	info := store.GetInfo()
	t.Logf("MilvusStore 信息: %+v", info)

	// 测试嵌入功能
	texts := []string{"测试文本1", "测试文本2"}
	embeddings, err := store.EmbedTexts(ctx, texts)
	if err != nil {
		t.Fatalf("嵌入文本失败: %v", err)
	}

	if len(embeddings) != len(texts) {
		t.Fatalf("期望 %d 个嵌入向量，得到 %d 个", len(texts), len(embeddings))
	}

	t.Logf("成功生成 %d 个嵌入向量", len(embeddings))
}

// 测试命令：go test -run TestMilvusStoreConfig ./internal/vectorstore/
func TestMilvusStoreConfig(t *testing.T) {
	t.Parallel()

	// 测试配置创建（需要有效的配置）
	cfg := Config{
		Address:     "localhost:19530",
		Username:    "",
		Password:    "",
		Collection:  "test_collection",
		VectorField: "vector",
		MetricType:  entity.COSINE,
		TopK:        5,
	}

	// 这里需要先创建嵌入器
	// 由于需要 API 密钥，这里只是测试配置结构
	t.Logf("配置: %+v", cfg)
}

// 测试命令：go test -run TestMilvusEmbedding ./internal/vectorstore/
func TestMilvusEmbedding(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 创建 MilvusStore
	store, err := NewMilvusStore()
	if err != nil {
		t.Skipf("跳过测试，需要设置环境变量: %v", err)
		return
	}
	defer store.Close()

	// 创建文档解析器
	parser := ducument.NewFileParser()

	// 测试文件路径（相对于项目根目录）
	testFiles := []string{
		"../../upload/Player's Handbook.md",
		"../../upload/凡人修仙传1.txt",
	}

	for _, filePath := range testFiles {
		t.Run(filepath.Base(filePath), func(t *testing.T) {
			// 检查文件是否存在
			t.Logf("检查文件: %s", filePath)
			if !fileExists(filePath) {
				// 尝试绝对路径
				absPath, _ := filepath.Abs(filePath)
				t.Logf("尝试绝对路径: %s", absPath)
				if !fileExists(absPath) {
					t.Skipf("跳过测试，文件不存在: %s (绝对路径: %s)", filePath, absPath)
					return
				}
				filePath = absPath // 使用绝对路径
			}

			// 解析文档
			docs, err := parser.LoadDocuments(filePath)
			if err != nil {
				t.Fatalf("解析文档失败: %v", err)
			}

			// 取更多文档进行测试，但限制在合理范围内
			maxDocs := 20 // 增加到20个文档片段
			if len(docs) > maxDocs {
				docs = docs[:maxDocs]
			}

			t.Logf("处理 %d 个文档片段", len(docs))

			// 嵌入文档
			docIDs, err := store.Upsert(ctx, docs)
			if err != nil {
				t.Fatalf("嵌入文档失败: %v", err)
			}

			t.Logf("成功嵌入 %d 个文档，ID: %v", len(docIDs), docIDs)

			// 验证嵌入结果
			for i, doc := range docs {
				if i < len(docIDs) {
					t.Logf("文档 %d: ID=%s, 内容长度=%d", i+1, docIDs[i], len(doc.Content))
				}
			}
		})
	}
}

// 测试命令：go test -run TestMilvusRetrieval ./internal/vectorstore/
func TestMilvusRetrieval(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 创建 MilvusStore
	store, err := NewMilvusStore()
	if err != nil {
		t.Skipf("跳过测试，需要设置环境变量: %v", err)
		return
	}
	defer store.Close()

	// 创建文档解析器
	parser := ducument.NewFileParser()

	// 先嵌入一些测试数据
	testFile := "../../upload/Player's Handbook.md"
	if !fileExists(testFile) {
		t.Skipf("跳过测试，文件不存在: %s", testFile)
		return
	}

	// 解析并嵌入文档
	docs, err := parser.LoadDocuments(testFile)
	if err != nil {
		t.Fatalf("解析文档失败: %v", err)
	}

	// 取更多文档进行测试
	if len(docs) > 20 {
		docs = docs[:20]
	}

	// 嵌入文档
	_, err = store.Upsert(ctx, docs)
	if err != nil {
		t.Fatalf("嵌入文档失败: %v", err)
	}

	t.Logf("已嵌入 %d 个文档用于检索测试", len(docs))

	// 测试检索查询
	testQueries := []string{
		"角色创建",
		"技能系统",
		"魔法",
		"战斗",
		"装备",
	}

	for _, query := range testQueries {
		t.Run("查询_"+query, func(t *testing.T) {
			// 执行检索
			results, err := store.Search(ctx, query, 3)
			if err != nil {
				t.Fatalf("检索失败: %v", err)
			}

			t.Logf("查询 '%s' 返回 %d 个结果", query, len(results))

			// 显示检索结果
			for i, result := range results {
				content := result.Content
				if len(content) > 100 {
					content = content[:100] + "..."
				}
				t.Logf("结果 %d: %s", i+1, content)
			}

			// 验证检索结果
			if len(results) == 0 {
				t.Logf("警告: 查询 '%s' 没有返回任何结果", query)
			}
		})
	}
}

// 测试命令：go test -run TestMilvusEmbeddingXianXian ./internal/vectorstore/
func TestMilvusEmbeddingXianXian(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 创建 MilvusStore
	store, err := NewMilvusStore()
	if err != nil {
		t.Skipf("跳过测试，需要设置环境变量: %v", err)
		return
	}
	defer store.Close()

	// 创建文档解析器
	parser := ducument.NewFileParser()

	// 凡人修仙传文件路径
	testFile := "../../upload/凡人修仙传1.txt"
	if !fileExists(testFile) {
		// 尝试绝对路径
		absPath, _ := filepath.Abs(testFile)
		t.Logf("尝试绝对路径: %s", absPath)
		if !fileExists(absPath) {
			t.Skipf("跳过测试，文件不存在: %s (绝对路径: %s)", testFile, absPath)
			return
		}
		testFile = absPath // 使用绝对路径
	}

	t.Logf("开始处理文件: %s", testFile)

	// 解析文档 - 全部文档，不限制数量
	docs, err := parser.LoadDocuments(testFile)
	if err != nil {
		t.Fatalf("解析文档失败: %v", err)
	}

	totalDocs := len(docs)
	t.Logf("文件解析完成，共 %d 个文档片段", totalDocs)

	if totalDocs == 0 {
		t.Fatalf("没有解析到任何文档片段")
	}

	// 分批嵌入，每批处理10个文档，显示进度
	batchSize := 10
	totalBatches := (totalDocs + batchSize - 1) / batchSize

	t.Logf("开始嵌入，共 %d 个文档片段，分 %d 批处理，每批 %d 个", totalDocs, totalBatches, batchSize)

	var allDocIDs []string
	successCount := 0

	for batchIndex := 0; batchIndex < totalBatches; batchIndex++ {
		start := batchIndex * batchSize
		end := start + batchSize
		if end > totalDocs {
			end = totalDocs
		}

		batchDocs := docs[start:end]
		batchNum := batchIndex + 1

		t.Logf("处理第 %d/%d 批，文档 %d-%d (%d 个)",
			batchNum, totalBatches, start+1, end, len(batchDocs))

		// 嵌入当前批次的文档
		docIDs, err := store.Upsert(ctx, batchDocs)
		if err != nil {
			t.Errorf("第 %d 批嵌入失败: %v", batchNum, err)
			continue
		}

		allDocIDs = append(allDocIDs, docIDs...)
		successCount += len(docIDs)

		// 显示进度
		progress := float64(successCount) / float64(totalDocs) * 100
		t.Logf("第 %d 批完成，成功嵌入 %d 个文档，总进度: %.1f%% (%d/%d)",
			batchNum, len(docIDs), progress, successCount, totalDocs)

		// 显示当前批次的文档信息
		for i, doc := range batchDocs {
			if i < len(docIDs) {
				t.Logf("  文档 %d: ID=%s, 内容长度=%d",
					start+i+1, docIDs[i], len(doc.Content))
			}
		}
	}

	// 最终结果
	t.Logf("嵌入完成！")
	t.Logf("总计处理: %d 个文档片段", totalDocs)
	t.Logf("成功嵌入: %d 个文档", successCount)
	t.Logf("失败数量: %d 个文档", totalDocs-successCount)
	t.Logf("成功率: %.1f%%", float64(successCount)/float64(totalDocs)*100)

	// 验证结果
	if successCount == 0 {
		t.Fatalf("没有成功嵌入任何文档")
	}

	if successCount != totalDocs {
		t.Logf("警告: 部分文档嵌入失败，成功 %d/%d", successCount, totalDocs)
	}

	// 显示前几个和后几个文档ID作为验证
	if len(allDocIDs) > 0 {
		t.Logf("第一个文档ID: %s", allDocIDs[0])
		if len(allDocIDs) > 1 {
			t.Logf("最后一个文档ID: %s", allDocIDs[len(allDocIDs)-1])
		}
	}
}

// 测试命令：go test -v -run TestBatchUpsertAsync ./internal/vectorstore/
func TestBatchUpsertAsync(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 创建 MilvusStore
	store, err := NewMilvusStore()
	if err != nil {
		t.Skipf("跳过测试，需要设置环境变量: %v", err)
		return
	}
	defer store.Close()

	// 创建文档解析器
	parser := ducument.NewFileParser()

	// 凡人修仙传文件路径
	testFile := "../../upload/凡人修仙传1.txt"
	if !fileExists(testFile) {
		// 尝试绝对路径
		absPath, _ := filepath.Abs(testFile)
		t.Logf("尝试绝对路径: %s", absPath)
		if !fileExists(absPath) {
			t.Skipf("跳过测试，文件不存在: %s (绝对路径: %s)", testFile, absPath)
			return
		}
		testFile = absPath // 使用绝对路径
	}

	t.Logf("开始处理文件: %s", testFile)

	// 解析文档 - 限制数量用于测试
	docs, err := parser.LoadDocuments(testFile)
	if err != nil {
		t.Fatalf("解析文档失败: %v", err)
	}

	// 限制文档数量用于测试
	maxDocs := 50
	if len(docs) > maxDocs {
		docs = docs[:maxDocs]
	}

	totalDocs := len(docs)
	t.Logf("文件解析完成，共 %d 个文档片段", totalDocs)

	if totalDocs == 0 {
		t.Fatalf("没有解析到任何文档片段")
	}

	// 测试异步分批入库
	batchSize := 10
	t.Logf("开始异步分批入库，共 %d 个文档片段，批次大小: %d", totalDocs, batchSize)

	result, err := store.BatchUpsertWithProgress(ctx, docs, batchSize)
	if err != nil {
		t.Fatalf("异步分批入库失败: %v", err)
	}

	// 验证结果
	t.Logf("入库结果:")
	t.Logf("  总文档数: %d", result.TotalDocs)
	t.Logf("  成功文档数: %d", result.SuccessDocs)
	t.Logf("  失败文档数: %d", result.FailedDocs)
	t.Logf("  成功率: %.2f%%", result.SuccessRate)

	if result.SuccessDocs == 0 {
		t.Fatalf("没有成功入库任何文档")
	}

	if result.SuccessRate < 80.0 {
		t.Logf("警告: 成功率较低 (%.2f%%)", result.SuccessRate)
	}

	// 显示错误信息
	if len(result.ErrorDocs) > 0 {
		t.Logf("错误信息:")
		for i, errMsg := range result.ErrorDocs {
			if i < 5 { // 只显示前5个错误
				t.Logf("  %s", errMsg)
			}
		}
		if len(result.ErrorDocs) > 5 {
			t.Logf("  ... 还有 %d 个错误", len(result.ErrorDocs)-5)
		}
	}
}

// 辅助函数：检查文件是否存在
func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	if err != nil {
		// 尝试相对路径
		_, err = os.Stat("./" + filename)
		return !os.IsNotExist(err)
	}
	return true
}
