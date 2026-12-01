# Afrodita Joyería v2 — Documentación de diseño

> **Estado:** Hitos A–E completados — monorepo con backend Go, frontend SvelteKit 3 con SSR, infra CDK, CI/CD OIDC, sync real del catálogo, storefront con SEO y admin de solo lectura con Cognito.
>
> **Objetivo:** reemplazar la tienda Laravel actual (`~/crissis16/code/afrodita-joyeria-old`) por una tienda serverless en AWS con backend **Go** y frontend **SvelteKit**, manteniendo la sincronización con la tienda principal (`ec-shop.store`) y demostrando habilidades técnicas con un caso real (STAR).

---

## 1. Qué es este repositorio

Este repositorio contiene **el plan técnico completo** de la nueva tienda:

- Contexto de negocio y objetivos.
- Arquitectura y decisiones (ADRs).
- Contratos con la tienda principal.
- Modelo de datos en DynamoDB.
- Guías de backend Go, frontend SvelteKit e infraestructura CDK.
- Calidad: linters, formatters, tests-first y CI/CD.
- Variables de entorno, dominio y despliegue.
- Análisis de costos y narrativa STAR.
- Plan de implementación por fases y runbook.
- Guía de comportamiento para el agente LLM que guiará el desarrollo.

La idea es que, cuando empiece el desarrollo, el agente lea estos documentos y avance **un paso a la vez**, explicando el porqué, dando rutas exactas, código completo, comandos de prueba y criterios de aceptación.

---

## 2. Cómo usar esta documentación

### Orden de lectura recomendado

| Orden | Documento                                                                        | Para qué                                                                    |
| ----- | -------------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| 1     | [`docs/00-contexto-y-objetivos.md`](docs/00-contexto-y-objetivos.md)             | Entender el negocio, el alcance y los criterios de éxito                    |
| 2     | [`docs/01-arquitectura.md`](docs/01-arquitectura.md)                             | Ver la arquitectura completa y los flujos                                   |
| 3     | [`docs/02-adr.md`](docs/02-adr.md)                                               | Entender por qué se eligió cada tecnología                                  |
| 4     | [`docs/03-contratos-tienda-principal.md`](docs/03-contratos-tienda-principal.md) | Saber qué expone `ec-shop.store` y qué falta                                |
| 5     | [`docs/04-datos-dynamodb.md`](docs/04-datos-dynamodb.md)                         | Modelo de datos y patrones de acceso                                        |
| 6     | [`docs/05-backend-go.md`](docs/05-backend-go.md)                                 | Estructura y estándares del backend                                         |
| 7     | [`docs/06-frontend-sveltekit.md`](docs/06-frontend-sveltekit.md)                 | Rutas, SEO, carrito, checkout y analytics                                   |
| 8     | [`docs/07-infra-cdk.md`](docs/07-infra-cdk.md)                                   | Stacks, recursos y despliegue                                               |
| 9     | [`docs/08-ci-cd.md`](docs/08-ci-cd.md)                                           | GitHub Actions, OIDC y quality gates                                        |
| 10    | [`docs/09-testing-y-calidad.md`](docs/09-testing-y-calidad.md)                   | Tests-first, linters y formatters                                           |
| 11    | [`docs/10-env-y-dominio.md`](docs/10-env-y-dominio.md)                           | Variables `.env`, Namecheap, Route 53 (opcional), Culqi, Fathom (al lanzar) |
| 12    | [`docs/11-costos-y-star.md`](docs/11-costos-y-star.md)                           | Costos reales, ahorro y narrativa STAR                                      |
| 13    | [`docs/12-plan-de-fases.md`](docs/12-plan-de-fases.md)                           | Plan de implementación paso a paso                                          |
| 14    | [`docs/13-runbook-operaciones.md`](docs/13-runbook-operaciones.md)               | Qué hacer cuando algo falla                                                 |
| 15    | [`docs/14-guia-para-agente-llm.md`](docs/14-guia-para-agente-llm.md)             | Cómo debe comportarse el agente que te guíe                                 |
| 16    | [`docs/15-pendientes-y-roadmap.md`](docs/15-pendientes-y-roadmap.md)             | Pendientes, roadmap, correos, WhatsApp y mejoras futuras                    |
| 17    | [`docs/16-prompt-continuacion.md`](docs/16-prompt-continuacion.md)               | Prompt listo para continuar en otra sesión                                  |
| 18    | [`docs/17-dev-local.md`](docs/17-dev-local.md)                                   | Cómo probar la UI y el stack en local sin desplegar                         |

