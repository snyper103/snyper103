.PHONY: vet test generate verify-shas

vet:
	go vet ./...

test:
	go test -race -count=1 -v ./...

generate:
	@test -n "$$GITHUB_TOKEN" || (echo "Error: export GITHUB_TOKEN before running make generate" && exit 1)
	go run ./cmd/profilegen -user snyper103 -out assets

verify-shas:
	@echo "Checking actions/checkout v7.0.1:"
	@git ls-remote https://github.com/actions/checkout.git refs/tags/v7.0.1 refs/tags/v7.0.1^{}
	@echo "Checking actions/setup-go v7.1.0:"
	@git ls-remote https://github.com/actions/setup-go.git refs/tags/v7.1.0 refs/tags/v7.1.0^{}
