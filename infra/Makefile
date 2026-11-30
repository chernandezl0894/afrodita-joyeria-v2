.PHONY: build-api build-web synth deploy diff fmt test clean

build-api:
	cd ../backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../infra/dist/api/bootstrap ./cmd/api

build-web:
	cd ../frontend && pnpm install --frozen-lockfile && pnpm build

build-sync:
	cd ../backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../infra/dist/sync/bootstrap ./cmd/sync

synth: build-api build-sync build-web
	cdk synth

deploy: build-api build-sync build-web
	cdk deploy --all --require-approval never

diff: build-api build-sync build-web
	cdk diff

fmt:
	gofmt -w .

test:
	go test ./...

clean:
	rm -rf cdk.out dist
