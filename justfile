version := `jj log --no-graph -r 'latest(::@ & tags())' -T 'tags'`
commit := `jj log -T 'commit_id.short() ++ "\n"' --no-graph | head -n1`
buildDate := `date -u '+%Y-%m-%dT%H:%M:%SZ'`
ldflags := "-s -w -X github.com/soderluk/nirimgr/internal/config.Version=" + version + " -X github.com/soderluk/nirimgr/internal/config.CommitSHA=" + commit + " -X github.com/soderluk/nirimgr/internal/config.BuildDate=" + buildDate

help:
    @just --list

version:
    @echo {{ version }}

fmt:
    go fmt ./...

vet:
    go vet ./...

build: fmt vet
    @go build -ldflags "{{ ldflags }}" ./cmd/nirimgr

install:
    @go install -ldflags "{{ ldflags }}" ./cmd/nirimgr

test:
    @go test ./... -coverprofile cover.out

run RUNARGS:
    @go run -ldflags "{{ ldflags }}" ./cmd/nirimgr {{ RUNARGS }}

update:
    go get -u=patch ./... 

coverage:
    @go tool cover -html=cover.out
