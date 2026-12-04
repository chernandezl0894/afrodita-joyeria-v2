# 23 — Libro de Reclamaciones

> Actualizado: 2026-12-04. Afrodita usa un formulario nativo en SvelteKit y reutiliza el backend de EC Shop para persistencia y correos.

## 1. Arquitectura

```text
Afrodita /libro-de-reclamaciones (SvelteKit)
  → POST /v1/complaints (Go API)
  → POST https://ec-shop.store/api/v1/complaints
  → tabla complaints_book (source=afrodita)
  → correo al cliente + correo al admin
```

El formulario de Afrodita no reutiliza el React/Inertia de EC Shop. Reutiliza el **backend** de EC Shop, que ya tiene modelo, validación, migración y correos.

## 2. Formulario Afrodita

Ruta:

```text
frontend/src/routes/libro-de-reclamaciones/+page.svelte
frontend/src/routes/libro-de-reclamaciones/+page.server.ts
```

Campos:

- Identificación del consumidor: nombres, apellidos, tipo/número de documento, dirección, email y teléfono.
- Tutor opcional para menores de edad.
- Detalle: tipo de reclamo/queja, tipo de bien, monto reclamado, descripción, detalle y pedido del consumidor.
- Texto legal con RUC, contacto y plazo de 15 días hábiles.

La validación se hace en SvelteKit, en Go y en EC Shop. La fuente se fuerza a `afrodita` en el cliente Go.

## 3. API Afrodita

```http
POST /v1/complaints
Content-Type: application/json
```

Payload:

```json
{
  "customerName": "Ana",
  "customerFatherLastName": "Perez",
  "customerMotherLastName": "Gomez",
  "customerIdentificationType": "dni",
  "customerIdentificationNumber": "12345678",
  "customerAddress": "Av. Siempre Viva 123",
  "customerEmail": "buyer@example.com",
  "customerPhone": "999999999",
  "reclaimedAmount": "99.00",
  "contractedGoodType": "product",
  "description": "Descripción del caso",
  "claimType": "claim",
  "claimDetail": "Detalle del reclamo",
  "claimOrden": "Solicitud del consumidor"
}
```

Respuesta:

```json
{
  "data": {
    "uuid": "...",
    "source": "afrodita",
    "claimType": "claim"
  }
}
```

Errores:

| Código | Significado |
|---|---|
| `400` | Validación |
| `502` | Error de EC Shop |
| `503` | Token no configurado |

## 3.1 CloudFront y CSRF

El formulario usa una **form action** de SvelteKit, así que hace `POST` a la misma URL. CloudFront debe permitir `POST` en el behavior SSR:

- `AllowedMethods_ALLOW_ALL()` en `infra/internal/stacks/web.go`.

Además, SvelteKit valida el origen del `POST`. CloudFront reenvía el host interno de Lambda Function URL, por lo que hay que fijar el origen público en la Lambda web:

```text
ORIGIN=https://afrodita-joyeria.com
```

Sin `ORIGIN`, SvelteKit responde `403 Cross-site POST form submissions are forbidden`. Sin `AllowedMethods`, CloudFront responde `403 This distribution is not configured to allow the HTTP request method`.

## 4. Token compartido

Afrodita lee el token desde SSM:

```text
/afrodita/dev/ecshop/complaints-token
```

EC Shop lo configura en:

```dotenv
COMPLAINTS_API_TOKEN="<mismo token>"
```

Crear el parámetro:

```bash
TOKEN=$(openssl rand -hex 32)
aws ssm put-parameter \
  --name /afrodita/dev/ecshop/complaints-token \
  --type SecureString \
  --value "$TOKEN" \
  --overwrite \
  --region us-east-1 \
  --profile chernandezl
echo "$TOKEN"
```

Copia el valor a `COMPLAINTS_API_TOKEN` en el `.env` de EC Shop.

## 5. EC Shop

Endpoint:

```http
POST /api/v1/complaints
X-Complaints-Token: <token>
```

- Migración `source` en `complaints_book`.
- `source` por defecto `ecshop`; Afrodita envía `afrodita`.
- Acción reutilizable `CreateComplaintBookAction`.
- Correos `ClaimedBookPlaced` y `AdminClaimedBookPlaced`.
- Branding del correo según `source`.
- Destinatarios del admin configurables con `COMPLAINTS_ADMIN_EMAILS`.

## 6. Despliegue

1. EC Shop:
   - `git pull`.
   - `php artisan migrate --force`.
   - Configurar `COMPLAINTS_API_TOKEN` y `COMPLAINTS_ADMIN_EMAILS`.
   - `php artisan optimize:clear && php artisan config:cache`.
   - Reiniciar el worker de colas.
2. Afrodita:
   - Crear el parámetro SSM del token.
   - Mergear el PR y desplegar.
3. Probar un reclamo desde Afrodita.

## 7. Prueba

1. Abre `https://afrodita-joyeria.com/libro-de-reclamaciones`.
2. Completa el formulario.
3. Debe mostrar el número de reclamo.
4. Verifica en EC Shop:

```bash
php -r '
require "vendor/autoload.php";
$app = require "bootstrap/app.php";
$app->make(Illuminate\Contracts\Console\Kernel::class)->bootstrap();
$row = App\Models\ComplaintBook::query()->latest("id")->first();
echo $row?->uuid, " ", $row?->source, " ", $row?->customer_email, PHP_EOL;
'
```

5. Revisa el correo del cliente y del admin.

## 8. Futuro SaaS

Cuando se extraiga el servicio multi-tenant:

- `tenant_id` en lugar de `source`.
- Configuración por tienda: marca, RUC y correos.
- API pública por tenant.
- Panel de administración.
- Afrodita y EC Shop como primeros tenants.

Por ahora, `source` deja los datos separados y permite migrar sin mezclar registros.
