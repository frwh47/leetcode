```
vs code 从go.mod所在目录打开， 左侧行号处codeline才可以运行单元测试
```
## init
```
go mod init leetcode
go mod tidy
```
## install
```
go get github.com/stretchr/testify

go mod tidy 
```
## 静态检查
```
go vet ./...
golangci-lint run

docker run --rm -v "$(pwd)":/app -w /app golangci/golangci-lint:v2.16.0 golangci-lint run
```
## run unit test
```
go test -race ./...
go test -v -cover
go test -v -cover ./...

docker run --rm -v "$PWD":/app -w /app golang:1.27 go test -race ./...
```
## clean
```
go env GOCACHE
du -sh `go env GOCACHE`
go clean
go clean --cache
```
## format
```
gofmt -w .
go fmt ./...
```
