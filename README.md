# gin_demo

一个最小可运行的 Gin HTTP 服务。

## 启动

```bash
go run .
```

默认监听 `:8080`，可通过 `PORT` 环境变量修改端口：

```bash
PORT=3000 go run .
```

## 接口

- `GET /`：服务状态信息
- `GET /health`：健康检查

## 测试

```bash
go test ./...
```
