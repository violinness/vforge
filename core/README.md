# vforge / core

通用请求/响应与分页模型，只依赖标准库。

## 安装

```bash
go get github.com/violinness/vforge/core@v0.1.0
```

import 路径 `github.com/violinness/vforge/core`，要求 Go 1.22+。

## 内容

### 统一响应

```go
type Response[T any] struct {
    Code        int    `json:"code"`
    Message     string `json:"message"`
    Data        T      `json:"data"`
    Success     bool   `json:"success"`
    InternalMsg string `json:"internalMsg,omitempty"`
}
```

- `Success(data)` / `SuccessWithMessage(message, data)` 构造成功响应
- `Error(message, code, data, internalMsg)` 构造失败响应
- `SetResult(response, data)` 在保留 message/code 的前提下替换 Data 类型

### 分页

```go
type PageRequest struct {
    Page     *int   `json:"page"`
    PageSize *int   `json:"page_size"`
    SortType string `json:"sort_type"`
    PageSkip int    `json:"-"`
    PageTake int    `json:"-"`
}
```

- `NewPageRequest()` 返回带默认值的请求，并已完成规范化
- `Normalize()` 把非法值收敛到默认值（页码 < 1 → 1，页大小 > 100 → 100），并算出 `PageSkip` / `PageTake`
- `IsAsc()` / `IsDesc()` 判断排序方向

`PageResponse[T]` 为分页响应，提供 `PageSuccess`、`PageSuccessWithMessage`、`PageError` 三个构造函数。

## 兼容性

Go 1.22+，零第三方依赖。

## 本仓库其他组件

- [mapper](../mapper/README.md)：结构体映射，启动期校验、运行期零字段名查找 — [API 文档](https://pkg.go.dev/github.com/violinness/vforge/mapper)

## 许可证

[Apache-2.0](LICENSE)
