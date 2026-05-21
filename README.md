# BinaryGuard - 二进制安全静态分析工具

面向 C++/Rust 开发者的底层二进制安全静态分析工具链。

## 模块架构

```
BinaryGuard/
├── binary-extractor/      # Rust 模块 - 多格式二进制解析
│   └── src/               # 符号表、DWARF 调试信息提取
├── dependency-analyzer/   # Go 模块 - 依赖图分析引擎
│   └── cmd/               # CLI 调度核心
├── report-renderer/       # Python 模块 - 报告生成
│   └── binaryguard_renderer/
├── Makefile               # 统一构建入口
└── go.work                # Go 工作区配置
```

## 功能特性

### 1. binary-extractor (Rust)
- 跨平台解析：Linux (ELF)、macOS (Mach-O)、Windows (PE)
- 提取符号表（Symbol Table）
- 解析 DWARF 调试信息
- 管道化符号流输出

### 2. dependency-analyzer (Go)
- CLI 调度核心，协调多模块工作流
- 构建符号调用依赖图
- 检测内联函数代码膨胀
- 发现动态库符号命名空间冲突

### 3. report-renderer
- 终端富文本输出（Rich CLI）
- 交互式 ASCII 树状图
- 带时间戳的 HTML 关系图谱导出

## 快速开始

```bash
# 构建所有模块
make build

# 分析二进制文件
./build/binaryguard analyze ./target/binary

# 启用二进制体积削减预估 (Tree-Shaking Simulation)
./build/binaryguard analyze --predict-strip ./target/binary

# 导出 HTML 报告
./build/binaryguard analyze --format html ./target/binary

# 使用 Python 渲染器输出富文本报告
./build/binaryguard analyze --format json ./target/binary | binaryguard-render
```
