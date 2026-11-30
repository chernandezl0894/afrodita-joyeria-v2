.PHONY: help backend-test backend-lint frontend-install frontend-check frontend-test frontend-build infra-synth infra-deploy

help:
	@echo "backend-test     go test (race) del backend"
	@echo "backend-lint     golangci-lint del backend"
	@echo "frontend-install pnpm install del frontend"
	@echo "frontend-check   svelte-check del frontend"
	@echo "frontend-test    vitest del frontend"
	@echo "frontend-build   build de producción del frontend"
	@echo "infra-synth      cdk synth (construye la Lambda antes)"

backend-test:
	cd backend && go test ./... -race

backend-lint:
	cd backend && golangci-lint run

frontend-install:
	cd frontend && pnpm install

frontend-check:
	cd frontend && pnpm check

frontend-test:
	cd frontend && pnpm test

frontend-build:
	cd frontend && pnpm build

infra-synth:
	$(MAKE) -C infra synth

infra-deploy:
	$(MAKE) -C infra deploy
