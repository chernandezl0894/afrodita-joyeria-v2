# 24 — Hardening de producción

> Actualizado: 2026-12-04. PITR, retención de logs y alarmas de API/worker/sync.

## 1. DynamoDB PITR

Habilitado en:

- `afrodita-dev-catalog`
- `afrodita-dev-orders`
- `afrodita-dev-sync`

CDK:

```go
PointInTimeRecovery: jsii.Bool(true)
```

Esto permite restaurar a un punto en el tiempo dentro de la ventana de PITR de DynamoDB. Complementar con una política de backups/exportación si se requiere retención más larga.

## 2. Retención de logs

Todas las Lambdas tienen retención de **14 días**:

- API
- Worker de pagos
- Sync
- Web SSR

La métrica de sync se publica desde la Lambda con `cloudwatch:PutMetricData`; no se crea un log group explícito para evitar conflictos con el log group existente.

## 3. Alarmas

Todas notifican al topic SNS de checkout (`CheckoutAlerts`), suscrito al correo de alertas.

| Alarma | Métrica | Umbral |
|---|---|---|
| `api-5xx` | HTTP API 5xx | ≥ 10 en 2 de 3 ventanas de 5 min |
| `api-throttles` | `Lambda Throttles` del API | ≥ 1 en 5 min |
| `api-latency` | HTTP API `Latency` p99 | ≥ 8 s en 2 de 3 ventanas |
| `api-errors` | Errores de la Lambda API | ≥ 1 en 5 min |
| `web-errors` | Errores de la Lambda Web (SSR) | ≥ 1 en 5 min |
| `web-5xx` | CloudFront 5xx error rate | ≥ 1 % en 2 de 3 ventanas |
| `checkout-dlq` | Mensajes en DLQ | ≥ 1 |
| `checkout-queue-age` | Antigüedad de la cola | > 5 min |
| `checkout-worker-errors` | Errores del worker | ≥ 1 en 5 min |
| `sync-errors` | Errores de la Lambda sync | ≥ 1 en 5 min |
| `sync-stale` | Sin `sync.run.completed` | 30 min |
| `cleanup-errors` | Errores de la Lambda cleanup | ≥ 1 en 15 min |

Access logs del HTTP API: `/aws/apigateway/afrodita-<env>-api-access` (14 días).
Dashboards: `afrodita-<env>-api`, `afrodita-<env>-checkout`, `afrodita-<env>-web`.

El WAF es opt-in (`WAF_ENABLED=true`) porque su costo fijo no cabe en el presupuesto de $5/mes.
Con la cuota de concurrencia en 1.000 y el rate limit del stage, se prioriza access logs +
alarmas de throttles/latencia.

## 3.1 Rate limiting

El stage `$default` del HTTP API tiene:

```text
Rate limit: 50 req/s
Burst: 100
```

Aplica a todos los endpoints públicos. Si más adelante se necesita un límite distinto para checkout o reclamos, se puede separar por stage o usar WAF.

## 3.2 Headers de seguridad

CloudFront aplica a todos los behaviors:

- `Strict-Transport-Security: max-age=31536000; includeSubDomains`
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `Referrer-Policy: strict-origin-when-cross-origin`

No se configuró CSP para no romper scripts de Culqi/Fathom.

## 3.3 Limpieza de órdenes abandonadas

Lambda programada cada hora:

- `afrodita-dev-cleanup`.
- `pending_payment` con más de 24 horas → `cancelled`.
- `reserved` con más de 2 horas → cancela la orden en EC Shop y libera stock, luego `cancelled`.
- Si EC Shop falla, la orden se conserva para el siguiente intento.

### Sync stale

El Lambda de sync publica la métrica:

```text
Namespace: Afrodita/Sync
Metric: SyncSuccess
Unit: Count
```

Solo se publica cuando `Run` termina sin errores. La alarma se dispara si no hay una ejecución completa exitosa en 30 minutos.

> La primera vez que se despliega la alarma puede quedar en `ALARM` hasta que el sync programado publique la primera métrica (máximo 15 minutos). Después debería volver a `OK`.

## 3.4 IAM de deploy

Hay dos roles:

| Rol | Uso |
|---|---|
| `afrodita-github-deploy` | Break-glass con `AdministratorAccess`. Solo para emergencias. |
| `afrodita-github-deploy-scoped` | Rol usado por GitHub Actions. Permisos acotados. |

El rol scoped solo puede:

- CloudFormation sobre stacks `Afrodita*` (lectura amplia, escritura limitada).
- Asumir los roles de bootstrap de CDK.
- `iam:PassRole` sobre el rol de ejecución de CloudFormation.
- Leer la versión de bootstrap en SSM.
- Leer/escribir assets en el bucket de bootstrap.
- Publicar imágenes en el repositorio ECR de assets.

No tiene `AdministratorAccess`. El workflow `Infra Diff` usa `SCOPED_DEPLOY_ROLE_ARN` para validar permisos con `cdk diff`; el deploy normal usa `AWS_ROLE_ARN` apuntando al rol scoped.

La política se puede ajustar si CDK necesita un permiso nuevo. El rol admin queda como rollback.

## 4. Verificación

```bash
aws cloudwatch describe-alarms \
  --region us-east-1 \
  --alarm-name-prefix afrodita-dev \
  --query 'MetricAlarms[].{Name:AlarmName,State:StateValue,Metric:MetricName}' \
  --output table
```

PITR:

```bash
aws dynamodb describe-continuous-backups \
  --table-name afrodita-dev-orders \
  --region us-east-1 \
  --query 'ContinuousBackupsDescription.PointInTimeRecoveryDescription'
```

## 5. Pendientes

- Backups exportados a S3 si se requiere retención mayor a PITR.
- Rate limiting específico por endpoint si el límite global no alcanza.
- Revisar CSP cuando se estabilicen los scripts de terceros.
- Configurar Fathom y Search Console.

El replay de DLQ y la reconciliación de `sync_failed` están en [`25-dlq-reconciliacion.md`](25-dlq-reconciliacion.md).
