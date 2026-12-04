# 10 — Entornos, variables y dominio

## 1. Entornos

| Entorno | Uso | Archivo | Secretos |
|---|---|---|---|
| **local** | Desarrollo en tu máquina | `.env.local` (no se commitea) | Valores de prueba |
| **dev** | AWS, demos, E2E | Variables de Lambda/CDK | SSM |
| **prod** | Producción | Variables de Lambda/CDK | SSM |

Nunca se commitea ningún `.env` real. Solo `.env.example` con placeholders.

---

## 2. Variables del backend

### 2.1 `backend/.env.example`

```dotenv
# Entorno
APP_ENV=local
LOG_LEVEL=debug
AWS_REGION=us-east-1

# DynamoDB
DYNAMODB_TABLE_CATALOG=afrodita-local-catalog
DYNAMODB_TABLE_ORDERS=afrodita-local-orders
DYNAMODB_TABLE_SYNC=afrodita-local-sync
AWS_ENDPOINT_URL_DYNAMODB=http://localhost:8000

# Tienda principal
MAIN_STORE_BASE_URL=https://ec-shop.store
MAIN_STORE_TOKEN=<token-de-la-tienda-principal>
MAIN_STORE_BRAND_ID=1

# Culqi
CULQI_BASE_URL=https://api.culqi.com/v2
CULQI_SECRET_KEY=<secreto-de-culqi>
CULQI_WEBHOOK_SECRET=<secreto-de-webhook>

# Colas
SQS_CONFIRM_QUEUE_URL=http://localhost:9324/queue/afrodita-local-order-events

# Dominio y negocio
SITE_URL=http://localhost:5173
CURRENCY=PEN
SYNC_INTERVAL_MINUTES=15

# Cognito (admin)
COGNITO_REGION=us-east-1
COGNITO_USER_POOL_ID=us-east-1_xxxxx
COGNITO_CLIENT_ID=xxxxxxxxxxxxxxxxxxxxxxxxxx
ADMIN_EMAILS=admin@afrodita-joyeria.com
```

### 2.2 Tabla de variables

| Variable | Secreto | Dónde se obtiene | Uso |
|---|---|---|---|
| `APP_ENV` | No | `local`/`dev`/`prod` | Comportamiento |
| `LOG_LEVEL` | No | `debug`/`info`/`warn` | Logs |
| `AWS_REGION` | No | `us-east-1` | SDK |
| `DYNAMODB_TABLE_CATALOG` | No | CDK | Tabla catálogo |
| `DYNAMODB_TABLE_ORDERS` | No | CDK | Tabla órdenes |
| `DYNAMODB_TABLE_SYNC` | No | CDK | Tabla sync |
| `MAIN_STORE_BASE_URL` | No | `https://ec-shop.store` | API origen |
| `MAIN_STORE_TOKEN` | **Sí** | Admin de `ec-shop.store` | Sanctum Bearer |
| `MAIN_STORE_BRAND_ID` | No | Admin de `ec-shop.store` | Marca de Afrodita |
| `CULQI_BASE_URL` | No | `https://api.culqi.com/v2` | API Culqi |
| `CULQI_SECRET_KEY` | **Sí** | Panel Culqi | Cobros |
| `CULQI_WEBHOOK_SECRET` | **Sí** | Panel Culqi | Validar webhook |
| `SQS_CONFIRM_QUEUE_URL` | No | CDK | Cola de eventos |
| `SITE_URL` | No | `https://afrodita-joyeria.com` | Enlaces |
| `CURRENCY` | No | `PEN` | Moneda |
| `SYNC_INTERVAL_MINUTES` | No | `15` | Frecuencia |
| `COGNITO_REGION` | No | CDK | Auth admin |
| `COGNITO_USER_POOL_ID` | No | CDK | Auth admin |
| `COGNITO_CLIENT_ID` | No | CDK | Auth admin |
| `ADMIN_EMAILS` | No | Tu email | Notificaciones/alerta |

---

## 3. Variables del frontend

### 3.1 `frontend/.env.example`

