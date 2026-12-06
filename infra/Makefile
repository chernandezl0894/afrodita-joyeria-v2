.PHONY: build-api build-web build-web-assets build-sync build-worker build-cleanup synth deploy diff fmt test clean

build-api:
	cd ../backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../infra/dist/api/bootstrap ./cmd/api

build-web:
	cd ../frontend && pnpm install --frozen-lockfile && pnpm build

build-web-assets:
	cd ../frontend && pnpm install --frozen-lockfile && pnpm build

build-sync:
	cd ../backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../infra/dist/sync/bootstrap ./cmd/sync

build-worker:
	cd ../backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../infra/dist/worker/bootstrap ./cmd/worker

build-cleanup:
	cd ../backend && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../infra/dist/cleanup/bootstrap ./cmd/cleanup

synth: build-api build-web-assets build-sync build-worker build-cleanup
	cdk synth

deploy: build-api build-web-assets build-sync build-worker build-cleanup
	cdk deploy --all --require-approval never

diff: build-api build-web-assets build-sync build-worker build-cleanup
	cdk diff

fmt:
	gofmt -w .

test:
	go test ./...

clean:
	rm -rf cdk.out dist
