本项目为 Go 库/组件（含配套管理页）：可分片布隆过滤器管理与可视化，配套 bloomshardd。

# go-bloomshard

## Build / Test

```text
go build ./...
go test ./... -count=1
go run ./cmd/bloomshardd -addr :8244
```
