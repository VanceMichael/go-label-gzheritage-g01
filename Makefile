GOFLAGS ?=
export GOTOOLCHAIN=local

test:
	go test ./... -count=1

race:
	go test -race ./... -count=1

vet:
	go vet ./...

build:
	go build ./...

measure:
	go run ../../.agents/skills/go-base-project-create/scripts/measure_project.go -root . -enforce

docker-build:
	docker build -t gzheritage:local .

run:
	go run ./cmd/server