```dotenv
PUBLIC_SITE_URL=http://localhost:5173
PUBLIC_API_BASE_URL=http://localhost:8080
PUBLIC_CULQI_PUBLIC_KEY=pk_test_reemplazar
PUBLIC_FATHOM_SITE_ID=            # opcional; solo al lanzar
PUBLIC_COGNITO_REGION=us-east-1
PUBLIC_COGNITO_USER_POOL_ID=us-east-1_xxxxx
PUBLIC_COGNITO_CLIENT_ID=xxxxxxxxxxxxxxxxxxxxxxxxxx
PUBLIC_COGNITO_DOMAIN=afrodita-dev-admin.auth.us-east-1.amazoncognito.com
```

### 3.2 Regla de oro

Todo lo que empieza con `PUBLIC_` **se expone al navegador**. Nunca poner:

- `CULQI_SECRET_KEY`
- `MAIN_STORE_TOKEN`
- `CULQI_WEBHOOK_SECRET`
- Credenciales de AWS

La `PUBLIC_CULQI_PUBLIC_KEY` sí puede ir en el frontend.

| Variable | Uso |
|---|---|
| `PUBLIC_SITE_URL` | Canonical, OG, sitemap |
| `PUBLIC_API_BASE_URL` | Llamadas del navegador |
| `PUBLIC_CULQI_PUBLIC_KEY` | Tokenización |
| `PUBLIC_FATHOM_SITE_ID` | Site ID de Fathom (opcional; sin valor no carga analytics) |
| `PUBLIC_COGNITO_*` | Login admin |

---

## 4. Variables de infraestructura

### 4.1 `infra/.env.example`

```dotenv
CDK_DEFAULT_ACCOUNT=123456789012
CDK_DEFAULT_REGION=us-east-1
DOMAIN_NAME=afrodita-joyeria.com
HOSTED_ZONE_ID=ZXXXXXXXXXXXXX
GITHUB_ORG=cristhianjhl
GITHUB_REPO=afrodita-joyeria
ALERT_EMAIL=admin@afrodita-joyeria.com
```

| Variable | Uso |
|---|---|
| `CDK_DEFAULT_ACCOUNT` | Cuenta AWS |
| `CDK_DEFAULT_REGION` | Región |
| `DOMAIN_NAME` | Dominio raíz |
| `HOSTED_ZONE_ID` | Route 53 (opcional; vacío si el DNS se queda en Namecheap) |
| `GITHUB_ORG` / `GITHUB_REPO` | Trust policy OIDC |
| `ALERT_EMAIL` | Suscripción SNS |

Las credenciales de AWS se obtienen con **AWS SSO** en local y **OIDC** en CI. No van en `.env`.

---

## 5. Secretos en AWS SSM

Crear una vez por entorno:

```bash
aws ssm put-parameter \
  --name /afrodita/dev/culqi/secret-key \
  --type SecureString \
  --value "sk_test_..." \
  --region us-east-1

aws ssm put-parameter \
  --name /afrodita/dev/culqi/webhook-secret \
  --type SecureString \
  --value "..." \
  --region us-east-1

aws ssm put-parameter \
  --name /afrodita/dev/main-store/token \
  --type SecureString \
  --value "..." \
  --region us-east-1

aws ssm put-parameter \
  --name /afrodita/dev/ecshop/webhook-secret \
  --type SecureString \
  --value "..." \
  --region us-east-1
```

- Las Lambdas leen el parámetro al arrancar y lo cachean.
- Rotar = `put-parameter` con nueva versión + reiniciar Lambdas (nueva deployment o invocación en frío).
- IAM: solo `ssm:GetParameter` sobre `/afrodita/<env>/*`.

---

## 5.1 ¿Route 53 y SSM son obligatorios?

**Respuesta corta:** no. El dominio en Namecheap **no obliga** a usar Route 53, y SSM es recomendable pero no imprescindible.

### Route 53 (DNS)

Route 53 es **solo hosting de DNS**. El dominio sigue registrado en Namecheap; lo que cambia es dónde viven los registros.

