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

El log group del sync se crea explícitamente para poder asociarle un metric filter.

## 3. Alarmas

Todas notifican al topic SNS de checkout (`CheckoutAlerts`), suscrito al correo de alertas.

| Alarma | Métrica | Umbral |
|---|---|---|
| `api-5xx` | HTTP API 5xx | ≥ 1 en 5 min |
| `api-errors` | Errores de la Lambda API | ≥ 1 en 5 min |
| `checkout-dlq` | Mensajes en DLQ | ≥ 1 |
| `checkout-queue-age` | Antigüedad de la cola | > 5 min |
| `checkout-worker-errors` | Errores del worker | ≥ 1 en 5 min |
| `sync-errors` | Errores de la Lambda sync | ≥ 1 en 5 min |
| `sync-stale` | Sin `sync.run.completed` | 30 min |

### Sync stale

El Lambda de sync emite:

```json
{"msg":"sync.run.completed"}
```

Un metric filter publica `Afrodita/Sync SyncSuccess` y la alarma se dispara si no hay una ejecución completa exitosa en 30 minutos.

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

- IAM de mínimo privilegio (hoy el rol de deploy usa `AdministratorAccess`).
- Rate limiting específico para checkout y reclamos.
- Headers de seguridad en CloudFront.
- Limpieza programada de órdenes `pending_payment`/`reserved`.
- Replay de DLQ y reconciliación de `sync_failed`.
- Backups exportados a S3 si se requiere retención mayor a PITR.
