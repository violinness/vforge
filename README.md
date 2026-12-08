# vforge

Go 组件库，追求类型安全、初始化期校验、可测试性和可预测的性能。

## 包

| 包 | import 路径 | 说明 |
|---|---|---|
| mapper | `github.com/violinness/vforge/mapper` | 结构体映射，AutoMapper 思路的 Go 实现 |
| core | `github.com/violinness/vforge/core` | 通用请求/响应与分页模型 |

单个 module，零第三方依赖，`go get` 一次即可。

## 安装

```bash
go get github.com/violinness/vforge@v0.1.0
```

用法见 [mapper/README.md](mapper/docs/README.md)，API 文档见 [pkg.go.dev](https://pkg.go.dev/github.com/violinness/vforge/mapper)。

## 版本策略

- 单一 module，tag 形如 `v0.1.0`
- 1.0 之前不承诺向后兼容
- 未来若某个包引入重量级第三方依赖，再按依赖边界拆出子 module，import 路径不变

## 贡献

见 [CONTRIBUTING.md](CONTRIBUTING.md)。本仓库不接受外部 PR。

## 许可证

[Apache-2.0](LICENSE)
