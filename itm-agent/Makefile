.PHONY: init generate test example lint

init:
	go get google.golang.org/protobuf/cmd/protoc-gen-go
	go get google.golang.org/grpc/cmd/protoc-gen-go-grpc

generate:
	protoc --go_out=. --go_opt=paths=source_relative \
	       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
	       proto/event/event.proto

test:
	go test -v ./...

example:
	go run example/main.go

lint:
	golangci-lint run
