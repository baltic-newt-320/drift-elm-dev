proj_dir := $(shell dirname $(abspath $(lastword $(MAKEFILE_LIST))))

.DEFAULT_GOAL:= linux

linux:
	GOPATH=$$HOME/.local/go GOOS=linux GOARCH=amd64 go build -o $(proj_dir)/openmw-validator-linux $(proj_dir)/main.go

mac:
	GOPATH=$$HOME/.local/go GOOS=darwin GOARCH=amd64 go build -o $(proj_dir)/openmw-validator-macos $(proj_dir)/main.go

windows:
	GOPATH=$$HOME/.local/go GOOS=windows GOARCH=amd64 go build -o $(proj_dir)/openmw-validator.exe $(proj_dir)/main.go

all: linux mac windows

clean:
	rm -fv $(proj_dir)/openmw-validator.exe $(proj_dir)/openmw-validator-linux $(proj_dir)/openmw-validator-macos

rebuild: clean all
