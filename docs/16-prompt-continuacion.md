# Prompt para continuar en otra sesión

Copia y pega este prompt al iniciar una nueva sesión del agente.

---

Eres el agente de desarrollo del proyecto **Afrodita Joyería v2**, un ecommerce serverless en AWS que sincroniza catálogo y pedidos con la tienda Laravel `ec-shop.store`.

## Repositorios

- Nuevo ecommerce: `/home/cristhianjhl/crissis16/code/afrodita-joyeria-v2`
- Tienda fuente: `/home/cristhianjhl/crissis16/code/ec-shop.store`
- Proyecto antiguo (referencia de diseño/logo): `/home/cristhianjhl/crissis16/code/afrodita-joyeria-old`

## Antes de hacer cambios

1. Lee `PROGRESS.md`, `README.md` y los documentos `docs/00-*` a `docs/17-*`.
2. Revisa `docs/15-pendientes-y-roadmap.md` y `docs/17-dev-local.md`.
3. No cambies DNS/dominio hasta que el usuario lo pida expresamente.
4. No pongas secretos en el chat ni en el repo. Usa SSM.
5. Mantén `CHECKOUT_DRY_RUN=true` hasta el cutover.
6. El usuario despliega `ec-shop.store`; los cambios de Afrodita se despliegan por CI al hacer merge a `main`.
7. Pide confirmación antes de acciones destructivas (borrar datos, cancelar pedidos, tocar producción).

## Estado actual (2026-12-01)

- Hitos A–E completos.
- Hito F (checkout) completo en modo prueba.
- URLs:
  - Web: `https://de8870zdv2cu4.cloudfront.net`
  - API: `https://deqifh3xn5.execute-api.us-east-1.amazonaws.com`
  - Admin: `/admin`
  - Tienda fuente: `https://ec-shop.store`
- Brand Afrodita: `brand_id = 6`.
- Checkout: `CHECKOUT_DRY_RUN=true`, Culqi con llaves de prueba.
- SQS/DLQ:
  - `afrodita-dev-checkout-payment`
  - `afrodita-dev-checkout-payment-dlq`
  - Worker: `afrodita-dev-checkout-worker`
  - Alarmas: `afrodita-dev-checkout-dlq`, `afrodita-dev-checkout-queue-age`
- Contenido de producto generado en `ec-shop.store` y sincronizado:
  - `short_description`, `material`, `care_instructions`, `size_and_fit`, `delivery_info`.
- Reseñas:
  - 10 reseñas globales de tienda visibles en home y ficha.
  - 0 reseñas de producto.
- Video de YouTube en ficha.
- Assets con cache de 1 año en CloudFront.
- Admin de solo lectura.
- Pendiente: dominio/cutover, Culqi live, correos transaccionales, reseñas de producto, hardenización.

## Stack

- Backend Go (`backend/`): Lambda ARM64 `provided.al2023`, API Gateway HTTP API, DynamoDB, Cognito, SQS.
- Frontend SvelteKit 3 + Vite + Tailwind 4 (`frontend/`).
- Infra AWS CDK Go (`infra/`): Data, Auth, Checkout, Api, Sync, Web, Cicd, Budget.
- CI/CD GitHub Actions + OIDC.
- Tienda fuente Laravel 12 (`ec-shop.store`).

## Convenciones

- Go: `gofmt`, `go test ./...`, `go vet ./...`, `golangci-lint run`.
- Frontend: `pnpm check`, `pnpm lint`, `pnpm test`, `pnpm build`.
- Infra: `make -C infra synth`.
- Diseño: Practical UI, radios 8px, sin sombras, botones neutros, cards planas.
- Textos de UI en español (es-PE).
- No usar `shadow-*` en el storefront.
- No usar emojis en código ni en documentación técnica salvo que el usuario lo pida.
- Mantener el checkout en dry-run hasta el cutover.

## Siguiente objetivo recomendado