### Flujo de trabajo con el agente

1. Abre OpenCode en `~/crissis16/code/afrodita-joyeria-v2`.
2. Pega el contenido de [`PROMPT_INICIO.txt`](PROMPT_INICIO.txt).
3. El agente lee `README.md`, `docs/00`, `docs/01` y `docs/14`.
4. Avanza por las fases de [`docs/12-plan-de-fases.md`](docs/12-plan-de-fases.md), un paso a la vez.
5. Tú escribes el código o el agente lo escribe en modo pair; en ambos casos se ejecutan tests antes de avanzar.
6. Al final de cada fase se actualiza `PROGRESS.md` y se hace commit.

---

## 3. Decisiones clave

| Tema          | Decisión                                                                       |
| ------------- | ------------------------------------------------------------------------------ |
| **Backend**   | Go, Lambda `provided.al2023`, ARM64, router `chi`, SDK AWS v2                  |
| **Frontend**  | SvelteKit 3 + Svelte 5, Vite 8, SSR en Lambda + CloudFront, Tailwind CSS v4    |
| **Datos**     | DynamoDB on-demand, 3 tablas: `catalog`, `orders`, `sync`                      |
| **API**       | API Gateway HTTP API v2 + JWT Authorizer para admin                            |
| **Sync**      | Pull incremental cada 15 min + reconciliación diaria                           |
| **Ventas**    | Saga reserva → cobro → confirmación; SQS + DLQ para reintentos                 |
| **Pagos**     | Culqi (tokenización en frontend, cargo en Lambda)                              |
| **Auth**      | Checkout invitado; Cognito solo para admin (grupo `admin`)                     |
| **Analytics** | Fathom hosted (`usefathom.com`), cookieless, **se activa al lanzar**           |
| **Imágenes**  | CloudFront con origen `ec-shop.store/storage/*`                                |
| **Infra**     | AWS CDK en Go, GitHub Actions con OIDC, sin secretos estáticos                 |
| **Dominio**   | `afrodita-joyeria.com` en Namecheap; DNS en Route 53 (recomendado) o Namecheap |
| **Costo AWS** | ≤ $3/mes con 0 tráfico; Fathom al lanzar (~$15/mes) aparte                     |
| **Calidad**   | Tests-first, golangci-lint, ESLint, Prettier, svelte-check, Playwright         |

---

## 4. Estructura objetivo del monorepo

```
afrodita-joyeria-v2/
├── README.md
├── PROGRESS.md                 # plantilla de seguimiento incluida
├── PROMPT_INICIO.txt           # prompt para pegar en OpenCode
├── docs/                       # esta documentación
├── backend/                    # Go
│   ├── cmd/api/
│   ├── cmd/sync/
│   ├── cmd/confirm/
│   ├── cmd/seed/
│   ├── internal/
│   ├── go.mod
│   ├── .golangci.yml
│   └── Makefile
├── frontend/                   # SvelteKit
│   ├── src/
│   ├── static/
│   ├── package.json
│   ├── svelte.config.js
│   ├── vite.config.ts
│   ├── eslint.config.js
│   ├── .prettierrc
│   └── playwright.config.ts
├── infra/                      # AWS CDK en Go
│   ├── cmd/app/
│   ├── internal/stacks/
│   ├── cdk.json
│   └── go.mod
├── .github/workflows/
├── .editorconfig
├── .gitignore
└── Makefile
```

---

## 5. Requisitos previos (se instalan en Fase 1)

