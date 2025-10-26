# Bedrock Prompt Caching Demo

这个项目演示了如何在 Go 中使用 AWS Bedrock 访问 Claude Sonnet 4 模型，并对比使用和不使用 Prompt Caching 的差异。

## 功能特性

- 使用 AWS SDK for Go v2 调用 Bedrock Runtime API
- 对比三种场景：
  1. 不使用 Prompt Caching
  2. 使用 Prompt Caching（首次请求 - 创建缓存）
  3. 使用 Prompt Caching（第二次请求 - 命中缓存）

## Prompt Caching 的优势

1. **降低成本**：缓存命中时，输入 token 成本降低 90%
2. **提高响应速度**：减少重复处理大型上下文的时间
3. **适用场景**：
   - 长系统提示词
   - 大型文档或知识库
   - 多轮对话中的固定上下文

## 前置要求

- Go 1.21 或更高版本
- AWS 账户，并配置好凭证
- 在 us-east-1 区域有 Bedrock 模型访问权限

## 配置 AWS 凭证

确保已配置 AWS 凭证，可以通过以下方式之一：

```bash
# 方式 1: 使用 AWS CLI 配置
aws configure

# 方式 2: 设置环境变量
export AWS_ACCESS_KEY_ID=<your-access-key>
export AWS_SECRET_ACCESS_KEY=<your-secret-key>
export AWS_REGION=us-east-1
```

## 运行程序

```bash
go run main.go
```

## 输出示例

程序会显示三次调用的对比结果：

```
=== Test 1: WITHOUT Prompt Caching ===
Input Tokens: 1086
Cache Creation Tokens: 0
Cache Read Tokens: 0
Output Tokens: 540

=== Test 2: WITH Prompt Caching (First Request - Cache Creation) ===
Input Tokens: 18
Cache Creation Tokens: 1068
Cache Read Tokens: 0
Output Tokens: 659

=== Test 3: WITH Prompt Caching (Second Request - Cache Hit) ===
Input Tokens: 18
Cache Creation Tokens: 0
Cache Read Tokens: 1068
Output Tokens: 619
```

**关键观察**：
- **响应时间**：缓存命中时通常更快
- **Token 使用情况**：
  - `input_tokens`: 常规输入 token（未缓存部分）
  - `cache_creation_input_tokens`: 创建缓存的 token（首次）
  - `cache_read_input_tokens`: 从缓存读取的 token（命中时，成本降低 90%）
  - `output_tokens`: 输出 token
- **成本分析**：第三次请求使用缓存读取，成本大幅降低

## 关键代码说明

### 启用 Prompt Caching

在系统提示词中添加 `cache_control` 标记：

```go
System: []ContentBlock{
    {
        Type: "text",
        Text: systemContext,
        CacheControl: &CacheControl{
            Type: "ephemeral",
        },
    },
}
```

### 缓存生命周期

- 缓存有效期：5 分钟
- 缓存最小大小：1024 tokens
- 只有标记了 `cache_control` 的内容会被缓存

## 注意事项

- Prompt Caching 目前支持 Claude Sonnet 4 和其他 Claude 模型
- 缓存的内容必须至少 1024 tokens 才会生效
- 缓存在 5 分钟后过期
- 首次创建缓存的成本略高于常规输入，但后续命中时成本大幅降低（90% 折扣）
- 使用 inference profile ID 而不是直接的模型 ID

## 项目结构

```
.
├── main.go          # 主程序文件
├── go.mod           # Go 模块定义
├── go.sum           # 依赖校验和
└── README.md        # 项目文档
```
