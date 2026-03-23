# learn-cc-go

一个用 Go 写的最小 Anthropic CLI agent。

当前版本支持：

- 从 `.env` 读取 Anthropic 配置
- 启动一个交互式命令行会话
- 为模型设置顶层 `system prompt`
- 保留基础多轮对话历史

当前版本暂不包含真正的本地工具调用或 bash 执行能力，`system prompt` 里只是提示模型以 coding agent 的方式回答。

## 环境要求

- Go 1.24+
- 可用的 Anthropic API Key

## 配置

先复制示例配置：

```bash
cp .env.example .env
```

然后编辑 `.env`：

```env
ANTHROPIC_API_KEY=your_anthropic_api_key
ANTHROPIC_BASE_URL=https://api.anthropic.com
MODEL_ID=claude-opus-4-1-20250805
```

说明：

- `ANTHROPIC_API_KEY` 必填
- `ANTHROPIC_BASE_URL` 不填时，代码默认使用 `https://api.anthropic.com`
- `MODEL_ID` 不填时，代码会使用 SDK 默认设置的 `Claude Opus` 模型常量

`.env` 已被 `.gitignore` 忽略，不会进入 git。提交代码时请只提交 `.env.example`，不要提交真实密钥。

## 启动

直接运行：

```bash
go run main.go
```

如果想先编译再运行：

```bash
go build
./learn-cc-go
```

启动后会进入交互模式：

```text
learn-cc-go >>
```

输入问题后回车即可，输入以下任一内容可退出：

- `exit`
- `quit`
- `q`

## 项目结构

- `main.go`：程序入口、配置加载、system prompt 构造、消息循环
- `.env.example`：环境变量示例
- `.gitignore`：忽略敏感配置和本地生成文件

## 当前实现说明

这个项目目前是一个“最小可跑版本”：

- `system prompt` 使用 Anthropic Messages API 的顶层 `System` 字段传入
- 对话历史会把 assistant 返回追加回本地 `history`
- 输出目前只打印文本块内容

如果后续要把它变成真正的 agent，下一步一般是补这些能力：

- tool use
- bash / file 操作
- 更稳的输出解析
- 更完整的错误处理
