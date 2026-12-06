# 07 — Infraestructura con AWS CDK (Go)

> **Estado 2026-12-01:** el deploy real usa GitHub Variables/Secrets y un guard de configuración. Ver `docs/10-env-y-dominio.md` §11 y `docs/07` §13.

## 1. Decisiones

- **CDK v2 en Go** para mantener un solo lenguaje con el backend.
- Stacks separados por dominio para facilitar despliegues y rollback.
- Recursos con prefijo `afrodita-<env>`.
- `dev`: `RemovalPolicy.DESTROY`, logs 7 días.
- `prod`: `RemovalPolicy.RETAIN`, PITR, logs 14 días.
- Sin VPC, sin NAT, sin RDS.

---

## 2. Stacks

| Stack | Recursos |
|---|---|
| `Afrodita-<env>-Data` | DynamoDB `catalog`, `orders`, `sync`; bucket S3 de assets (opcional) |
| `Afrodita-<env>-Auth` | Cognito User Pool, cliente, dominio, grupo `admin` |
| `Afrodita-<env>-Api` | HTTP API, Lambdas `api/sync/confirm`, SQS + DLQ, Scheduler, alarmas |
| `Afrodita-<env>-Web` | Lambda SSR, CloudFront, Route 53 (opcional), ACM, S3 de estáticos |
| `Afrodita-<env>-Cicd` | Proveedor OIDC de GitHub y rol de despliegue |
| `Afrodita-<env>-Budget` | AWS Budgets y alarmas de costo |

Orden de despliegue:

```
Cicd → Data → Auth → Api → Web → Budget
```

---

## 3. Estructura

```
infra/
├── cmd/app/main.go
├── internal/
│   ├── config/config.go
│   └── stacks/
│       ├── data.go
│       ├── auth.go
│       ├── api.go
│       ├── web.go
│       ├── cicd.go
│       └── budget.go
├── cdk.json
└── go.mod
```

`cmd/app/main.go`:

```go
package main

import (
    "github.com/aws/aws-cdk-go/awscdk/v2"
    "github.com/cristhianjhl/afrodita/infra/internal/stacks"
)

func main() {
    app := awscdk.NewApp(nil)
    env := &awscdk.Environment{
        Account: jsii.String(os.Getenv("CDK_DEFAULT_ACCOUNT")),
        Region:  jsii.String(os.Getenv("CDK_DEFAULT_REGION")),
    }

    stacks.NewDataStack(app, "Afrodita-Dev-Data", env)
    stacks.NewAuthStack(app, "Afrodita-Dev-Auth", env)
    // ...
    app.Synth(nil)
}
```

---

## 4. Data Stack

### 4.1 DynamoDB

```go
table := awsdynamodb.NewTable(stack, jsii.String("CatalogTable"), &awsdynamodb.TableProps{
    TableName: jsii.String("afrodita-dev-catalog"),
    PartitionKey: &awsdynamodb.Attribute{
        Name: jsii.String("PK"),
        Type: awsdynamodb.AttributeType_STRING,
    },
    SortKey: &awsdynamodb.Attribute{
        Name: jsii.String("SK"),
        Type: awsdynamodb.AttributeType_STRING,
    },
    BillingMode: awsdynamodb.BillingMode_PAY_PER_REQUEST,
    PointInTimeRecovery: jsii.Bool(false), // true en prod
    RemovalPolicy: awscdk.RemovalPolicy_DESTROY, // RETAIN en prod
})
```

GSIs:

```go
table.AddGlobalSecondaryIndex(&awsdynamodb.GlobalSecondaryIndexProps{
    IndexName: jsii.String("gsi1"),
    PartitionKey: &awsdynamodb.Attribute{Name: jsii.String("gsi1pk"), Type: awsdynamodb.AttributeType_STRING},
    SortKey:      &awsdynamodb.Attribute{Name: jsii.String("gsi1sk"), Type: awsdynamodb.AttributeType_STRING},
})
```

Repetir para `orders` y `sync`.

### 4.2 S3 de assets (opcional)

- Bucket privado con OAC para CloudFront.
- Versionado desactivado en dev; activado en prod.
- `autoDeleteObjects` en dev.

