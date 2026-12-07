.PHONY: build

build:
	@go build -o xplexer .

dirs:
	@mkdir -p .tmp

test: dirs
	@go tool gotestsum -f dots-v2 ./...

# requires protoc on PATH
gen:
	@go generate ./...

wtest:
	@go tool gotestsum --watch --jsonfile=.tmp/test-report.json --post-run-command="go tool xplexer-notify .tmp/test-report.json" ./...
