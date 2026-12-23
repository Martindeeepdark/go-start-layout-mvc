# go-start-layout-mvc

[English](README.en.md) · [go-start](https://github.com/Martindeeepdark/go-start)

一个 Gin MVC 用户资料示例。Go 1.24+，手动注入，默认用内存存储，支持 MySQL 和 PostgreSQL。

## 启动

```sh
go-start new shop -t mvc
cd shop
go-start run
```

已经克隆或生成项目时，直接运行 `go run ./cmd/server`。另开终端创建和查询用户

```sh
curl http://127.0.0.1:8080/health
curl -H 'Content-Type: application/json' -d '{"username":"alex","email":"alex@example.org"}' http://127.0.0.1:8080/api/v1/users/create
curl -H 'Content-Type: application/json' -d '{"id":1}' http://127.0.0.1:8080/api/v1/users/detail
```

首次创建返回 `code=0` 和 `data.id=1`。默认只监听本机，重启后清空数据。端口冲突时执行 `go-start run -- -addr 127.0.0.1:8081`。

## 修改示例

在 `internal/dto` 中定义请求与响应。`UserController` 直接接收 `UserService`，负责绑定参数和统一响应。Service 负责业务逻辑、分页默认值和响应字段映射。Repository 在同一事务内按字段更新并读取结果，内存实现使用同一把锁。省略 status 会保留原值，显式传入 0 会禁用用户。

业务接口均使用 POST，在 /api/v1/users 下提供 create、detail、list、update、delete。运行 `go test -race ./...` 验证完整流程。示例没有身份认证，接入公网前请补齐认证和授权。

## 可选数据库

将 config.yaml.example 复制到 config.yaml，配置已创建的开发库及账号。driver 可选 mysql 或 postgres。密码可用 DATABASE_PASSWORD 覆盖，PostgreSQL 默认校验证书。仅在空的开发库运行第一条命令建表。指定配置文件后数据库连接失败会退出。

```sh
go run ./cmd/server -config config.yaml -migrate
go run ./cmd/server -config config.yaml
```

## CI、镜像与通知

镜像以 UID 10001 启动。默认需挂载可读配置到 /app/config.yaml。可用以下命令体验内存模式

```sh
docker build -t shop .
docker run --rm -p 127.0.0.1:8080:8080 shop -addr 0.0.0.0:8080
```

PR 只测试并构建镜像。默认使用公开基础镜像。设置 IMAGE_REGISTRY 后，发布流程默认从指定仓库的 dev 命名空间拉取 base-go:1.25 与 base-alpine:3.21。

在 GitHub Actions 的 Variables 和 Secrets 中按需开启以下功能。不要在 Git 中存储凭据。

| 用途 | Variables | Secrets |
| --- | --- | --- |
| 推送镜像 | IMAGE_REGISTRY 为不含协议的仓库域名，IMAGE_NAMESPACE_PREFIX 为命名空间前缀（例如 team-），IMAGE_NAME 默认取仓库名，需小写 | ACR_USERNAME、ACR_PASSWORD |
| 发布时使用私有基础镜像 | GO_IMAGE、RUNTIME_IMAGE 填同一仓库的完整镜像引用，如 registry.example.org/team-dev/base-go:1.25 和 registry.example.org/team-dev/base-alpine:3.21 | 复用镜像登录凭据 |
| 更新部署仓 | DEPLOY_REPOSITORY 为 owner/repo，DEPLOY_PROJECT 默认为镜像名 | DEPLOY_TOKEN 仅授予部署仓内容读写 |
| 通知 | 可独立开启任一或两种 | CI_WEBHOOK 接收 JSON，FEISHU_WEBHOOK 接收飞书卡片，均用 HTTPS |

main 推送到 dev，v 开头的标签推送到 test，手动运行可选 prod。示例镜像为 registry.example.org/team-dev/orders:sha-<commit>。启用部署后，仅在镜像推送成功时更新部署仓 main 的 <项目>/apps/overlays/<环境>/kustomization.yaml。缺少目录或凭据会报错。通知中的 deploy 表示回写结果，集群同步由 CD 负责。

通用 Webhook 请求样例

```json
{"service":"orders","environment":"dev","sha":"abc123","tag":"sha-abc123","image":"","build":"success","publish":"skipped","deploy":"skipped","url":"https://github.com/example/orders/actions/runs/1"}
```
