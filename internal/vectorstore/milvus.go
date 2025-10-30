package vectorstore

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/arkin-developer/kbchat/internal/config"
	"github.com/arkin-developer/kbchat/internal/embedding"
	"github.com/arkin-developer/kbchat/internal/logger"
	milvusidx "github.com/cloudwego/eino-ext/components/indexer/milvus"
	milvusrt "github.com/cloudwego/eino-ext/components/retriever/milvus"
	"github.com/cloudwego/eino/schema"
	milvus "github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

type Config struct {
	Address        string
	Username       string
	Password       string
	Collection     string
	Partitions     []string
	VectorField    string
	OutputFields   []string
	MetricType     entity.MetricType
	TopK           int
	ScoreThreshold float64
}

// MilvusStore 封装 Milvus 的写入与检索能力。
type MilvusStore struct {
	client    milvus.Client
	embedder  *embedding.Embedder
	indexer   *milvusidx.Indexer
	retriever *milvusrt.Retriever
}

// NewMilvusStore 创建 MilvusStore。
func NewMilvusStore() (*MilvusStore, error) {
	ctx := context.Background()

	// 从配置获取参数
	address := config.App.MilvusAddress
	if address == "" {
		address = "localhost:19530"
	}
	username := config.App.MilvusUsername
	password := config.App.MilvusPassword
	collection := config.App.MilvusCollection
	if collection == "" {
		collection = "eino_collection"
	}

	// 创建嵌入器
	embedder, err := embedding.NewEmbedder()
	if err != nil {
		return nil, err
	}

	// 创建 Milvus 客户端
	cli, err := milvus.NewClient(ctx, milvus.Config{
		Address:  address,
		Username: username,
		Password: password,
	})
	if err != nil {
		return nil, err
	}

	// 检查并删除现有集合（如果存在且 schema 不匹配）
	hasCollection, err := cli.HasCollection(ctx, collection)
	if err != nil {
		_ = cli.Close()
		return nil, err
	}
	if hasCollection {
		// 删除现有集合
		err = cli.DropCollection(ctx, collection)
		if err != nil {
			_ = cli.Close()
			return nil, err
		}
	}

	// 创建 Indexer - eino 会自动创建集合和索引
	// 使用 eino-ext 的默认字段配置

	// 使用 eino-ext 的默认 DocumentConverter

	// 创建自定义字段配置，使用浮点向量
	fields := []*entity.Field{
		entity.NewField().
			WithName("id").
			WithDescription("document id").
			WithIsPrimaryKey(true).
			WithDataType(entity.FieldTypeVarChar).
			WithMaxLength(255),
		entity.NewField().
			WithName("vector").
			WithDescription("document vector").
			WithIsPrimaryKey(false).
			WithDataType(entity.FieldTypeFloatVector).
			WithDim(1024), // BAAI/bge-m3 模型的维度
		entity.NewField().
			WithName("content").
			WithDescription("document content").
			WithIsPrimaryKey(false).
			WithDataType(entity.FieldTypeVarChar).
			WithMaxLength(65535),
		entity.NewField().
			WithName("metadata").
			WithDescription("document metadata").
			WithIsPrimaryKey(false).
			WithDataType(entity.FieldTypeVarChar).
			WithMaxLength(65535),
	}

	// 自定义 DocumentConverter 来处理 float32 向量
	documentConverter := func(ctx context.Context, docs []*schema.Document, vectors [][]float64) ([]interface{}, error) {
		rows := make([]interface{}, 0, len(docs))
		for i, doc := range docs {
			// 转换 float64 到 float32
			vector := make([]float32, len(vectors[i]))
			for j, v := range vectors[i] {
				vector[j] = float32(v)
			}

			// 序列化 metadata
			metadataBytes, err := json.Marshal(doc.MetaData)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal metadata: %w", err)
			}

			// 创建行数据
			row := map[string]interface{}{
				"id":       doc.ID,
				"content":  doc.Content,
				"vector":   vector,
				"metadata": string(metadataBytes),
			}
			rows = append(rows, row)
		}
		return rows, nil
	}

	idx, err := milvusidx.NewIndexer(ctx, &milvusidx.IndexerConfig{
		Client:            cli,
		Embedding:         embedder.GetEmbedder(),
		Collection:        collection,
		Fields:            fields,
		MetricType:        "COSINE", // 明确设置 COSINE 距离
		DocumentConverter: documentConverter,
	})
	if err != nil {
		_ = cli.Close()
		return nil, err
	}

	// 创建 Retriever - 使用 eino-ext 的默认配置

	rt, err := milvusrt.NewRetriever(ctx, &milvusrt.RetrieverConfig{
		Client:         cli,
		Collection:     collection,
		VectorField:    "vector",
		OutputFields:   []string{"id", "content", "metadata"},
		MetricType:     "COSINE", // 与 Indexer 保持一致
		TopK:           5,
		ScoreThreshold: 2000, // 设置一个更大的阈值，远大于 radius
		Embedding:      embedder.GetEmbedder(),
	})
	if err != nil {
		_ = cli.Close()
		return nil, err
	}

	return &MilvusStore{
		client:    cli,
		embedder:  embedder,
		indexer:   idx,
		retriever: rt,
	}, nil
}

