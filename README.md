# vforge

Go 组件库。每个组件是独立 module，可单独安装、单独发版，互不连带依赖。

| 组件 | 说明 | 安装 |
|---|---|---|
| [mapper](mapper/README.md) | 结构体映射：启动期校验并编译字段计划，运行期零字段名查找 | `go get github.com/violinness/vforge/mapper@v0.1.0` |
| [core](core/README.md) | 统一响应与分页模型，零第三方依赖 | `go get github.com/violinness/vforge/core@v0.1.0` |

## API 文档

- mapper：https://pkg.go.dev/github.com/violinness/vforge/mapper
- core：https://pkg.go.dev/github.com/violinness/vforge/core

## 版本

各组件独立打 tag，版本号互不对齐：

```
mapper/vX.Y.Z
core/vX.Y.Z
```

升级某个组件不影响其他组件。

## 开发

本地同时修改多个组件时，用仓库根的 `go.work` 协同构建：

```bash
go build ./core/... ./mapper/...
cd mapper && go test ./... -race
```

## 许可证

各组件目录下各有一份 Apache-2.0。