---

## 5. Auth Stack

```go
pool := awscognito.NewUserPool(stack, jsii.String("AdminPool"), &awscognito.UserPoolProps{
    UserPoolName: jsii.String("afrodita-dev-admin"),
    SelfSignUpEnabled: jsii.Bool(false),
    SignInAliases: &awscognito.SignInAliases{Email: jsii.Bool(true)},
    PasswordPolicy: &awscognito.PasswordPolicy{
        MinLength: jsii.Number(12),
        RequireLowercase: jsii.Bool(true),
        RequireUppercase: jsii.Bool(true),
        RequireDigits: jsii.Bool(true),
        RequireSymbols: jsii.Bool(true),
    },
})

awscognito.NewUserPoolGroup(stack, jsii.String("AdminGroup"), &awscognito.UserPoolGroupProps{
    UserPool: pool,
    GroupName: jsii.String("admin"),
})
```

- Cliente sin secreto (SPA con PKCE).
- Dominio de Cognito para OIDC.
- Usuario admin creado manualmente o por script; nunca por auto-registro.

---

## 6. API Stack

### 6.1 Lambdas

```go
apiFn := awslambda.NewFunction(stack, jsii.String("ApiFn"), &awslambda.FunctionProps{
    FunctionName: jsii.String("afrodita-dev-api"),
    Runtime:      awslambda.Runtime_PROVIDED_AL2023(),
    Architecture: awslambda.Architecture_ARM_64(),
    Handler:      jsii.String("bootstrap"),
    Code:         awslambda.Code_FromAsset(jsii.String("../backend/dist/api.zip"), nil),
    MemorySize:   jsii.Number(256),
    Timeout:      awscdk.Duration_Seconds(jsii.Number(10)),
    Environment: &map[string]*string{
        "APP_ENV": jsii.String("dev"),
        "DYNAMODB_TABLE_CATALOG": jsii.String("afrodita-dev-catalog"),
        // ...
    },
})
```

- `syncFn`: 512 MB, timeout 60 s, concurrencia reservada 1.
- `confirmFn`: 256 MB, timeout 30 s, trigger SQS.
- Logs: `LogRetention_DAYS` 7 (dev) / 14 (prod).

### 6.2 HTTP API

```go
api := awsapigatewayv2.NewHttpApi(stack, jsii.String("HttpApi"), &awsapigatewayv2.HttpApiProps{
    ApiName: jsii.String("afrodita-dev-api"),
    CorsPreflight: &awsapigatewayv2.CorsPreflightOptions{
        AllowOrigins: jsii.Strings("https://afrodita-joyeria.com", "http://localhost:5173"),
        AllowMethods: jsii.Strings("GET", "POST", "OPTIONS"),
        AllowHeaders: jsii.Strings("Content-Type", "Authorization", "X-Idempotency-Key"),
        MaxAge: awscdk.Duration_Hours(jsii.Number(1)),
    },
})
```

- Integración Lambda para `ANY /{proxy+}` o rutas explícitas.
- JWT Authorizer para `/admin/*`.
- Throttling por stage: `rateLimit 50`, `burst 100`; checkout más bajo si es necesario.

### 6.3 SQS + DLQ

```go
dlq := awssqs.NewQueue(stack, jsii.String("OrderDlq"), &awssqs.QueueProps{
    QueueName: jsii.String("afrodita-dev-order-events-dlq"),
    RetentionPeriod: awscdk.Duration_Days(jsii.Number(14)),
})

queue := awssqs.NewQueue(stack, jsii.String("OrderQueue"), &awssqs.QueueProps{
    QueueName: jsii.String("afrodita-dev-order-events"),
    VisibilityTimeout: awscdk.Duration_Seconds(jsii.Number(60)),
    DeadLetterQueue: &awssqs.DeadLetterQueue{
        Queue: dlq,
        MaxReceiveCount: jsii.Number(5),
    },
})
```

### 6.4 EventBridge Scheduler

