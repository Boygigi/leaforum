.PHONY: docker

docker:
	@rm leaforum-linux-amd64 || true
	@GOOS=linux GOARCH=amd64 go build -o leaforum-linux-amd64
	@docker rmi -f leaforum:latest || true
	@docker build -t leaforum:latest .