| Opción | Ventajas | Desventajas | Costo |
|---|---|---|---|
| **Route 53 (recomendado)** | Todo se gestiona en CDK; alias de apex; validación ACM automática; health checks; reproducible | +$0.50/mes; hay que migrar los nameservers | ~$0.50/mes |
| **DNS en Namecheap** | Sin costo extra; no se tocan nameservers | Los registros se crean a mano; CDK no gestiona DNS; el alias del apex depende del soporte de `ALIAS` en Namecheap | $0 |

Si te quedas con Namecheap:

1. Crea el certificado ACM en **us-east-1** y agrega el `CNAME` de validación en Namecheap.
2. Crea un `ALIAS` en el apex (`@`) apuntando al dominio de CloudFront (Namecheap soporta `ALIAS` en el root; verifica que siga disponible en tu panel).
3. Crea un `CNAME` para `www` apuntando a CloudFront.
4. **No cambies los nameservers.** Mantén MX/TXT intactos.
5. Si Namecheap no permite `ALIAS` en el apex, usa `www` como canónico y redirige el apex, o mueve el DNS a Route 53.

**Recomendación para este proyecto:** usar Route 53. El costo es ~$0.50/mes y permite que el stack `Web` cree la zona, el certificado y los registros de forma reproducible, lo cual suma para el portafolio. Si el objetivo es minimizar servicios, Namecheap es válido.

### SSM Parameter Store (secretos)

| Opción | Ventajas | Desventajas | Costo |
|---|---|---|---|
| **SSM SecureString (recomendado)** | Gratis (standard); auditoría; rotación simple; el secreto no queda en CloudFormation | Hay que crear los parámetros una vez | $0 |
| Variables de entorno de Lambda | Simple | Visibles en la consola y en CloudFormation; rotación manual; menos auditable | $0 |
| Secrets Manager | Rotación automática; integración nativa | $0.40 por secreto/mes + llamadas | ~$1.20/mes por 3 secretos |

**Recomendación:** SSM SecureString. Es gratis, mantiene los secretos fuera del código y de CloudFormation, y demuestra buenas prácticas. No es obligatorio, pero es la opción correcta para un proyecto de portafolio.

> Conclusión: **Route 53 es opcional** (recomendado por automatización); **SSM es opcional pero recomendado** (y gratis). Tener el dominio en Namecheap no cambia nada de esto.

---

## 6. Dominio: Namecheap → Route 53 (opcional)

> **Crítico:** al cambiar los nameservers se pierden los registros DNS que no se hayan copiado. Antes de tocar nada, inventaria **todos** los registros actuales, incluidos los de correo.

### 6.1 Inventario previo (Namecheap)

En **Domain → Advanced DNS**, copia y guarda:

- Registros `A` y `CNAME` del sitio y subdominios.
- Registros `MX` (correo).
- Registros `TXT` (SPF, DKIM, DMARC, verificación de Google/Meta).
- Cualquier `SRV` o `CAA`.

### 6.2 Crear la hosted zone en Route 53

```bash
aws route53 create-hosted-zone \
  --name afrodita-joyeria.com \
  --caller-reference afrodita-$(date +%s)
```

Anota los 4 nameservers (`NS`) que devuelve.

### 6.3 Recrear los registros en Route 53

- Primero los de correo y verificación (**idénticos** a Namecheap).
- El `A`/`ALIAS` del sitio se cambia al CloudFront **solo en el cutover**.
- Mantén el `A` actual apuntando al VPS hasta que la nueva tienda esté validada.

### 6.4 Cambiar nameservers en Namecheap

1. Namecheap → Domain List → `afrodita-joyeria.com` → **Manage**.
2. Sección **Nameservers** → **Custom DNS**.
3. Pega los 4 NS de Route 53.
4. Guarda y espera propagación (puede tardar hasta 48 h; normalmente < 1 h).

Verificar:

```bash
dig +short NS afrodita-joyeria.com
dig +short MX afrodita-joyeria.com
dig +short TXT afrodita-joyeria.com
```

### 6.5 Certificado ACM

