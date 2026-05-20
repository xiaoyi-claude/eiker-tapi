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
- ✅ Session 会话管理（线程安全、自动过期）
- ✅ RAG (Retrieval Augmented Generation) 问答
- ✅ HTTP API 接口
- ✅ 中文关键词检索优化

### 运行模式
1. **test** - 简单的 API 测试
2. **chat** - 交互式命令行智能客服
3. **server** - HTTP API 服务模式

---

## 快速开始

### 1. 前置要求

- Go 1.26.0+
- Dapr v1.17.0+
- DeepSeek API Key

### 2. 安装 Dapr

```bash
# 初始化 Dapr
dapr init
```

### 3. 配置密钥

创建 `secrets/secrets.json` 文件：

```json
{
  "deepseek-api-key": "your-deepseek-api-key"
}
```

### 4. 准备知识库（可选）

将 DOCX 文档放入 `knowledgebase/` 目录，支持子目录递归扫描。

---

## 运行方式

### 测试模式

运行一个简单的 API 测试，验证 DeepSeek 集成是否正常：

```bash
dapr run --app-id eiker-ai ^
  --components-path ./dapr/components ^
  --config ./dapr/config.yaml ^
  -- go run ./cmd -mode test
```

**预期输出：**
```
== APP == 2026/05/20 14:30:00 DeepSeek response: Hello! How can I help you today?
```

### 智能客服命令行模式

交互式对话，支持流式输出和知识库检索：

```bash
dapr run --app-id eiker-ai ^
  --components-path ./dapr/components ^
  --config ./dapr/config.yaml ^
  -- go run ./cmd -mode chat
```

**常用命令：**
- `exit` / `quit` - 退出程序
- `new` - 开始新会话（清除历史记录）

**会话示例：**
```
=== Eiker AI 智能客服 ===
输入 'exit' 或 'quit' 退出
输入 'new' 开始新会话
========================

2026/05/20 14:30:00 Session ID: sess_a1b2c3d4e5f67890
你: 产品如何保修？
AI: 根据《产品保修政策》文档，我们的产品提供一年免费保修服务...

你: new
新会话已创建，Session ID: sess_b2c3d4e5f67890a1
你:
```

### HTTP API 服务模式

启动 HTTP 服务器，提供 REST API 接口：

```bash
dapr run --app-id eiker-ai ^
  --components-path ./dapr/components ^
  --config ./dapr/config.yaml ^
  -- go run ./cmd -mode server -addr :8080
```

**指定知识库目录：**
```bash
dapr run --app-id eiker-ai ^
  --components-path ./dapr/components ^
  --config ./dapr/config.yaml ^
  -- go run ./cmd -mode server -addr :8080 -kb ./knowledgebase
```

---

## HTTP API 文档

### POST /api/chat

发起对话请求，支持流式和非流式响应。

**请求体:**
```json
{
  "sessionId": "optional-session-id",
  "message": "你的问题",
  "stream": false
}
```

**字段说明：**
| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| sessionId | string | 否 | 会话 ID，不传则自动创建 |
| message | string | 是 | 用户消息，最大 4096 字符 |
| stream | boolean | 否 | 是否流式响应，默认 false |

---

#### 非流式响应 (stream=false)

**响应:**
```json
{
  "sessionId": "sess_a1b2c3d4e5f67890",
  "message": "AI 回答内容"
}
```

**示例:**
```bash
curl -X POST http://localhost:8080/api/chat ^
  -H "Content-Type: application/json" ^
  -d "{\"sessionId\":\"test123\",\"message\":\"你好\",\"stream\":false}"
```

---

#### 流式响应 (stream=true)

使用 SSE (Server-Sent Events) 协议，逐字返回内容。

**响应头:**
- `Content-Type: text/event-stream`
- `Cache-Control: no-cache`
- `Connection: keep-alive`
- `X-Session-ID: sess_a1b2c3d4e5f67890`

**事件流:**
```
data: {"sessionId":"sess_a1b2c3d4e5f67890"}

data: {"content":"你"}

data: {"content":"好"}

data: {"content":"，"}

data: {"content":"有"}

data: {"content":"什"}

data: {"content":"么"}

data: {"content":"可"}

data: {"content":"以"}

data: {"content":"帮"}

data: {"content":"助"}

data: {"content":"你"}

data: {"content":"的"}

data: {"content":"？"}

data: [DONE]
```

**示例:**
```bash
curl -X POST http://localhost:8080/api/chat ^
  -H "Content-Type: application/json" ^
  -d "{\"sessionId\":\"test123\",\"message\":\"你好\",\"stream\":true}"
```

---

### GET /health

健康检查接口。

**响应:**
```
OK
```

**状态码:** 200

**示例:**
```bash
curl http://localhost:8080/health
```

---

## 命令行参数

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `-mode` | 运行模式: test, chat, server | test |
| `-kb` | 知识库目录路径 | ./knowledgebase |
| `-addr` | HTTP 服务监听地址 | :8080 |

