# KB Chat - 知识库聊天系统

基于 Go 和 Milvus 向量数据库的 RAG（检索增强生成）聊天系统。

## 功能特性

- 🤖 **智能对话**：基于 LLM 的智能问答
- 📚 **知识库检索**：使用向量相似度搜索相关文档
- 🔍 **语义搜索**：支持自然语言查询
- 💾 **向量存储**：使用 Milvus 向量数据库
- 🔧 **模块化设计**：易于扩展和维护

## 技术栈

- **后端**：Go + Gin
- **向量数据库**：Milvus
- **嵌入模型**：BAAI/bge-m3 (硅基流动)
- **LLM**：DeepSeek (硅基流动)
- **容器化**：Docker + Docker Compose

## 快速开始

### 1. 环境准备

确保已安装以下软件：
- Go 1.21+
- Docker
- Docker Compose

### 2. 配置环境变量

复制并编辑环境变量文件：

```bash
cp .env.example .env
```

编辑 `.env` 文件，配置必要的 API 密钥和参数。

### 3. 启动 Milvus 向量数据库

使用 Docker Compose 启动 Milvus：

```bash
# 启动 Milvus 服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f milvus
```

### 4. 验证 Milvus 服务

检查 Milvus 是否正常运行：

```bash
# 检查健康状态
curl http://localhost:9091/healthz

# 访问管理界面
# 打开浏览器访问: http://localhost:3000
```

### 5. 运行应用

```bash
# 安装依赖
go mod tidy

# 运行应用
go run .

# 或构建后运行
go build -o kbchat
./kbchat
```

## 服务端口

| 服务 | 端口 | 说明 |
|------|------|------|
| Milvus gRPC | 19530 | 向量数据库 API |
| Milvus HTTP | 9091 | 健康检查和监控 |
| Attu 管理界面 | 3000 | Web 管理界面 |

## 环境变量说明

### Milvus 配置
```bash
MILVUS_ADDR=localhost:19530          # Milvus 服务地址
MILVUS_USERNAME=                     # 用户名（可选）
MILVUS_PASSWORD=                     # 密码（可选）
MILVUS_COLLECTION=eino_collection    # 集合名称
```

### LLM 配置
```bash
SILICONCLOUD_API_KEY=your_api_key    # 硅基流动 API 密钥
SILICONCLOUD_API_BASE=https://api.deepseek.com
LLM_MODEL=deepseek-chat
```

### 嵌入模型配置
```bash
EMBEDDING_API_KEY=your_api_key       # 嵌入模型 API 密钥
EMBEDDING_API_BASE=https://api.siliconflow.cn/v1
EMBEDDING_MODEL=BAAI/bge-m3
```

## 常用命令

### Docker Compose 操作

```bash
# 启动服务
docker-compose up -d

# 停止服务
docker-compose down

# 重启服务
docker-compose restart

# 查看日志
docker-compose logs -f

# 完全清理（删除数据）
docker-compose down -v
```

### 应用操作

```bash
# 运行测试
go test ./...

# 格式化代码
go fmt ./...

# 构建应用
go build -o kbchat

# 运行特定测试
go test -v -run TestNewEmbedder ./internal/embedding/
```

## 项目结构

```
kbchat/
├── cmd/                    # 应用入口
├── internal/              # 内部包
│   ├── agent/            # 智能代理
│   ├── config/           # 配置管理
│   ├── embedding/        # 嵌入模型
│   ├── llms/            # 大语言模型
│   ├── vectorstore/     # 向量存储
│   └── logger/          # 日志管理
├── pkg/                  # 公共包
├── upload/              # 上传文件
├── docker-compose.yml   # Docker 编排
└── README.md           # 项目说明
```

## 故障排除

### Milvus 连接问题

1. 检查服务是否启动：
   ```bash
   docker-compose ps
   ```

2. 检查端口是否被占用：
   ```bash
   lsof -i :19530
   ```

3. 查看详细日志：
   ```bash
   docker-compose logs milvus
   ```

### 应用启动问题

1. 检查环境变量：
   ```bash
   go run . --help
   ```

2. 检查依赖：
   ```bash
   go mod tidy
   ```

## 开发指南

### 添加新的向量存储

1. 在 `internal/vectorstore/` 下创建新的存储实现
2. 实现 `VectorStore` 接口
3. 在配置中添加相应的环境变量

### 添加新的嵌入模型

1. 在 `internal/embedding/` 下创建新的嵌入实现
2. 实现 `Embedder` 接口
3. 更新配置管理

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！