- Crear certificado en **us-east-1** para CloudFront.
- Incluir `afrodita-joyeria.com` y `www.afrodita-joyeria.com`.
- Validación DNS (Route 53 la crea automáticamente).
- Para la API (`api.afrodita-joyeria.com`), certificado en la región de API Gateway.

### 6.6 Cutover

1. Bajar el TTL del `A` actual a 300 s al menos 24 h antes.
2. Desplegar la nueva tienda y probar con el dominio de CloudFront (`dxxxx.cloudfront.net`) usando el header `Host` o un alias temporal.
3. Cambiar el `A`/`ALIAS` del apex a CloudFront.
4. Verificar home, producto, checkout y sitemap.
5. Mantener el VPS antiguo encendido 2 semanas.
6. Rollback: volver a poner la IP del VPS en el `A`.

---

## 7. Culqi

El checkout usa **Custom Checkout** + **Culqi3DS**. No usa Checkout V4.

### Integración

1. Entrar al panel de Culqi.
2. Copiar:
   - **Public key** (`pk_test_...` o `pk_live_...`) → `CULQI_PUBLIC_KEY` en GitHub / `PUBLIC_CULQI_PUBLIC_KEY` en el frontend.
   - **Secret key** (`sk_test_...` o `sk_live_...`) → SSM `/afrodita/<env>/culqi/secret-key`.
3. El checkout genera `device_finger_print_id`, envía `antifraud_details` y maneja `action_code=REVIEW` con Culqi3DS.
4. Si Culqi responde 3DS, el frontend abre la autenticación y reenvía el cargo con `authentication_3DS`.
5. Probar primero con llaves de integración y tarjetas de prueba.
6. Pasar a llaves live solo siguiendo `docs/20-culqi-produccion.md`.

> La API v1 de Culqi se usa para cargos (`POST /v2/charges`). Los webhooks no están implementados; la reconciliación es por orden y worker SQS.

---

## 8. Fathom (al lanzar)

> No se configura durante el desarrollo. Se activa en la Fase 8, al lanzar. Si `PUBLIC_FATHOM_SITE_ID` está vacío, el script no se carga.

1. Crear cuenta en `usefathom.com`.
2. Crear un sitio para `afrodita-joyeria.com`.
3. Copiar el **Site ID** → `PUBLIC_FATHOM_SITE_ID`.
4. Verificar que el script carga y registra pageviews.
5. Configurar eventos personalizados (`add_to_cart`, `purchase`, etc.).
6. No se necesita banner de cookies.

---

## 9. Token de la tienda principal

> **Estado:** pendiente. El usuario todavía no tiene el token ni el `brand_id`; los agregará antes de la Fase 3.

En `ec-shop.store`:

1. Crear/verificar un `StoreIntegration` para Afrodita con el `brand_id` correcto.
2. Generar un token Sanctum con abilities:
   - `catalog-sync:read`
   - `inventory-sync:read`
   - `orders-sync:read`
3. Guardar el token en SSM `/afrodita/<env>/main-store/token`.
4. Confirmar el `brand_id` y ponerlo en `MAIN_STORE_BRAND_ID`.
5. Probar:

```bash
curl -s -H "Authorization: Bearer $TOKEN" \
  "https://ec-shop.store/api/v1/sync/inventory?per_page=1" | jq
```

---

## 10. Cognito (admin)

1. Desplegar el stack `Auth`.
2. Crear el usuario admin:

```bash
aws cognito-idp admin-create-user \
  --user-pool-id <pool-id> \
  --username admin@afrodita-joyeria.com \
  --user-attributes Name=email,Value=admin@afrodita-joyeria.com Name=email_verified,Value=true \
  --message-action SUPPRESS
```

3. Asignar contraseña temporal y agregar al grupo `admin`:

```bash
aws cognito-idp admin-add-user-to-group \
  --user-pool-id <pool-id> \
  --username admin@afrodita-joyeria.com \
  --group-name admin
```

4. Configurar el dominio de Cognito y las variables `PUBLIC_COGNITO_*`.
5. Probar login en `/admin/login`.

---

