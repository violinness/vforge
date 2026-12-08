# Changelog

## [0.1.0] - 2026-12-08

首个可发布版本。公开 API 在 1.0 之前仍可能调整。

### 特性

- 声明式映射：`CreateMap[D, S]()` 配合 `MapFrom` / `ForMember` / `Ignore` / `WithNameConverter`
- 初始化期校验：字段存在性、导出性、类型无损、嵌套配置完整性，一次全部报出
- 运行期零查找：启动时编译 `fieldPlan`，执行期按下标赋值，配置快照用 `atomic.Pointer` 只读发布
- 双入口：`New` 构建独立实例，`Initialize` 初始化包级默认实例（只允许成功一次，失败不污染状态）
- 数值转换白名单：只自动放行 33 种无损组合，窄化、符号互转、浮点互转需 `ForMember` 显式声明
- 嵌套结构体递归映射，深度上限 16 层，nil 指针按零值处理
- 诊断：`Report()` 输出可读报告，`Mappings()` 输出结构化信息（mapped/custom/nested/ignored/unmapped/unexported）
- 11 个哨兵错误，全部可用 `errors.Is` 判断
- `MapList` 对 nil 与空切片统一返回空切片，JSON 序列化为 `[]`

### 兼容性

- Go 1.22+
- 仅依赖标准库

[0.1.0]: https://github.com/violinness/vforge/releases/tag/mapper%2Fv0.1.0