```go
awsscheduler.NewCfnSchedule(stack, jsii.String("SyncSchedule"), &awsscheduler.CfnScheduleProps{
    ScheduleExpression: jsii.String("rate(15 minutes)"),
    FlexibleTimeWindow: &awsscheduler.CfnSchedule_FlexibleTimeWindowProperty{Mode: jsii.String("OFF")},
    Target: &awsscheduler.CfnSchedule_TargetProperty{
        Arn: syncFn.FunctionArn(),
        RoleArn: schedulerRole.RoleArn(),
    },
})
```

### 6.5 Alarmas

- `api-5xx`: ≥ 10 respuestas 5xx en 2 de 3 ventanas de 5 min (evita ruido por errores aislados).
- `api-throttles`: ≥ 1 throttle de la Lambda API en 5 min.
- `api-latency`: p99 ≥ 8 s en 2 de 3 ventanas.
- `api-errors`, `web-errors`, `checkout-worker-errors`, `sync-errors`: ≥ 1 error en 5 min.
- `web-5xx`: CloudFront 5xx ≥ 1 % en 2 de 3 ventanas.
- `checkout-dlq` ≥ 1, `checkout-queue-age` > 5 min, `sync-stale` > 30 min.
- `Budget` > 50/80/100 %.

Notificar a un tema SNS con suscripción por email. Los dashboards de operación viven en
`afrodita-<env>-api`, `afrodita-<env>-checkout` y `afrodita-<env>-web`.

---

## 7. Web Stack

### 7.1 Lambda SSR

- Runtime Node 22.
- Lambda Web Adapter (capa oficial) o imagen de contenedor.
- Variables: `PUBLIC_SITE_URL`, `PUBLIC_API_BASE_URL`, `PUBLIC_CULQI_PUBLIC_KEY`, `PUBLIC_FATHOM_SITE_ID`, `PORT=3000`.
- Memoria 512 MB, timeout 15 s.
- ZIP con `build/`, `package.json` y `node_modules` de producción.

> La integración exacta de SvelteKit + Lambda Web Adapter se valida en Fase 2 contra la documentación vigente. Alternativa: `svelte-adapter-aws` si está mantenido.

### 7.2 CloudFront

Orígenes:

1. **Web Lambda Function URL** (SSR).
2. **S3** (assets estáticos, opcional).
3. **`ec-shop.store`** (imágenes `/storage/*`).

Behaviors:

| Path | Origen | Cache |
|---|---|---|
| `/storage/*` | `ec-shop.store` | 30 días |
| `/_app/immutable/*` | S3 o Lambda | 1 año |
| `/*` | Lambda SSR | 30–60 s |

- `ViewerProtocolPolicy: REDIRECT_TO_HTTPS`.
- Compresión habilitada.
- Response Headers Policy: HSTS, `X-Content-Type-Options`, `Referrer-Policy`, CSP.
- `www` → apex con CloudFront Function (301).

### 7.3 Route 53 + ACM (Route 53 opcional)

- **Opción A (recomendada):** hosted zone `afrodita-joyeria.com` en Route 53, certificado ACM en **us-east-1** con validación DNS, alias para apex y `www`, y `api.afrodita-joyeria.com`.
- **Opción B:** mantener el DNS en Namecheap. En ese caso el stack **no** crea la hosted zone; los registros `ALIAS`/`CNAME` y la validación ACM se agregan a mano. Ver `docs/10-env-y-dominio.md` §5.1.
- API: `api.afrodita-joyeria.com` con certificado en la región y dominio personalizado de API Gateway.
- Si se usa Route 53, el costo es ~$0.50/mes. Si no, $0.

---

## 8. Secretos

> SSM es opcional pero recomendado (y gratis). Alternativas: variables de entorno de Lambda (visibles en consola/CloudFormation) o Secrets Manager (~$0.40/secreto/mes). Ver `docs/10-env-y-dominio.md` §5.1.

No se escriben en CDK. Se crean una vez con AWS CLI:

```bash
aws ssm put-parameter \
  --name /afrodita/dev/culqi/secret-key \
  --type SecureString \
  --value "sk_test_..." \
  --region us-east-1
```

Parámetros:

| Nombre | Uso |
|---|---|
| `/afrodita/<env>/culqi/secret-key` | Cobros |
| `/afrodita/<env>/culqi/webhook-secret` | Validar webhook |
| `/afrodita/<env>/main-store/token` | API de la tienda principal |

