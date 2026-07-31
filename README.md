# gin_demo

一个使用 Gin、GORM 和 PostgreSQL 的 HTTP 服务。使用 `swaggo/swag` 根据 Go 注释生成 Swagger 2.0 文档，并通过 `gin-swagger` 提供 Swagger UI。

## 环境变量

使用 VS Code 调试时，在 `.vscode/launch.json` 的 `env` 中填写 PostgreSQL 账号、密码和数据库名：

```jsonc
"DB_USER": "your_user",
"DB_PASSWORD": "your_password",
"DB_NAME": "gin_demo"
```

必须配置：`DB_HOST`、`DB_USER`、`DB_PASSWORD`、`DB_NAME`。命令行启动时，需要在 Shell 或部署环境中设置相同名称的环境变量。

## 启动

```bash
go run ./cmd/server
```

默认监听 `:8080`，可通过 `APP_PORT` 环境变量修改端口。

```bash
APP_PORT=3000 go run ./cmd/server
```

## 接口

- `GET /`：服务状态信息
- `GET /health`：进程健康检查
- `GET /ready`：PostgreSQL 连接检查
- `GET /swagger/doc.json`：Swagger 2.0 JSON
- `GET /swagger/index.html`：Swagger UI

## 生成 Swagger 2.0 文档

首次使用先安装 `swag` 命令：

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.6
```

修改 Handler 的 Swagger 注释或请求、响应结构体后，在项目根目录执行：

```bash
swag init \
  -g main.go \
  -d ./cmd/server,./internal/handler,./internal/model \
  -o ./docs \
  --parseInternal
```

生成结果位于 `docs/docs.go`、`docs/swagger.json` 和 `docs/swagger.yaml`。这些文件是 Swagger 2.0 文档，应当和代码一起提交。

## 测试

```bash
go test ./...
```

## Docker 部署

构建镜像：

```bash
docker build -t gin-demo .
```

启动容器，并通过环境变量注入 PostgreSQL 配置：

```bash
docker run --rm \
  -p 8080:8080 \
  -e DB_HOST=postgres-host \
  -e DB_PORT=5432 \
  -e DB_USER=postgres-user \
  -e DB_PASSWORD=postgres-password \
  -e DB_NAME=gin-demo \
  -e DB_SSLMODE=disable \
  gin-demo
```

容器使用非 root 用户运行，并通过 `GET /health` 执行健康检查。生产环境应通过容器平台的 Secret 功能注入数据库密码。
