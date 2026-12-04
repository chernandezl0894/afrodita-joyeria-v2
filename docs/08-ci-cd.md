# 08 — CI/CD con GitHub Actions

> **Estado 2026-12-04:** el deploy usa GitHub Variables/Secrets (`SESSION_SECRET` incluido) y OIDC. GitHub Actions usa el rol acotado `afrodita-github-deploy-scoped`; `afrodita-github-deploy` queda como break-glass. La rama `main` tiene required checks, pero el usuario administrador puede saltarlos con push directo; preferir PR. Ver `docs/10-env-y-dominio.md` y `docs/13-runbook-operaciones.md`.

## 1. Estrategia

- **Trunk-based:** `main` siempre desplegable; ramas cortas `feat/...`, `fix/...`.
- **PR obligatorio** con checks verdes y al menos una revisión (aunque seas tú).
- **Path filters:** backend, frontend e infra se validan por separado.
- **OIDC:** GitHub asume un rol IAM; sin `AWS_ACCESS_KEY_ID` ni secretos estáticos.
- **dev:** despliegue automático al hacer merge a `main`.
- **prod:** `workflow_dispatch` con aprobación manual (GitHub Environment `prod`).

---

## 2. Workflows

```
.github/workflows/
├── backend.yml       # lint + vet + test + build
├── frontend.yml      # lint + check + test + build
├── infra.yml         # build + cdk synth + diff
├── deploy-dev.yml    # deploy a dev (push a main)
├── deploy-prod.yml   # deploy a prod (manual, con aprobación)
└── e2e.yml           # Playwright contra dev (nightly + manual)
```

---

## 3. Backend

```yaml
name: backend

on:
  push:
    branches: [main]
    paths: ["backend/**", ".github/workflows/backend.yml"]
  pull_request:
    paths: ["backend/**", ".github/workflows/backend.yml"]

permissions:
  contents: read

jobs:
  test:
    runs-on: ubuntu-latest
    defaults:
      run:
        working-directory: backend
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version-file: backend/go.mod
          cache-dependency-path: backend/go.sum

      - name: gofmt
        run: test -z "$(gofmt -l .)"

      - name: go vet
        run: go vet ./...

      - uses: golangci/golangci-lint-action@v6
        with:
          working-directory: backend

      - name: tests
        run: go test ./... -race -coverprofile=coverage.out

      - name: coverage
        run: go tool cover -func=coverage.out

      - name: build
        run: GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o dist/api ./cmd/api
```

---

## 4. Frontend

```yaml
name: frontend

on:
  push:
    branches: [main]
    paths: ["frontend/**", ".github/workflows/frontend.yml"]
  pull_request:
    paths: ["frontend/**", ".github/workflows/frontend.yml"]

permissions:
  contents: read

jobs:
  test:
    runs-on: ubuntu-latest
    defaults:
      run:
        working-directory: frontend
    steps:
      - uses: actions/checkout@v4

      - uses: pnpm/action-setup@v4
        with:
          version: 9

      - uses: actions/setup-node@v4
        with:
          node-version: 22
          cache: pnpm
          cache-dependency-path: frontend/pnpm-lock.yaml

      - run: pnpm install --frozen-lockfile
      - run: pnpm lint
      - run: pnpm check
      - run: pnpm test -- --run
      - run: pnpm build
```

---

## 5. Infraestructura

```yaml
name: infra

on:
  push:
    branches: [main]
    paths: ["infra/**", ".github/workflows/infra.yml"]
  pull_request:
    paths: ["infra/**", ".github/workflows/infra.yml"]

permissions:
  contents: read

jobs:
  synth:
    runs-on: ubuntu-latest
    defaults:
      run:
        working-directory: infra
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version-file: infra/go.mod
          cache-dependency-path: infra/go.sum

      - uses: actions/setup-node@v4
        with:
          node-version: 22

      - run: go build ./...
      - run: npx --yes aws-cdk@2 synth
```

> `cdk synth` no requiere credenciales de AWS si no hay lookups. Si se usan lookups, configurar credenciales de solo lectura o evitarlas.

---

## 6. Deploy a dev

```yaml
name: deploy-dev

on:
  push:
    branches: [main]
  workflow_dispatch:

permissions:
  id-token: write
  contents: read

concurrency:
  group: deploy-dev
  cancel-in-progress: false

jobs:
  deploy:
    runs-on: ubuntu-latest
    environment: dev
    steps:
      - uses: actions/checkout@v4

      - uses: aws-actions/configure-aws-credentials@v4
        with:
          role-to-assume: ${{ vars.AWS_DEPLOY_ROLE_ARN }}
          aws-region: us-east-1

      - uses: actions/setup-go@v5
        with:
          go-version-file: backend/go.mod
          cache-dependency-path: backend/go.sum

      - uses: actions/setup-node@v4
        with:
          node-version: 22

      - uses: pnpm/action-setup@v4
        with:
          version: 9

      - name: Build backend
        run: |
          cd backend
          GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o dist/api ./cmd/api
          GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o dist/sync ./cmd/sync
          GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o dist/confirm ./cmd/confirm

      - name: Build frontend
        run: |
          cd frontend
          pnpm install --frozen-lockfile
          pnpm build

      - name: Deploy
        run: |
          cd infra
          npx --yes aws-cdk@2 deploy --all --require-approval never
```