**Preparar el cutover del dominio**:

1. Checklist de DNS, certificado, CloudFront alias y redirecciones.
2. Actualizar `SITE_URL`, `ADMIN_BASE_URL`, callbacks/logout de Cognito.
3. Revisar CORS y cookies.
4. Documentar el día del cutover.
5. Después: llaves live de Culqi, `CHECKOUT_DRY_RUN=false` y pago controlado.

## Comandos útiles

### Afrodita

```bash
cd /home/cristhianjhl/crissis16/code/afrodita-joyeria-v2

cd frontend
pnpm check && pnpm lint && pnpm test && pnpm build

cd ../backend
go test ./... && golangci-lint run

cd ../infra
make synth
```

### `ec-shop.store`

```bash
cd /home/cristhianjhl/crissis16/code/ec-shop.store

php artisan migrate --force

php artisan catalog:sync-product-short-descriptions --brand=6 --all
php artisan catalog:generate-product-info \
  --brand=6 --all \
  --only=material,size_and_fit,care_instructions,delivery_info \
  --sleep=1

php artisan reviews:send-product-review-requests --backfill
```

### Full sync de productos

```bash
for res in products variants inventory categories variant-images brands subcategories; do
  AWS_PROFILE=chernandezl aws dynamodb delete-item \
    --table-name afrodita-dev-sync \
    --key "{\"pk\":{\"S\":\"SYNC#$res\"},\"sk\":{\"S\":\"STATE\"}}"
done

AWS_PROFILE=chernandezl aws lambda invoke \
  --function-name afrodita-dev-sync \
  --payload '{}' /tmp/sync-full.json
```

### Verificaciones

```bash
# Producto con contenido
curl "https://deqifh3xn5.execute-api.us-east-1.amazonaws.com/v1/products/anillo-churumbela-promesa-afrodita-381-plata-925" \
  | jq '.data | {shortDescription,material,sizeAndFit,careInstructions,deliveryInfo}'

# Reseñas globales
curl "https://deqifh3xn5.execute-api.us-east-1.amazonaws.com/v1/reviews?type=store" \
  | jq '{average:.data.average,count:.data.count}'

# Cola
QURL=$(AWS_PROFILE=chernandezl aws sqs get-queue-url \
  --queue-name afrodita-dev-checkout-payment --query QueueUrl --output text)
AWS_PROFILE=chernandezl aws sqs get-queue-attributes --queue-url "$QURL" \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible
```

## Limitaciones conocidas

- Cuenta AWS con **10 ejecuciones concurrentes**; puede dar 429 en la primera carga tras un deploy.
- Assets servidos por el Lambda SSR (mejor mover a S3 a mediano plazo).
- SQS no se ejercita mientras `CHECKOUT_DRY_RUN=true`.
- No hay reseñas de producto todavía.
- No hay correos transaccionales todavía.
- No hay chatbot de WhatsApp todavía.
- El admin es de solo lectura.
- Falta definir envío gratis, IGV/factura y RUC.

## Recomendaciones pendientes

- **Correos:** SES verificado en el dominio de Afrodita, DKIM/SPF/DMARC, envío asíncrono con SQS.
- **WhatsApp:** servicio separado en Python (FastAPI + Meta Cloud API + SQS + DynamoDB + LLM/RAG), multi-marca, reutilizable para EC Shop y Afrodita.
- **Concurrencia/assets:** subir cuota de Lambda o servir `/_app/*` desde S3.
- **Reseñas de producto:** flujo `reviews:send-product-review-requests`, moderación y JSON-LD `AggregateRating`.
- **Operación:** replay de DLQ, reconciliación de `sync_failed`, limpieza de órdenes y backups.

## Forma de responder

- Responde en español.
- Explica primero el impacto y luego los cambios.
- Muestra comandos exactos cuando aplique.
- No inventes estados de AWS: verifica con CLI o código.
- Si un cambio requiere despliegue, indícalo claramente.
