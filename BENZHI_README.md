# Schema Registry

Schema Registry 是一个进程内的 schema 注册与兼容性检查服务。它支持 schema 按名称注册并随版本演进，注册时执行向后/向前/完全兼容性检查；schema 之间可以互相引用，数据可以按 schema 校验，兼容性结论与校验结果都有缓存；注册变更会通过快照与增量事件通知订阅方。

## 主要功能

- schema 版本注册与状态流转（draft/registered/superseded/rolled-back）
- 版本回滚与引用重定向
- 向后、向前、完全三种兼容性检查（单对与全量版本对）
- schema 间引用解析与引用环检测
- 按 schema 校验数据文档并缓存结果
- 变更事件快照与增量通知
- HTTP 接口与 schema 浏览页面

## 构建

amd64：

```bash
./build_benzhi_docker.sh schemaregistry linux/amd64
```

arm64：

```bash
./build_benzhi_docker.sh schemaregistry linux/arm64
```

## 启动

```bash
docker run --rm -p 18080:18080 schemaregistry
```

服务默认监听 `127.0.0.1:18080`，健康检查与浏览页面：

```bash
curl http://127.0.0.1:18080/health
curl http://127.0.0.1:18080/browse
```

## 容器内验证

```bash
go build ./...
go test ./...
go vet ./...
```

主要 HTTP 接口：

- `GET /api/status` 注册中心快照
- `POST /api/schemas` 注册新版本
- `POST /api/schemas/{name}/rollback` 回滚版本
- `GET /api/compat?name=&version=&mode=` 兼容性检查
- `GET /api/compat/all?name=&mode=` 全量版本对检查
- `POST /api/validate` 数据校验
