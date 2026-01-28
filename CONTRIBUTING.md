# 贡献指南

感谢您有兴趣为 MemSelf 做出贡献！本指南将帮助您了解如何参与该项目。

## 开发环境设置

1. 确保您已安装 Go 1.22 或更高版本
2. 克隆仓库：
   ```bash
   git clone https://github.com/hohice/memself.git
   cd memself
   ```

3. 安装依赖：
   ```bash
   go mod tidy
   ```

## 代码风格

- 遵循 Go 语言的官方风格指南
- 使用 `gofmt` 格式化代码
- 为公共函数和类型编写清晰的文档注释

## 提交更改

1. Fork 仓库
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 报告 Bug

当报告 Bug 时，请包含：
- 您的操作系统
- 您的 Go 版本
- 如何重现问题
- 预期行为与实际行为

## 请求功能

对于功能请求，请明确描述：
- 您想要的功能是什么
- 为什么您需要这个功能
- 它应该如何工作

## 许可证

通过贡献，您同意您的贡献将根据项目 LICENSE 中的条款进行许可。