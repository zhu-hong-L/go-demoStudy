# Todo-CLI

一个功能丰富的命令行任务管理工具，使用 Go 语言开发，支持彩色显示、JSON 存储和多种任务管理功能。

## ✨ 特性

- ✅ **任务管理**: 添加、删除、查看、切换完成状态
- 🎨 **彩色显示**: 使用彩色表格展示任务，支持优先级和状态标识
- 📊 **智能过滤**: 按完成状态、优先级筛选任务
- 📅 **截止日期**: 支持设置和显示任务截止时间
- 💾 **持久化存储**: JSON 格式存储，数据安全可靠
- 🔒 **并发安全**: 内置互斥锁保护，支持多线程操作
- 📈 **统计信息**: 实时显示任务统计和逾期提醒

## 🚀 快速开始

### 安装

1. 确保已安装 Go 1.25+ 环境
2. 克隆项目：
```bash
git clone <repository-url>
cd todo-cli
```

3. 安装依赖：
```bash
go mod tidy
```

### 构建

```bash
# 构建 CLI 版本
go build -o todo cmd/cli/app.go

# 或直接运行
go run cmd/cli/app.go
```

## 📖 使用指南

### 基本命令

```bash
# 添加任务
todo add "学习 Go 语言" --priority high --deadline 2024-12-31

# 列出所有任务
todo list --all

# 列出未完成任务
todo list --pending

# 列出已完成任务
todo list --completed

# 标记任务完成
todo complete 1

# 删除任务
todo delete 1
```

### 命令详情

#### 添加任务 (`add`)
```bash
todo add <任务内容> [选项]

选项：
  --content, -c      任务内容 (必需)
  --priority, -p    优先级 (high/medium/low, 默认: medium)
  --deadline, -d    截止日期 (yyyy-mm-dd)
```

#### 列出任务 (`list`)
```bash
todo list [选项]

选项：
  --all, -a         显示所有任务
  --completed, -c   只显示已完成任务
  --pending, -p     只显示未完成任务
```

#### 切换完成状态 (`complete`)
```bash
todo complete <任务ID>
```

#### 删除任务 (`delete`)
```bash
todo delete <任务ID>
```

## 🏗️ 项目结构

```
todo-cli/
├── main.go                 # 主程序入口
├── cmd/
│   └── cli/
│       └── app.go          # CLI 应用实现
├── pkg/
│   ├── models/
│   │   ├── task.go         # 任务模型定义
│   │   └── task_test.go    # 模型单元测试
│   ├── manager/
│   │   ├── task_manager.go # 任务管理器
│   │   └── task_manager_test.go
│   ├── storage/
│   │   ├── interface.go    # 存储接口
│   │   └── json_storage.go # JSON 存储实现
│   └── utils/
│       ├── helpers.go      # 工具函数
│       └── display.go      # 显示工具
├── data/
│   └── tasks.json          # 任务数据文件
├── go.mod                  # 模块依赖
└── README.md              # 项目文档
```

## 🔧 核心模块

### 任务模型 (models)
- `Task`: 任务数据结构
- `TaskList`: 任务列表操作
- 支持 ID 自动分配、创建时间记录

### 任务管理器 (manager)
- 线程安全的任务操作
- 支持过滤和搜索
- 与存储层解耦

### 存储层 (storage)
- 接口化设计，易于扩展
- JSON 文件存储
- 原子写入，数据安全

### 显示工具 (utils)
- 彩色表格输出
- 智能统计信息
- 文本截断和格式化

## 🧪 测试

项目包含完整的单元测试：

```bash
# 运行所有测试
go test ./...

# 运行特定包测试
go test ./pkg/models
go test ./pkg/manager
```

## 📊 数据格式

任务数据以 JSON 格式存储：

```json
[
  {
    "id": 1,
    "content": "学习 Go 语言",
    "priority": "high",
    "deadline": "2024-12-31T00:00:00Z",
    "completed": false,
    "create_time": "2024-01-15 10:30:00"
  }
]
```

## 🔄 开发指南

### 添加新功能

1. **扩展模型**: 在 `pkg/models/task.go` 中添加新字段
2. **实现业务逻辑**: 在 `pkg/manager/task_manager.go` 中添加方法
3. **添加存储支持**: 在存储接口中定义新方法
4. **更新 CLI**: 在 `cmd/cli/app.go` 中添加命令
5. **编写测试**: 确保新功能有完整的测试覆盖

### 扩展存储方式

实现 `storage.Storage` 接口即可支持新的存储后端：

```go
type Storage interface {
    Save(tasks []models.Task) error
    Load() ([]models.Task, error)
}
```

## 🐛 故障排除

### 常见问题

**Q: 任务列表为空？**
A: 检查 `data/tasks.json` 文件是否存在且格式正确

**Q: 彩色显示不工作？**
A: 确保终端支持 ANSI 颜色代码

**Q: 文件权限错误？**
A: 确保对 `data/` 目录有读写权限

### 调试模式

设置环境变量查看详细日志：
```bash
export TODO_DEBUG=1
todo list
```

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

### 开发规范

1. 遵循 Go 代码规范
2. 添加适当的单元测试
3. 更新相关文档
4. 确保向后兼容性

## 📄 许可证

MIT License

## 🙏 致谢

- [urfave/cli](https://github.com/urfave/cli) - 优秀的 CLI 框架
- [fatih/color](https://github.com/fatih/color) - 终端颜色库

---

**Happy Coding! 🎉**
