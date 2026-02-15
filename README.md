# TikHub Agent

一个基于 AI 的智能抖音数据分析工具，通过自然语言查询获取和分析抖音平台数据。

## ✨ 核心特性

- 🤖 **AI 驱动**: 集成 OpenRouter LLM，支持自然语言交互
- 🔧 **丰富工具集**: 121+ TikHub API 工具，覆盖抖音数据全场景
- 🎯 **智能链式执行**: 自动工具选择与多步骤任务编排
- 🚀 **现代技术栈**: Go + Next.js 14，性能与体验并重
- 📊 **智能数据展示**: 自动解析并优化显示复杂 JSON 数据
- 🎵 **字幕音频合成**: YouTube 视频字幕自动转语音（TTS），支持多语言

## 🏗️ 技术架构

### 后端 (Go)
- **框架**: Gin Web Framework
- **依赖注入**: Uber Fx
- **日志**: Zap
- **LLM 集成**: OpenRouter API
- **工具系统**: 基于 agentic 框架的可扩展工具链

### 前端 (Next.js 14)
- **框架**: Next.js 14 App Router
- **语言**: TypeScript (严格模式)
- **样式**: Tailwind CSS + 暗色主题
- **组件**: React Server Components + Client Components

## 📁 项目结构

```
.
├── internal/              # 应用核心代码
│   ├── bootstrap/        # 应用启动与装配
│   ├── config/           # 配置管理
│   ├── handler/          # HTTP 处理器
│   ├── server/           # 服务启动
│   ├── store/            # 数据持久化
│   ├── tikhub/           # TikHub 客户端与工具
│   └── workflow/         # 业务工作流
├── pkg/                   # 可复用包
│   ├── agentic/          # Agent 引擎
│   ├── chains/           # 链式执行抽象
│   ├── llm/              # LLM 客户端
│   └── tools/            # 通用工具实现
├── web/                   # Next.js 前端
│   ├── app/              # 页面与路由
│   ├── components/       # UI 组件
│   ├── lib/              # 工具函数
│   └── types/            # TypeScript 类型
└── configs/              # 配置文件
```

## 🚀 快速开始

### 1. 环境准备

```bash
# 克隆仓库
git clone https://github.com/zolagz/ytb2bili.git
cd tikhub-agent

# 配置环境变量
cp configs/.env.example configs/.env
```

### 2. 配置 `.env` 文件

```env
# LLM 配置 (OpenRouter)
LLM_API_KEY=sk-or-v1-xxxxx
LLM_BASE_URL=https://openrouter.ai/api/v1
LLM_MODEL=openai/gpt-4o-mini

# TikHub 配置
TIKHUB_API_KEY=your_tikhub_api_key
TIKHUB_BASE_URL=https://api.tikhub.io

# 服务配置
SERVER_PORT=8080
```

### 3. 启动后端服务

```bash
# 安装 Go 依赖
go mod download

# 运行后端
go run main.go
```

后端将在 `http://localhost:8080` 启动

### 4. 启动前端服务

```bash
# 进入前端目录
cd web

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端将在 `http://localhost:3000` 启动

### 5. 开始使用

