package bus

// protoc must be on PATH; protoc-gen-go is pinned as a Go tool in go.mod.
//go:generate sh -c "mkdir -p internal/pb && protoc --plugin=protoc-gen-go=$(go tool -n protoc-gen-go) --proto_path=. --go_out=internal/pb --go_opt=paths=source_relative dummy.proto"
