# go-start-layout-kratos

[English](README.en.md) · [go-start](https://github.com/Martindeeepdark/go-start)

Go 1.25+ 和 Kratos v2 的 HTTP 服务模板。入口手动注入业务对象，运行示例无需数据库、protoc 或 Wire。

```sh
go-start new gateway -t kratos
cd gateway
go test ./...
go-start run
```

直接克隆或已在生成目录时，执行 `go run ./cmd/server`。另开终端验证

```sh
curl http://127.0.0.1:8000/health
curl -H 'Content-Type: application/json' -d '{"name":"Go"}' http://127.0.0.1:8000/hello
```

问候接口返回 `{"code":0,"message":"Hello, Go!"}`。端口冲突时用 `go-start run -- -addr 127.0.0.1:8001`。

## 二次开发

在 `internal/biz` 编写业务逻辑，在 `internal/server/http.go` 注册 Kratos 路由。入口 `cmd/server/main.go` 负责组装。见 `internal/server/http_test.go` 中正常和错误请求的测试。

## CI、镜像与通知

```sh
docker build -f build/Dockerfile -t gateway .
docker run --rm -p 127.0.0.1:8000:8000 gateway
```

工作流默认仅验证构建。设置 IMAGE_REGISTRY 后，可通过 GO_IMAGE 和 RUNTIME_IMAGE 覆盖基础镜像。配置 CI_WEBHOOK 或 FEISHU_WEBHOOK 开启通知。部署仓回写可选，按需设置 DEPLOY_REPOSITORY 和 DEPLOY_TOKEN。凭据应放入 GitHub Actions Secrets。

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