访问 [http://localhost:3000/agent](http://localhost:3000/agent)，输入自然语言查询：

- "获取抖音品牌热搜榜"
- "分析最近热门的抖音内容"
- "查询抖音音乐榜单"
- "获取抖音直播热榜"

## 🔧 核心组件

### Agent Chain 执行流程

1. **接收查询**: 用户输入自然语言问题
2. **LLM 分析**: 理解意图并选择合适的工具
3. **工具执行**: 调用 TikHub API 获取数据
4. **结果处理**: 解析和格式化响应
5. **智能展示**: 前端优化数据呈现

### 工具注册机制

```go
// 使用 fx.Annotate 注册工具组
fx.Annotate(
    NewDouyinTools,
    fx.ResultTags(`group:"tools,flatten"`),
)

// Agent 自动注入所有工具
type Params struct {
    fx.In
    Tools []agentic.Tool `group:"tools"`
}
```

### API 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/agent/info` | 获取 Agent 信息和工具列表 |
| POST | `/api/agent/run` | 执行自然语言查询 |

## 🛠️ 开发指南

### YouTube 视频处理工作流

本项目包含完整的 YouTube 视频处理工作流，支持以下功能：

1. **视频下载**: 使用 yt-dlp 下载 YouTube 视频
2. **音频提取**: 使用 FFmpeg 提取音频轨道
3. **语音识别**: Bcut 转录生成字幕
4. **字幕翻译**: 支持微软翻译和 LLM 批量翻译
5. **🆕 字幕音频合成**: TTS 语音合成，为每条字幕生成音频

**配置示例**:

```bash
# 启用 LLM 翻译（可选）
LLM_TRANSLATION_ENABLED=true
LLM_TRANSLATION_SOURCE_LANG=en
LLM_TRANSLATION_TARGET_LANG=zh-Hans
LLM_TRANSLATION_BATCH_SIZE=25
LLM_TRANSLATION_MAX_WORKERS=3

# 启用字幕音频合成（可选）
TTS_ENABLED=true
TTS_BASE_URL=https://your-tts-service.com
TTS_APP_ID=your_app_id
TTS_APP_SECRET=your_app_secret
```

**详细文档**:
- [字幕音频合成完整文档](docs/TTS_SUBTITLE_AUDIO.md)
- [字幕音频合成快速开始](docs/TTS_QUICKSTART.md)
- [实现总结](TTS_IMPLEMENTATION_SUMMARY.md)

### 添加新工具

1. 在 `internal/tikhub/` 定义工具函数
2. 实现 `agentic.Tool` 接口
3. 在 `module.go` 中使用 `fx.Annotate` 注册

### 扩展 Agent Chain

编辑 `pkg/chains/agent_chain.go`：

```go
// 自定义系统提示
func (c *AgentChain) buildSystemPrompt() string {
    // 添加你的领域知识
}

// 自定义工具执行逻辑
func (c *AgentChain) executeTool(ctx context.Context, action Action) (string, error) {
    // 添加预处理/后处理逻辑
}
```

### 前端组件开发

遵循 Next.js 14 最佳实践：

- Server Components 用于数据获取
- Client Components 用于交互
- 文件放置在 `web/components/`
- 使用 TypeScript 严格模式

## 📊 使用示例

### 查询品牌热搜榜

**输入**: "获取抖音品牌热搜榜"

**LLM 推理**:
```json
{
  "thought": "用户想查看品牌热搜榜，我应该使用 douyin_app_v3_fetch_brand_hot_search_list 工具",
  "tool": "douyin_app_v3_fetch_brand_hot_search_list",
  "input": {
    "board_type": "0"
  }
}
```

**返回数据**:
- 13 个热门品牌类别
- 实时热度数据
- Banner 图片链接

## ⚙️ 配置说明

### 超时配置

- 前端请求超时: 120 秒
- 后端执行超时: 90 秒
- LLM 调用超时: 继承 context

### 日志级别

```env
LOG_LEVEL=info  # debug, info, warn, error
```

## 🧪 测试

```bash
# 测试工具注册
go run test_tools.go

# 测试 API
curl http://localhost:8080/api/agent/info

# 测试查询
curl -X POST http://localhost:8080/api/agent/run \
  -H "Content-Type: application/json" \
  -d '{"query": "获取抖音热搜榜"}'
```

## 📝 许可证

[MIT License](LICENSE)

## 📚 完整文档

### 核心文档
- **[部署指南](DEPLOYMENT_GUIDE.md)** - 一体化部署与前后分离部署详解
- **[项目结构](docs/PROJECT_STRUCTURE.md)** - 目录结构与代码组织规范
- **[文档索引](docs/INDEX.md)** - 所有文档的快速导航

### 功能模块
- [Firebase 集成](docs/FIREBASE_QUICKSTART.md) - Firebase 配置与使用
- [支付系统](docs/PAYMENT_QUICKSTART.md) - 支付功能集成
- [LLM 翻译](docs/LLM_TRANSLATION_QUICKSTART.md) - AI 翻译配置
- [TTS 语音合成](docs/TTS_QUICKSTART.md) - 字幕转语音
- [更多文档](docs/INDEX.md) - 完整文档列表

### 快速命令
```bash
# 查看所有命令
make help

# 前后分离开发
make dev              # 后端（终端1）
make web-dev          # 前端（终端2）

# 一体化部署
make build            # 构建生产版本（包含前端）
./ytb2bili            # 运行

# 多平台构建
make build-all        # 构建所有平台
```

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📮 联系方式

- GitHub: [@difyz9](https://github.com/difyz9)
- 项目链接: [https://github.com/zolagz/ytb2bili](https://github.com/zolagz/ytb2bili)