| Herramienta       | Versión mínima                     | Uso                                     |
| ----------------- | ---------------------------------- | --------------------------------------- |
| Go                | última estable (fijar en `go.mod`) | Backend                                 |
| Node.js           | 22 LTS                             | Frontend                                |
| pnpm              | 9+                                 | Gestor de paquetes del frontend         |
| AWS CLI v2        | 2.x                                | AWS                                     |
| AWS CDK           | 2.x                                | Infraestructura                         |
| Docker            | 24+                                | DynamoDB Local y pruebas de integración |
| GitHub CLI (`gh`) | 2.x                                | Repositorio y OIDC                      |
| `golangci-lint`   | 1.60+                              | Linter Go                               |
| `lefthook`        | 1.x                                | Git hooks                               |
| `jq`              | 1.7+                               | Scripts                                 |

Opcional: `dynamodb-local`, `artillery` o `k6` para pruebas de carga.

---

## 6. Convenciones del proyecto

- **Idioma:** documentación y UI en español; código, nombres de variables y commits en inglés.
- **Commits:** [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `test:`, `docs:`, `chore:`, `refactor:`).
- **Ramas:** trunk-based; ramas cortas `feat/...`, `fix/...`; PR obligatorio.
- **Dinero:** enteros en céntimos (PEN), nunca floats.
- **Fechas:** UTC en persistencia, `America/Lima` solo en presentación.
- **Secretos:** nunca en el repo; SSM Parameter Store en AWS, `.env.local` en local.
- **Tests:** ningún cambio se considera terminado sin test que lo demuestre.
- **Infra:** todo recurso se define en CDK; nada creado a mano en la consola salvo lo documentado (Route 53, SSM, presupuesto).

---

## 7. Estado del proyecto

| Fase                          | Estado                                            |
| ----------------------------- | ------------------------------------------------- |
| Documentación                 | ✅ Completa                                       |
| Hito A — Fundaciones + CI/CD  | ✅ Completo                                       |
| Hito B — Web mínima + alertas | ✅ Completo                                       |
| Hito C — Sync + catálogo      | ✅ Completo                                       |
| Hito D — Storefront SSR + SEO | ✅ Completo                                       |
| Hito E — Admin de solo lectura | ✅ Completo                                      |
| Hito F — Checkout             | 🟡 UI lista; modo prueba hasta asociar dominio    |
| Fase 0 — Preparación          | 🟡 DNS/baseline pendientes                        |
| Fase 1 — Calidad base         | ✅ Completo (Playwright y lefthook pendientes)    |
| Fase 2 — Infra base           | ✅ Data/Auth/Api/Web/Sync/Cicd/Budget             |
| Fase 3 — Catálogo + sync      | ✅ Completo (alarma stale pendiente)              |
| Fase 4 — Storefront           | ✅ Completo (Lighthouse pendiente)                |
| Fase 5 — Checkout             | 🟡 UI y backend listos; modo prueba/dominio       |
| Fase 6 — Admin                | ✅ Completo (solo lectura)                        |
| Fase 7 — Hardening            | ⏳ Pendiente                                      |
| Fase 8 — Cutover              | ⏳ Pendiente                                      |

---

## 8. Pendientes conocidos

| Pendiente                                            | Estado                             | Dónde se resuelve          |
| ---------------------------------------------------- | ---------------------------------- | -------------------------- |
| Token y `brand_id` de `ec-shop.store`                | Pendiente; el usuario los agregará | Fase 0 / Fase 3            |
| Endpoints de inventario batch y confirmación de pago | **Aprobados**, no implementados    | Fase 5                     |
| Fathom                                               | Se activa al lanzar                | Fase 8                     |
| DNS: Route 53 o Namecheap                            | Decisión pendiente                 | Fase 0 / Fase 2            |
| Culqi en modo test                                   | El usuario tiene las llaves        | Fase 5                     |
| Hostinger anual confirmado                           | €131.88/año                        | `docs/11-costos-y-star.md` |

---

## 9. Resumen de una frase

Una tienda de joyería pequeña, con SEO cuidado, checkout invitado, stock sincronizado con la tienda principal y costo de infraestructura cercano a cero, construida como proyecto de portafolio con decisiones documentadas y calidad de producción.

opencode -s ses_dd20cb513ffe4k48H8Frc1bAzi