> El empaquetado exacto (ZIP de Lambda, assets de SvelteKit) se define en Fase 2. CDK puede usar `Code.fromAsset` apuntando a los directorios construidos.

---

## 7. Deploy a prod

- Mismo workflow, pero `on: workflow_dispatch`.
- `environment: prod` con **required reviewers**.
- `--require-approval never` una vez aprobado el job (la aprobación es el gate de GitHub).
- `concurrency: deploy-prod` para evitar despliegues simultáneos.
- Tag de release (`v1.0.0`) y changelog.

---

## 8. E2E

```yaml
name: e2e

on:
  workflow_dispatch:
  schedule:
    - cron: "0 6 * * *" # diario 06:00 UTC

jobs:
  playwright:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: pnpm/action-setup@v4
        with: { version: 9 }
      - uses: actions/setup-node@v4
        with: { node-version: 22, cache: pnpm, cache-dependency-path: frontend/pnpm-lock.yaml }
      - run: pnpm install --frozen-lockfile
        working-directory: frontend
      - run: pnpm exec playwright install --with-deps chromium
        working-directory: frontend
      - run: pnpm test:e2e
        working-directory: frontend
        env:
          BASE_URL: ${{ vars.DEV_SITE_URL }}
```

---

## 9. OIDC: configuración inicial

1. Desplegar el stack `Cicd` (una vez, con credenciales de administrador).
2. Copiar el ARN del rol scoped de salida (`ScopedDeployRoleArn`).
3. En GitHub → Settings → Variables → Actions:
   - `AWS_ROLE_ARN` = ARN del rol scoped.
   - `SCOPED_DEPLOY_ROLE_ARN` = mismo ARN scoped, usado por `Infra Diff`.
   - `AWS_REGION`, `BUDGET_EMAIL`, `ADMIN_EMAIL`, `COGNITO_DOMAIN_PREFIX`, `CULQI_*`, `CHECKOUT_DRY_RUN`, `FATHOM_SITE_ID`.
4. No crear secretos de AWS en GitHub. `SESSION_SECRET` es el único secreto de aplicación.
5. Verificar trust policy:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Federated": "arn:aws:iam::<account>:oidc-provider/token.actions.githubusercontent.com"
      },
      "Action": "sts:AssumeRoleWithWebIdentity",
      "Condition": {
        "StringEquals": {
          "token.actions.githubusercontent.com:aud": "sts.amazonaws.com"
        },
        "StringLike": {
          "token.actions.githubusercontent.com:sub": "repo:<org>/<repo>:ref:refs/heads/main"
        }
      }
    }
  ]
}
```

---

## 10. Quality gates (obligatorios en PR)

- [ ] `gofmt` sin diferencias.
- [ ] `go vet` limpio.
- [ ] `golangci-lint` limpio.
- [ ] `go test -race` verde.
- [ ] `svelte-check` sin errores.
- [ ] ESLint y Prettier limpios.
- [ ] Vitest verde.
- [ ] `pnpm build` exitoso.
- [ ] `cdk synth` exitoso.
- [ ] Sin secretos detectados (gitleaks opcional).
- [ ] Cobertura no baja del umbral.

---

## 11. Caché y velocidad

- Go: `actions/setup-go` con `cache-dependency-path`.
- pnpm: `setup-node` con `cache: pnpm`.
- CDK: `~/.cdk` y `~/.npm`.
- Docker (DynamoDB Local) solo en jobs de integración.
- Evitar instalar Playwright en cada PR; solo en E2E/nightly.

---

## 12. Convención de commits y releases

- `feat:`, `fix:`, `test:`, `docs:`, `refactor:`, `chore:`, `perf:`, `ci:`.
- Un commit por cambio lógico; PR pequeño.
- Release con `git tag vX.Y.Z` y notas generadas.
- Mantener `CHANGELOG.md` a partir de Fase 6.

---

## 13. Badges para el README

```md
![backend](https://github.com/<org>/<repo>/actions/workflows/backend.yml/badge.svg)
![frontend](https://github.com/<org>/<repo>/actions/workflows/frontend.yml/badge.svg)
![infra](https://github.com/<org>/<repo>/actions/workflows/infra.yml/badge.svg)
```
