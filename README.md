# vforge

Go 组件库，追求类型安全、初始化期校验、可测试性和可预测的性能。

## 模块

| 包 | 模块路径 | 版本 | 说明 |
|---|---|---|---|
| mapper | `github.com/violinness/vforge/mapper` | v0.1.0 | 结构体映射，AutoMapper 思路的 Go 实现 |

各子包是独立 module，按需引入，互不连带依赖。

## 安装

```bash
go get github.com/violinness/vforge/mapper@v0.1.0
```

用法见 [mapper/README.md](mapper/README.md)，API 文档见 [pkg.go.dev](https://pkg.go.dev/github.com/violinness/vforge/mapper)。

## 发布约定

- 根模块 tag：`vX.Y.Z`
- 子模块 tag：`<目录>/vX.Y.Z`，例如 `mapper/v0.1.0`
- 子模块独立升版本，互不强制同步

## 贡献

见 [CONTRIBUTING.md](CONTRIBUTING.md)。本仓库不接受外部 PR。

## 许可证

[Apache-2.0](LICENSE)
