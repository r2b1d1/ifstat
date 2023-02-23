amd64:
	@GOOS=linux GOARCH=amd64 go build -x -o ifstat ifstat.go
arm:
	@GOOS=linux GOARCH=arm go build -x -o ifstat ifstat.go
arm64:
	@GOOS=linux GOARCH=arm64 go build -x -o ifstat ifstat.go
clean:
	@rm -rf ifstat
all: amd64