// Close 关闭底层客户端连接。
func (s *MilvusStore) Close() error {
	return s.client.Close()
}

// Upsert 写入或更新文档
// Upsert 写入或更新文档。
func (s *MilvusStore) Upsert(ctx context.Context, docs []*schema.Document) ([]string, error) {
	return s.indexer.Store(ctx, docs)
}

// Search 检索相关文档
// Search 检索相关文档。
func (s *MilvusStore) Search(ctx context.Context, query string, topK int) ([]*schema.Document, error) {
	// 直接使用 Milvus SDK 进行搜索，避免 eino-ext 的向量类型问题
	// 1. 将查询文本转换为向量
	queryVectors, err := s.embedder.EmbedStrings(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	// 2. 转换 float64 到 float32
	queryVector := make([]float32, len(queryVectors[0]))
	for i, v := range queryVectors[0] {
		queryVector[i] = float32(v)
	}

	// 3. 执行搜索
	collection := config.App.MilvusCollection
	if collection == "" {
		collection = "eino_collection"
	}

	// 创建搜索参数 - 使用 HNSW 搜索参数
	sp, err := entity.NewIndexHNSWSearchParam(10) // ef=10
	if err != nil {
		return nil, fmt.Errorf("failed to create search param: %w", err)
	}

	// 执行搜索
	searchResults, err := s.client.Search(ctx, collection, []string{}, "", []string{"id", "content", "metadata"},
		[]entity.Vector{entity.FloatVector(queryVector)}, "vector", entity.COSINE, topK, sp)
	if err != nil {
		return nil, fmt.Errorf("failed to search: %w", err)
	}

	// 4. 转换结果
	var docs []*schema.Document
	for _, result := range searchResults {
		for i := 0; i < result.ResultCount; i++ {
			// 获取字段数据
			idField := result.Fields[0].(*entity.ColumnVarChar)
			contentField := result.Fields[1].(*entity.ColumnVarChar)
			metadataField := result.Fields[2].(*entity.ColumnVarChar)

			// 解析 metadata
			var metadata map[string]interface{}
			metadataStr, _ := metadataField.Get(i)
			if err := json.Unmarshal([]byte(metadataStr.(string)), &metadata); err != nil {
				metadata = make(map[string]interface{})
			}

			idStr, _ := idField.Get(i)
			contentStr, _ := contentField.Get(i)
			doc := &schema.Document{
				ID:       idStr.(string),
				Content:  contentStr.(string),
				MetaData: metadata,
			}
			docs = append(docs, doc)
		}
	}

	return docs, nil
}

// SearchWithScore 带分数的检索
// SearchWithScore 带分数的检索。
func (s *MilvusStore) SearchWithScore(ctx context.Context, query string, topK int) ([]*schema.Document, error) {
	// 使用与 Search 相同的实现，Milvus SDK 会返回相似度分数
	// 注意：当前实现不返回分数，但可以扩展来包含分数信息
	return s.Search(ctx, query, topK)
}

// EmbedTexts 文本向量化
// EmbedTexts 文本向量化。
func (s *MilvusStore) EmbedTexts(ctx context.Context, texts []string) ([][]float64, error) {
	return s.embedder.EmbedStrings(ctx, texts)
}

// GetInfo 获取存储信息
// GetInfo 获取存储信息。
func (s *MilvusStore) GetInfo() map[string]interface{} {
	return map[string]interface{}{
		"client_ready":    s.client != nil,
		"embedder_ready":  s.embedder.GetEmbedder() != nil,
		"indexer_ready":   s.indexer != nil,
		"retriever_ready": s.retriever != nil,
	}
}

// BatchUpsertResult 分批入库结果
type BatchUpsertResult struct {
	TotalDocs   int      `json:"total_docs"`
	SuccessDocs int      `json:"success_docs"`
	FailedDocs  int      `json:"failed_docs"`
	SuccessRate float64  `json:"success_rate"`
	ErrorDocs   []string `json:"error_docs,omitempty"`
	Duration    string   `json:"duration"`
}

// BatchUpsertAsync 异步分批入库文档。
// docs: 要入库的文档列表
// batchSize: 每批处理的文档数量，默认10
// progressCallback: 进度回调函数，参数为 (当前进度百分比, 已处理数量, 总数量)
func (s *MilvusStore) BatchUpsertAsync(ctx context.Context, docs []*schema.Document, batchSize int, progressCallback func(float64, int, int)) (*BatchUpsertResult, error) {
	if len(docs) == 0 {
		return &BatchUpsertResult{}, nil
	}

	if batchSize <= 0 {
		batchSize = 10 // 默认批次大小
	}

	totalDocs := len(docs)
	totalBatches := (totalDocs + batchSize - 1) / batchSize

	logger.Info("开始异步分批入库",
		"total_docs", totalDocs,
		"batch_size", batchSize,
		"total_batches", totalBatches)

	var (
		successCount int
		failedCount  int
		errorDocs    []string
		mu           sync.Mutex
		wg           sync.WaitGroup
	)

	// 创建带缓冲的通道来控制并发
	semaphore := make(chan struct{}, 3) // 最多3个并发批次

	for batchIndex := 0; batchIndex < totalBatches; batchIndex++ {
		start := batchIndex * batchSize
		end := start + batchSize
		if end > totalDocs {
			end = totalDocs
		}

		batchDocs := docs[start:end]
		batchNum := batchIndex + 1

		wg.Add(1)
		go func(batchDocs []*schema.Document, batchNum int) {
			defer wg.Done()

			// 获取信号量
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// 执行批次入库
			docIDs, err := s.Upsert(ctx, batchDocs)

			mu.Lock()
			if err != nil {
				failedCount += len(batchDocs)
				errorDocs = append(errorDocs, fmt.Sprintf("批次 %d 失败: %v", batchNum, err))
				logger.Error("批次入库失败",
					"batch_num", batchNum,
					"batch_size", len(batchDocs),
					"error", err)
			} else {
				successCount += len(docIDs)
				logger.Info("批次入库成功",
					"batch_num", batchNum,
					"batch_size", len(batchDocs),
					"success_count", len(docIDs))
			}
			mu.Unlock()

			// 计算并报告进度
			processed := successCount + failedCount
			progress := float64(processed) / float64(totalDocs) * 100

			// 每1%打印一次进度
			if int(progress) != int(float64(processed-1)/float64(totalDocs)*100) {
				logger.Info("入库进度",
					"progress", fmt.Sprintf("%.1f%%", progress),
					"processed", processed,
					"total", totalDocs,
					"success", successCount,
					"failed", failedCount)
			}

			// 调用进度回调
			if progressCallback != nil {
				progressCallback(progress, processed, totalDocs)
			}
		}(batchDocs, batchNum)
	}

	// 等待所有批次完成
	wg.Wait()

	// 计算最终结果
	successRate := float64(successCount) / float64(totalDocs) * 100

	result := &BatchUpsertResult{
		TotalDocs:   totalDocs,
		SuccessDocs: successCount,
		FailedDocs:  failedCount,
		SuccessRate: successRate,
		ErrorDocs:   errorDocs,
	}

	logger.Info("异步分批入库完成",
		"total_docs", result.TotalDocs,
		"success_docs", result.SuccessDocs,
		"failed_docs", result.FailedDocs,
		"success_rate", fmt.Sprintf("%.2f%%", result.SuccessRate))

	return result, nil
}

// BatchUpsertWithProgress 带进度打印的分批入库（简化版本）
// BatchUpsertWithProgress 带进度打印的分批入库（简化版）。
func (s *MilvusStore) BatchUpsertWithProgress(ctx context.Context, docs []*schema.Document, batchSize int) (*BatchUpsertResult, error) {
	return s.BatchUpsertAsync(ctx, docs, batchSize, func(progress float64, processed, total int) {
		// 每1%打印一次进度
		if int(progress) != int(float64(processed-1)/float64(total)*100) {
			fmt.Printf("入库进度: %.1f%% (%d/%d)\n", progress, processed, total)
		}
	})
}
