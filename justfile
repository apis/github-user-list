set windows-shell := ["powershell.exe", "-NoLogo", "-Command"]

go-version := `go version`
set-echo-color := BOLD + "\\e[93m"
unset-echo-color := NORMAL

alias a := all
alias b := build

# quick application build
build: get-users-build get-excel-build

# full application build
all: _go-version app-mod-tidy app-fmt build

app-fmt:
  @echo "{{set-echo-color}}*** formatting go code ***{{unset-echo-color}}"
  go fmt ./...

app-mod-tidy:
  @echo "{{set-echo-color}}*** running go mod tidy ***{{unset-echo-color}}"
  go mod tidy

get-excel-build:
  @echo "{{set-echo-color}}*** building get-excel go binaries ***{{unset-echo-color}}"
  go build -v ./cmd/get-excel

get-users-build:
  @echo "{{set-echo-color}}*** building get-users go binaries ***{{unset-echo-color}}"
  go build -v ./cmd/get-users

_go-version:
  @echo "{{set-echo-color}}*** {{go-version}} ***{{unset-echo-color}}"