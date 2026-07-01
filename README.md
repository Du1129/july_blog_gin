# gin_demo

一个使用 Gin、Huma、GORM 和 PostgreSQL 的 HTTP 服务。请求、响应结构体及 Huma 路由注册是接口定义的唯一来源，OpenAPI 文档由代码自动生成。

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
- `GET /openapi.json`：OpenAPI 3.1 JSON
- `GET /openapi.yaml`：OpenAPI 3.1 YAML
- `GET /openapi-3.0.json`：OpenAPI 3.0.3 JSON
- `GET /openapi-3.0.yaml`：OpenAPI 3.0.3 YAML
- `GET /docs`：Swagger UI

## 生成静态 OpenAPI 文件

修改 `internal/model` 下的结构体或 `internal/handler` 中的路由注册后执行：

```bash
go run ./cmd/openapi -format json -version 3.1 -output openapi.json
go run ./cmd/openapi -format yaml -version 3.1 -output openapi.yaml
```

生成 OpenAPI 3.0.3 时，将 `-version` 改为 `3.0`。该命令不启动服务，也不连接 PostgreSQL。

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
