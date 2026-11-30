.PHONY: build-api synth deploy diff fmt test clean

build-api:
	cd ../backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../infra/dist/api/bootstrap ./cmd/api

synth: build-api
	cdk synth

deploy: build-api
	cdk deploy --all --require-approval never

diff: build-api
	cdk diff

fmt:
	gofmt -w .

test:
	go test ./...

clean:
	rm -rf cdk.out dist
