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
│   └── main.go              # 程序入口
├── internal/
│   ├── config/
│   │   └── config.go        # 配置管理
│   ├── deepseek/
│   │   └── client.go        # DeepSeek API 客户端
│   └── knowledgebase/
│       └── docx_loader.go   # DOCX 知识库加载器
├── dapr/
│   ├── components/
│   │   └── secretstore.yaml # Dapr 密钥存储组件
│   └── config.yaml          # Dapr 配置
├── secrets/
│   └── secrets.json         # 本地密钥文件（不提交到 git）
├── knowledgebase/           # DOCX 知识库目录
├── go.mod
├── go.sum
└── .gitignore
```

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

使用 Dapr 运行程序：

```bash
# 运行简单测试
dapr run --app-id eiker-ai --components-path ./dapr/components --config ./dapr/config.yaml -- go run ./cmd

# 运行智能客服
dapr run --app-id eiker-ai --components-path ./dapr/components --config ./dapr/config.yaml -- go run ./cmd -mode chat
```

### 4. 智能客服模式

将 DOCX 文档放入 `knowledgebase/` 目录，然后运行：

```bash
dapr run --app-id eiker-ai --components-path ./dapr/components --config ./dapr/config.yaml -- go run ./cmd -mode chat -kb ./knowledgebase
```

然后在控制台输入问题，系统会基于知识库内容回答。

## 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| SECRET_STORE_NAME | Dapr 密钥存储名称 | eiker-secrets |
| DEEPSEEK_BASE_URL | DeepSeek API 基础 URL | https://api.deepseek.com |
| DEEPSEEK_MODEL | DeepSeek 模型名称 | deepseek-chat |

## 优化说明

### v2.0 (当前版本)
- ✅ 修复 `os.Exit(0)` 绕过 defer 的资源泄漏问题
- ✅ 修复 `resp.Choices[0]` 越界崩溃，增加边界检查
- ✅ 增加配置有效性校验，启动时快速失败
- ✅ HTTP 响应 Body 增加 10MB 大小限制
- ✅ 移除不必要的 Zipkin 配置
- ✅ 新增智能客服功能，支持 DOCX 知识库
