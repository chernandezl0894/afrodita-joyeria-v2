# 09 — Testing y calidad

> **Estado 2026-12-01:** la suite actual usa Vitest y tests Go; Playwright/E2E y lefthook siguen pendientes. Comandos vigentes en `docs/17-dev-local.md`.

## 1. Pirámide de pruebas

```
        E2E (Playwright)         pocos, flujos críticos
      ────────────────────
     Contrato (httptest)       integración con ec-shop.store
   ──────────────────────────
  Integración (DynamoDB Local) repositorios y transacciones
──────────────────────────────────────────────────
           Unitarios (Go/Vitest)  mayoría, rápidos y deterministas
```

Objetivo: **tests que puedan fallar** y que protejan reglas de negocio, no cobertura decorativa.

---

## 2. Tests-first (red → green → refactor)

Para cada cambio:

1. Escribe un test que describa el comportamiento esperado.
2. Ejecútalo y confirma que **falla** por la razón correcta.
3. Implementa lo mínimo para que pase.
4. Refactoriza sin romper.
5. Ejecuta lint, format y tests.
6. Commit.

Ejemplo:

```go
func TestReserve_WhenStockIsInsufficient_ReturnsError(t *testing.T) {
    repo := &fakeCatalogRepo{variant: catalog.Variant{StockAvailable: 0}}
    svc := orders.NewService(repo, &fakeMainStore{}, &fakeQueue{})

    _, err := svc.Reserve(context.Background(), orders.ReserveInput{
        VariantID: 1,
        Quantity:  1,
    })

    if !errors.Is(err, orders.ErrStockInsufficient) {
        t.Fatalf("expected ErrStockInsufficient, got %v", err)
    }
}
```

---

## 3. Backend Go

### 3.1 Unitarios

- Servicios con fakes de repositorios, cliente de tienda principal y cola.
- Table-driven tests.
- Casos: éxito, validación, error de negocio, error de infraestructura, timeout.

### 3.2 Integración

- DynamoDB Local en Docker.
- Crear tablas con el mismo script que usa CDK (o un script equivalente).
- Limpiar datos entre tests (`t.Cleanup`).
- Probar: upsert condicional, transacción de orden, idempotencia, TTL.

```yaml
# docker-compose.test.yml
services:
  dynamodb:
    image: amazon/dynamodb-local:latest
    ports:
      - "8000:8000"
    command: ["-jar", "DynamoDBLocal.jar", "-inMemory"]
```

```bash
docker compose -f docker-compose.test.yml up -d
AWS_ENDPOINT_URL_DYNAMODB=http://localhost:8000 go test ./... -race
```

### 3.3 Contrato con la tienda principal

- `httptest.Server` que devuelve fixtures de `testdata/`.
- Verificar:
  - Parseo de productos, variantes, inventario y provincias.
  - Idempotencia de órdenes.
  - Cancelación y restauración de stock.
  - `429` con `Retry-After`.
  - `5xx` y timeout.
  - Paginación por cursor.

### 3.4 Comandos

```bash
cd backend
gofmt -l .
go vet ./...
golangci-lint run
go test ./... -race -cover
go test ./internal/orders/... -run TestReserve -v
```

### 3.5 Cobertura

- Dominio (`internal/catalog`, `inventory`, `orders`, `payments`, `mainstore`): ≥ 80%.
- `platform` y `cmd`: sin umbral estricto.
- Reporte:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out | tail -1
go tool cover -html=coverage.out
```

---

## 4. Frontend SvelteKit

### 4.1 Unitarios (Vitest)

- Lógica pura: carrito, formato de precios, SEO/JSON-LD.
- Componentes: `ProductCard`, `Price`, `VariantSelector`.
- Mocks de `fetch`; no llamar a la API real.

```ts
import { describe, it, expect } from 'vitest';
import { formatPen } from '$lib/money';

describe('formatPen', () => {
  it('formatea céntimos como soles', () => {
    expect(formatPen(19900)).toBe('S/ 199.00');
  });
});
```

### 4.2 E2E (Playwright)

- Flujo: home → producto → agregar al carrito → checkout → thank-you.
- Culqi mockeado (no cobrar en E2E).
- Admin: login mockeado → dashboard → inventario.
- Smoke: rutas principales responden 200 sin errores de consola.

```ts
import { test, expect } from '@playwright/test';