## 11. GitHub OIDC

1. Desplegar el stack `Cicd` con credenciales de administrador.
2. Copiar el ARN del rol.
3. GitHub → Settings → Actions → **Variables**:
   - `AWS_ROLE_ARN` (ARN del rol OIDC)
   - `AWS_REGION=us-east-1`
   - `BUDGET_EMAIL`
   - `ADMIN_EMAIL`
   - `COGNITO_DOMAIN_PREFIX`
   - `CULQI_FAKE`
   - `CULQI_PUBLIC_KEY`
   - `CHECKOUT_DRY_RUN`
4. GitHub → Settings → Actions → **Secrets**:
   - `SESSION_SECRET` (generar con `openssl rand -hex 32`)
5. El workflow `infra.yml` inyecta esas variables en el job de deploy. El CDK falla a propósito si faltan `BUDGET_EMAIL`, `ADMIN_EMAIL`, `COGNITO_DOMAIN_PREFIX` o `SESSION_SECRET`.
6. Verificar que el workflow asume el rol sin access keys estáticas.
7. Revisar la trust policy (repositorio y rama).

---

## 12. Desarrollo local

### 12.1 Backend

```bash
cd backend
cp .env.example .env.local

# DynamoDB Local
docker compose -f docker-compose.test.yml up -d

# Crear tablas locales (script de Fase 2)
go run ./cmd/seed

# API local
go run ./cmd/api
# http://localhost:8080/health
```

### 12.2 Frontend

```bash
cd frontend
cp .env.example .env.local
pnpm install
pnpm dev
# http://localhost:5173
```

### 12.3 Puertos

| Servicio | Puerto |
|---|---|
| API Go | 8080 |
| SvelteKit | 5173 |
| DynamoDB Local | 8000 |
| ElasticMQ (SQS local, opcional) | 9324 |

---

## 13. Checklist de configuración

- [ ] AWS SSO configurado.
- [ ] CDK bootstrap ejecutado.
- [ ] Decidido el DNS: Route 53 (recomendado) o Namecheap.
- [ ] Hosted zone creada y nameservers cambiados (si Route 53) **o** ALIAS/CNAME configurados en Namecheap.
- [ ] Registros MX/TXT copiados y verificados.
- [ ] Certificado ACM emitido.
- [ ] Parámetros SSM creados (3).
- [x] Token y `brand_id` de la tienda principal configurados.
- [x] Culqi en modo test probado.
- [ ] Fathom Site ID configurado (solo al lanzar).
- [x] Usuario admin de Cognito creado y en grupo `admin`.
- [x] Variables y secretos de GitHub configurados.
- [x] Presupuesto AWS con alertas.

---

## 14. Estado actual del despliegue (2026-12-01)

- **Preview v2:** `https://de8870zdv2cu4.cloudfront.net`
- **Dominio comercial:** `https://afrodita-joyeria.com/` sigue apuntando al stack anterior (nginx/Laravel) hasta el cutover; no asumir que el dominio ya sirve la v2.
- **API:** `https://deqifh3xn5.execute-api.us-east-1.amazonaws.com`
- **Web stack:** `AfroditaDevWeb`
- **Checkout:** `CHECKOUT_DRY_RUN=true`; no cobra ni reserva stock.
- **Variable `CULQI_FAKE`:** `false` en GitHub, pero el dry-run mantiene el checkout sin cobro real.
- **Sesión admin:** `SESSION_SECRET` se inyecta desde GitHub Actions Secrets y ya fue rotado; no hay fallback en el código.
- **Configuración de deploy:** `BUDGET_EMAIL`, `ADMIN_EMAIL` y `COGNITO_DOMAIN_PREFIX` viven en GitHub Variables; no en el código.
- **Historial Git:** los valores antiguos (correo/ID de cuenta y secreto de sesión previo) permanecen en commits históricos. El secreto anterior ya no es válido; una purga total requiere reescritura de historial coordinada.
- **Documentación de continuidad:** `docs/16-prompt-continuacion.md`, `docs/18-ui-storefront.md` y `PROGRESS.md`.
