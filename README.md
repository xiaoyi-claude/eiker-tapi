# eiker-tapi (eiker-third-api)

Eiker AI 服务，基于 Dapr 和 DeepSeek API 构建的智能客服系统。

## 技术栈

- **Go**: 1.26.0
- **Dapr**: v1.17.0
- **DeepSeek API**: 官方 API

## 项目结构

```
eiker-tapi/
├── cmd/
│   └── main.go                    # 程序入口
├── internal/
│   ├── config/
│   │   └── config.go              # 配置管理
│   ├── deepseek/
│   │   └── client.go              # DeepSeek API 客户端（支持流式）
│   ├── knowledgebase/
│   │   └── docx_loader.go         # DOCX 知识库加载器
│   └── session/
│       └── session.go             # Session 会话管理
├── dapr/
│   ├── components/
│   │   └── secretstore.yaml       # Dapr 密钥存储组件
│   └── config.yaml                # Dapr 配置
├── secrets/
│   └── secrets.json               # 本地密钥文件（不提交到 git）
├── knowledgebase/                 # DOCX 知识库目录
├── go.mod
├── go.sum
└── .gitignore
```

## 功能特性

### 核心功能
- ✅ DeepSeek API 集成（支持流式输出）
- ✅ 本地 DOCX 知识库（递归扫描、表格提取、热加载）
- ✅ Session 会话管理（自动过期清理）
- ✅ RAG (Retrieval Augmented Generation) 问答
- ✅ HTTP API 接口
- ✅ 中文关键词检索优化

### 运行模式
1. **test** - 简单的 API 测试
2. **chat** - 交互式命令行智能客服
3. **server** - HTTP API 服务模式

## 快速开始

### 1. 前置要求

- Go 1.26.0+
- Dapr v1.17.0+
- DeepSeek API Key

### 2. 配置密钥

创建 `secrets/secrets.json` 文件：

```json
{
  "deepseek-api-key": "your-deepseek-api-key"
}
```

### 3. 运行

```bash
# 测试模式
dapr run --app-id eiker-ai --components-path ./dapr/components --config ./dapr/config.yaml -- go run ./cmd -mode test

# 智能客服命令行模式
dapr run --app-id eiker-ai --components-path ./dapr/components --config ./dapr/config.yaml -- go run ./cmd -mode chat

# HTTP API 服务模式
dapr run --app-id eiker-ai --components-path ./dapr/components --config ./dapr/config.yaml -- go run ./cmd -mode server -addr :8080
```

## HTTP API

### POST /api/chat

发起对话请求。

**请求体:**
```json
{
  "sessionId": "optional-session-id",
  "message": "你的问题",
  "stream": false
}
```

**响应 (非流式):**
```json
{
  "sessionId": "sess_xxx",
  "message": "AI 回答内容"
}
```

**响应 (流式, SSE):**
```
data: {"content":"你"}

data: {"content":"好"}

data: [DONE]
```

### GET /health

健康检查。

**响应:**
```
OK
```

## 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| SECRET_STORE_NAME | Dapr 密钥存储名称 | eiker-secrets |
| DEEPSEEK_BASE_URL | DeepSeek API 基础 URL | https://api.deepseek.com |
| DEEPSEEK_MODEL | DeepSeek 模型名称 | deepseek-chat |

## 优化日志

### v3.0 (当前版本)
- ✅ 补充 Dapr secretstore 组件配置
- ✅ 修复中文关键词检索失效（n-gram 分词）
- ✅ 修复 log.Fatalf 绕过 defer（使用 error 返回）
- ✅ 修复 context 变量名遮蔽
- ✅ 统一对话历史截断逻辑（Session 层统一管理）
- ✅ 完善 DOCX 表格内容提取
- ✅ 暴露 HTTP API 接口
- ✅ 增加 Session 会话管理（线程安全、自动过期）
- ✅ 知识库目录递归支持/热加载
- ✅ 支持流式输出（SSE）

### v2.0
- ✅ 修复 `os.Exit(0)` 绕过 defer 的资源泄漏问题
- ✅ 修复 `resp.Choices[0]` 越界崩溃，增加边界检查
- ✅ 增加配置有效性校验，启动时快速失败
- ✅ HTTP 响应 Body 增加 10MB 大小限制
- ✅ 移除不必要的 Zipkin 配置
- ✅ 新增智能客服功能，支持 DOCX 知识库