Las Lambdas reciben el **nombre** del parámetro y lo leen con `GetParameter(WithDecryption: true)` al arrancar, cacheando el valor.

Política IAM: solo `ssm:GetParameter` sobre esos ARNs.

---

## 9. CI/CD (OIDC)

En el stack `Cicd`:

- `OpenIdConnectProvider` para `token.actions.githubusercontent.com`.
- Rol `afrodita-dev-github-deploy` con trust policy limitada a `repo:<org>/<repo>:ref:refs/heads/main` y `pull_request`.
- Permisos para CloudFormation, S3, CloudFront, Lambda, DynamoDB, API Gateway, SQS, Scheduler, Cognito, SSM, Route 53, ACM, IAM (solo lo necesario para CDK).
- Salida: `DeployRoleArn` para configurar en GitHub.

---

## 10. Bootstrap y despliegue local

```bash
# 1. Credenciales SSO
aws sso login --profile afrodita

# 2. Bootstrap (una vez por cuenta/región)
cd infra
cdk bootstrap aws://<account>/us-east-1 --profile afrodita

# 3. Sintetizar y diff
cdk synth --profile afrodita
cdk diff Afrodita-Dev-Data --profile afrodita

# 4. Desplegar por stack
cdk deploy Afrodita-Dev-Data --profile afrodita
```

Variables:

```bash
export CDK_DEFAULT_ACCOUNT=<account>
export CDK_DEFAULT_REGION=us-east-1

# Requeridas para un deploy (no para synth local sin cuenta):
export BUDGET_EMAIL=<email-de-presupuesto>
export ADMIN_EMAIL=<email-admin>
export COGNITO_DOMAIN_PREFIX=<prefijo-cognito>
export SESSION_SECRET="$(openssl rand -hex 32)"
```

En CI esas variables vienen de GitHub Variables/Secrets; el CDK falla si falta alguna al desplegar. Los valores no deben quedar en el código ni en la documentación.

---

## 11. Rollback

- `cdk deploy` falla → CloudFormation revierte el stack automáticamente.
- DynamoDB `Retain` en prod evita pérdida de datos al eliminar un stack.
- CloudFront permite cambiar el origen de vuelta a la versión anterior.
- DNS: mantener el TTL bajo (300 s) durante el cutover.
- Documentar en `docs/13-runbook-operaciones.md`.

---

## 12. Definición de terminado (infra)

- [ ] `cdk synth` sin errores.
- [ ] `cdk diff` revisado antes de cada deploy.
- [ ] Recursos con tags (`Project=afrodita`, `Env=<env>`, `Owner=cristhian`).
- [ ] Sin secretos en el código ni en CloudFormation.
- [ ] Alarmas y presupuesto configurados.
- [ ] Rol OIDC probado desde GitHub Actions.
- [ ] `dev` desplegado y accesible.

---

## 13. Configuración actual de despliegue (2026-12-01)

- Workflow: `.github/workflows/infra.yml`; el job `infra-deploy` corre en push a `main`.
- El job `infra-synth` de PR usa placeholders no sensibles y no despliega.
- Variables de GitHub usadas por el deploy:
  - `BUDGET_EMAIL`
  - `ADMIN_EMAIL`
  - `COGNITO_DOMAIN_PREFIX`
  - `CULQI_FAKE`, `CULQI_PUBLIC_KEY`, `CHECKOUT_DRY_RUN`
  - `AWS_ROLE_ARN`, `AWS_REGION`
- Secreto:
  - `SESSION_SECRET` (GitHub Actions Secrets), inyectado en el stack Web.
- El código de `infra/cmd/app/main.go` ya no contiene correo, ID de cuenta ni secreto de sesión; si falta la configuración en un deploy, falla explícitamente.
- Para rotar el secreto de sesión: `openssl rand -hex 32 | gh secret set SESSION_SECRET` y ejecutar un deploy. Las sesiones admin existentes se invalidan.
- El dominio comercial sigue en el stack anterior hasta el cutover; el preview v2 es `https://de8870zdv2cu4.cloudfront.net`.
