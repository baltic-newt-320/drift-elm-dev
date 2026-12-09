proj_dir := $(shell dirname $(abspath $(lastword $(MAKEFILE_LIST))))

.DEFAULT_GOAL:= linux

linux-amd64 linux:
	GOPATH=$$HOME/.local/go GOOS=linux GOARCH=amd64 go build -o $(proj_dir)/openmw-validator-linux-amd64 $(proj_dir)/main.go

linux-arm64:
	GOPATH=$$HOME/.local/go GOOS=linux GOARCH=arm64 go build -o $(proj_dir)/openmw-validator-linux-arch64 $(proj_dir)/main.go

mac-amd64 mac:
	GOPATH=$$HOME/.local/go GOOS=darwin GOARCH=amd64 go build -o $(proj_dir)/openmw-validator-macos-amd64 $(proj_dir)/main.go

# TODO: this is busted
# /usr/lib/go/pkg/tool/linux_amd64/link: running gcc failed: exit status 1
# /tmp/go-link-217120787/go.o: file not recognized: file format not recognized
# collect2: error: ld returned 1 exit status
# mac-arm64:
# 	GOPATH=$$HOME/.local/go GOOS=darwin GOARCH=arm64 go build -o $(proj_dir)/openmw-validator-macos-arm64 $(proj_dir)/main.go

windows-amd64 windows:
	GOPATH=$$HOME/.local/go GOOS=windows GOARCH=amd64 go build -o $(proj_dir)/openmw-validator.exe $(proj_dir)/main.go

all: linux-amd64 linux-arm64 mac-amd64 windows-amd64

clean:
	rm -frv $(proj_dir)/openmw-validator*.exe $(proj_dir)/openmw-validator-linux* $(proj_dir)/openmw-validator-macos* $(proj_dir)/openmw-validator*/

cleanpkg:
	rm -frv $(proj_dir)/openmw-validator*.zip

rebuild: clean all

package pkg:
	$(proj_dir)/package.sh