test('compra como invitado', async ({ page }) => {
  await page.goto('/producto/anillo-aurora');
  await page.getByRole('button', { name: /agregar/i }).click();
  await page.goto('/checkout');
  await expect(page.getByText(/resumen/i)).toBeVisible();
});
```

### 4.3 Comandos

```bash
cd frontend
pnpm lint
pnpm check
pnpm test -- --run
pnpm exec playwright test
pnpm build
```

---

## 5. Linters y formatters

### 5.1 Go

- `gofmt` (formato).
- `goimports` (imports).
- `go vet` (análisis).
- `golangci-lint` (calidad).
- `govulncheck` (vulnerabilidades, en CI semanal).

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

### 5.2 Frontend

- ESLint 9 (flat config) con `eslint-plugin-svelte`.
- Prettier con `prettier-plugin-svelte`.
- `svelte-check` con TypeScript estricto.
- `pnpm audit` semanal.

`eslint.config.js` (base):

```js
import js from '@eslint/js';
import svelte from 'eslint-plugin-svelte';
import ts from 'typescript-eslint';

export default [
  js.configs.recommended,
  ...ts.configs.recommended,
  ...svelte.configs['flat/recommended'],
  {
    rules: {
      'no-console': ['warn', { allow: ['warn', 'error'] }],
      '@typescript-eslint/no-explicit-any': 'error',
    },
  },
];
```

`.prettierrc`:

```json
{
  "useTabs": false,
  "singleQuote": true,
  "trailingComma": "all",
  "printWidth": 100,
  "plugins": ["prettier-plugin-svelte"]
}
```

### 5.3 Markdown y YAML

- Prettier para Markdown/YAML.
- `yamllint` opcional.

---

## 6. Pre-commit hooks

Usar `lefthook` (rápido, un solo binario, paralelo).

`lefthook.yml`:

```yaml
pre-commit:
  parallel: true
  jobs:
    - name: gofmt
      glob: "backend/**/*.go"
      run: gofmt -w {staged_files}
      stage_fixed: true

    - name: golangci-lint
      glob: "backend/**/*.go"
      run: cd backend && golangci-lint run

    - name: prettier
      glob: "frontend/**/*.{ts,svelte,css,md,json}"
      run: cd frontend && pnpm prettier --write {staged_files}
      stage_fixed: true

    - name: eslint
      glob: "frontend/**/*.{ts,svelte}"
      run: cd frontend && pnpm eslint {staged_files}

    - name: svelte-check
      glob: "frontend/**/*.{ts,svelte}"
      run: cd frontend && pnpm check
```

Instalación:

```bash
brew install lefthook   # o descarga el binario
lefthook install
```

> No ejecutar tests completos en pre-commit (lento). Los tests van en CI y en `pre-push` si se desea.

---

## 7. Umbrales y calidad

| Métrica | Umbral |
|---|---|
| Cobertura dominio Go | ≥ 80% |
| Cobertura frontend | ≥ 70% en `src/lib` |
| Complejidad ciclomática (Go) | ≤ 15 por función |
| Duplicación | < 5% (revisión manual) |
| Vulnerabilidades críticas | 0 |
| Lighthouse performance | ≥ 95 |
| Lighthouse SEO | ≥ 95 |
| Lighthouse accessibility | ≥ 95 |

---

## 8. Definición de terminado (global)

- [ ] Test escrito antes o junto con el código.
- [ ] Tests unitarios verdes.
- [ ] Tests de integración verdes (si aplica).
- [ ] Lint y format sin cambios pendientes.
- [ ] Sin `TODO` sin issue asociado.
- [ ] Documentación actualizada (si cambia un contrato).
- [ ] ADR actualizado (si cambia una decisión).
- [ ] CI verde.
- [ ] Commit con mensaje convencional.

---

## 9. Anti-patrones a evitar

- Tests que solo verifican que el código no lanza excepción.
- Mocks que replican la implementación.
- Cobertura alta con asserts débiles.
- Tests dependientes del orden de ejecución.
- Tests que llaman a la tienda principal real.
- `sleep` para esperar; usar esperas deterministas.
- Ignorar `-race` en Go.
- Desactivar reglas de lint sin justificación documentada.