---

## 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| SECRET_STORE_NAME | Dapr 密钥存储名称 | eiker-secrets |
| DEEPSEEK_BASE_URL | DeepSeek API 基础 URL | https://api.deepseek.com |
| DEEPSEEK_MODEL | DeepSeek 模型名称 | deepseek-chat |

**使用示例:**
```bash
set DEEPSEEK_MODEL=deepseek-chat
dapr run --app-id eiker-ai ^
  --components-path ./dapr/components ^
  --config ./dapr/config.yaml ^
  -- go run ./cmd -mode server
```

---

## 配置说明

### Dapr 组件配置 (`dapr/components/secretstore.yaml`)

使用本地文件作为密钥存储：

```yaml
apiVersion: dapr.io/v1alpha1
kind: Component
metadata:
  name: eiker-secrets
spec:
  type: secretstores.local.file
  version: v1
  metadata:
  - name: secretsFile
    value: ./secrets/secrets.json
  - name: nestedSeparator
    value: ":"
```

### Dapr 配置 (`dapr/config.yaml`)

```yaml
apiVersion: dapr.io/v1alpha1
kind: Configuration
metadata:
  name: eiker-tapi-config
spec:
  tracing:
    samplingRate: "1"
```

---

## 知识库说明

### 支持的格式
- **DOCX**: Microsoft Word 文档格式
- 支持递归扫描子目录
- 支持文档表格内容提取
- 自动热加载（每 30 秒扫描一次）

### 文档格式建议
为了获得最佳的检索效果，建议：
1. 文档使用清晰的标题结构
2. 表格使用标准的 Word 表格格式
3. 文档内容尽量简洁明了
4. 避免使用复杂的格式和图片

### 搜索算法
- 关键词频率评分（出现次数 × 关键词长度）
- 中文 n-gram 分词（2-gram）
- 相关度排序，最多返回 3 个最相关文档
- 注入 System Prompt 时包含文档名和相关度分数

---

## 会话管理

- **Session ID**: 使用 `crypto/rand` 生成，格式：`sess_` + 16 字节十六进制
- **历史记录**: 最多保留 10 条消息
- **自动过期**: 30 分钟无活动自动清理
- **线程安全**: 使用 `sync.RWMutex` 保证并发安全

---

## 安全注意事项

1. **API Key 保护**: `secrets/` 目录已添加到 `.gitignore`，不会提交到仓库
2. **请求体限制**: 最大 1MB，防止恶意大请求
3. **消息长度限制**: 最大 4096 字符
4. **HTTPS**: 生产环境请使用 HTTPS 和身份验证

---

## 故障排查

### Dapr 相关

**问题: Dapr sidecar 无法启动**
```
解决: 确保已运行 dapr init，检查端口是否被占用
```

**问题: 无法获取 API Key**
```
解决: 检查 secrets/secrets.json 文件是否存在，格式是否正确
```

### 知识库相关

**问题: DOCX 文件无法解析**
```
解决: 确保文件是有效的 DOCX 格式（不是 .doc 或其他格式）
```

**问题: 知识库内容更新后未生效**
```
解决: 等待 30 秒自动热加载，或重启服务
```

### API 相关

**问题: 流式响应断开**
```
解决: 检查网络连接，确保 Nginx/反向代理支持 SSE 长连接
```

**问题: 中文检索效果差**
```
解决: 优化文档内容，使用更明确的关键词，增加文档长度
```

---

## 版本日志

### v3.1
- ✅ 补充完整的 README 和运行说明
- ✅ 新增 HTTP API 文档
- ✅ 新增故障排查指南

### v3.0
- ✅ 使用 crypto/rand 生成安全 Session ID
- ✅ 修复中文 Bigram UTF-8 编码问题
- ✅ 配置合理的 HTTP 服务器超时
- ✅ 增加请求体大小限制与输入校验
- ✅ 修复知识库加载失败时的一致性问题
- ✅ 修复 UTF-8 字节截断问题
- ✅ Context 与 resp.Body 读取联动
- ✅ 流式响应发送 Session ID
- ✅ 修复死代码和编码错误处理
- ✅ 知识库加载移到 runChat 和 runServer 内部
- ✅ 使用 sync.Map.LoadOrStore 保证原子性
- ✅ 改善搜索质量：频率评分、过滤短关键词、文档来源说明
- ✅ 热加载日志统一为 log.Printf

### v2.0
- ✅ 修复 os.Exit(0) 资源泄漏
- ✅ 修复 resp.Choices[0] 越界崩溃
- ✅ 增加配置有效性校验
- ✅ HTTP 响应 Body 增加 10MB 大小限制
- ✅ 移除不必要的 Zipkin 配置
- ✅ 新增智能客服功能，支持 DOCX 知识库

### v1.0
- ✅ Go 1.26.0 项目初始化
- ✅ Dapr v1.17.0 集成
- ✅ DeepSeek API 客户端实现
