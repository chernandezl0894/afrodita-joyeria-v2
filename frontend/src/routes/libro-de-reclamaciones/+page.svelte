<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import Button from '$lib/components/Button.svelte';
	import Field from '$lib/components/Field.svelte';
	import { inputClass, textareaClass } from '$lib/form';
	import { siteUrl } from '$lib/site';
	import type { PageProps } from './$types';

	type ComplaintForm = {
		success?: boolean;
		uuid?: string;
		errors?: Record<string, string>;
		values?: Record<string, string>;
	};

	let { form }: PageProps = $props();
	const result = $derived((form ?? {}) as ComplaintForm);
	const errors = $derived(result.errors ?? {});
	const values = $derived(result.values ?? {});
	const hasFieldErrors = $derived(Object.keys(errors).filter((key) => key !== 'form').length > 0);
	const ogImage = `${siteUrl()}/og-default.jpg`;

	const identificationTypes = [
		{ value: 'dni', label: 'DNI' },
		{ value: 'ce', label: 'Carnet de extranjería' },
		{ value: 'passport', label: 'Pasaporte' }
	];
	const claimTypes = [
		{ value: 'claim', label: 'Reclamo' },
		{ value: 'complaint', label: 'Queja' }
	];
	const goodTypes = [
		{ value: 'product', label: 'Producto' },
		{ value: 'service', label: 'Servicio' }
	];
</script>

<svelte:head>
	<title>Libro de Reclamaciones | Afrodita Joyería</title>
	<meta
		name="description"
		content="Registra un reclamo o queja sobre tu compra en Afrodita Joyería."
	/>
	<link rel="canonical" href="https://afrodita-joyeria.com/libro-de-reclamaciones" />
	<meta property="og:type" content="website" />
	<meta property="og:title" content="Libro de Reclamaciones | Afrodita Joyería" />
	<meta property="og:url" content="https://afrodita-joyeria.com/libro-de-reclamaciones" />
	<meta property="og:image" content={ogImage} />
	<meta property="og:image:alt" content="Libro de Reclamaciones de Afrodita Joyería" />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:image" content={ogImage} />
</svelte:head>

<main class="page-container py-10 sm:py-14">
	<nav class="mb-6 text-tiny text-ink-weak" aria-label="Migas de pan">
		<a class="underline-offset-4 hover:text-ink-strong hover:underline" href="/">Inicio</a>
		<span aria-hidden="true"> / </span>
		<span class="text-ink-strong" aria-current="page">Libro de Reclamaciones</span>
	</nav>

	<article class="max-w-5xl">
		<h1 class="text-h1 font-semibold text-ink-strong">Libro de Reclamaciones</h1>
		<p class="mt-3 max-w-2xl text-small text-ink-weak">
			Registra un reclamo o queja sobre un producto o servicio de Afrodita Joyería. Te responderemos
			en un plazo no mayor a 15 días hábiles.
		</p>

		<div
			class="mt-6 rounded-lg border border-line-weak bg-surface-alternate p-4 text-small text-ink-weak"
		>
			<p>
				<strong class="text-ink-strong">Responsable:</strong> Edith Mariluz Coaquira Villavicencio
			</p>
			<p><strong class="text-ink-strong">RUC:</strong> 10419326939</p>
			<p>
				<strong class="text-ink-strong">Contacto:</strong>
				<a class="underline underline-offset-4" href="mailto:soporte@ec-shop.store">
					soporte@ec-shop.store
				</a>
				·
				<a class="underline underline-offset-4" href="https://wa.me/51970866290">+51 970 866 290</a>
			</p>
		</div>

		{#if result.success}
			<div class="mt-8 rounded-lg border border-line-success-strong/30 bg-fill-success-weak p-6">
				<h2 class="text-h3 font-semibold text-ink-strong">Registro recibido</h2>
				<p class="mt-2 text-small text-ink-weak">
					Tu reclamo fue registrado con el número:
					<strong class="text-ink-strong">{result.uuid}</strong>
				</p>
				<p class="mt-2 text-small text-ink-weak">
					Enviamos una copia a tu correo. También puedes escribirnos por WhatsApp si necesitas
					seguimiento.
				</p>
				<div class="mt-6">
					<Button href="/">Volver a la tienda</Button>
				</div>
			</div>
		{:else}
			{#if errors.form}
				<div class="mt-6">
					<Alert tone="error" title="No pudimos registrar el reclamo" message={errors.form} />
				</div>
			{:else if hasFieldErrors}
				<div class="mt-6">
					<Alert
						tone="error"
						title="Revisa los datos"
						message="Hay campos que necesitan corrección antes de enviar el reclamo."
					/>
				</div>
			{/if}

			<p class="mt-6 text-tiny text-ink-weak">
				Los campos con <span aria-hidden="true">*</span> son obligatorios. Los datos del tutor solo son
				necesarios si el consumidor es menor de edad.
			</p>

			<form method="POST" class="mt-8 space-y-10">
				<section
					aria-labelledby="consumidor"
					class="rounded-lg border border-line-weak bg-surface-raised p-5 sm:p-6"
				>
					<h2 id="consumidor" class="text-h2 font-semibold text-ink-strong">
						1. Identificación del consumidor
					</h2>
					<div class="mt-5 grid gap-5 sm:grid-cols-2">
						<Field label="Nombres" forId="customerName" required error={errors.customerName}>
							<input
								id="customerName"
								name="customerName"
								class={inputClass}
								autocomplete="given-name"
								value={values.customerName ?? ''}
								aria-invalid={errors.customerName ? 'true' : undefined}
								aria-errormessage={errors.customerName ? 'customerName-error' : undefined}
							/>
						</Field>
						<Field
							label="Apellido paterno"
							forId="customerFatherLastName"
							required
							error={errors.customerFatherLastName}
						>
							<input
								id="customerFatherLastName"
								name="customerFatherLastName"
								class={inputClass}
								autocomplete="family-name"
								value={values.customerFatherLastName ?? ''}
								aria-invalid={errors.customerFatherLastName ? 'true' : undefined}
							/>
						</Field>
						<Field
							label="Apellido materno"
							forId="customerMotherLastName"
							required
							error={errors.customerMotherLastName}
						>
							<input
								id="customerMotherLastName"
								name="customerMotherLastName"
								class={inputClass}
								autocomplete="additional-name"
								value={values.customerMotherLastName ?? ''}
								aria-invalid={errors.customerMotherLastName ? 'true' : undefined}
							/>
						</Field>
						<Field
							label="Tipo de documento"
							forId="customerIdentificationType"
							required
							error={errors.customerIdentificationType}
						>
							<select
								id="customerIdentificationType"
								name="customerIdentificationType"
								class={inputClass}
								value={values.customerIdentificationType ?? 'dni'}
							>
								{#each identificationTypes as type (type.value)}
									<option value={type.value}>{type.label}</option>
								{/each}
							</select>
						</Field>
						<Field
							label="Número de documento"
							forId="customerIdentificationNumber"
							required
							error={errors.customerIdentificationNumber}
						>
							<input
								id="customerIdentificationNumber"
								name="customerIdentificationNumber"
								class={inputClass}
								inputmode="numeric"
								value={values.customerIdentificationNumber ?? ''}
								aria-invalid={errors.customerIdentificationNumber ? 'true' : undefined}
							/>
						</Field>
						<Field label="Teléfono" forId="customerPhone" required error={errors.customerPhone}>
							<input
								id="customerPhone"
								name="customerPhone"
								class={inputClass}
								inputmode="tel"
								autocomplete="tel"
								value={values.customerPhone ?? ''}
								aria-invalid={errors.customerPhone ? 'true' : undefined}
							/>
						</Field>
						<Field
							label="Correo electrónico"
							forId="customerEmail"
							required
							error={errors.customerEmail}
						>
							<input
								id="customerEmail"
								name="customerEmail"
								type="email"
								class={inputClass}
								autocomplete="email"
								value={values.customerEmail ?? ''}
								aria-invalid={errors.customerEmail ? 'true' : undefined}
							/>
						</Field>
						<Field
							label="Dirección"
							forId="customerAddress"
							required
							error={errors.customerAddress}
						>
							<input
								id="customerAddress"
								name="customerAddress"
								class={inputClass}
								autocomplete="street-address"
								value={values.customerAddress ?? ''}
								aria-invalid={errors.customerAddress ? 'true' : undefined}
							/>
						</Field>
					</div>

					<details class="mt-4 rounded-lg border border-line-weak p-4">
						<summary class="cursor-pointer text-small font-semibold text-ink-strong">
							Datos del padre, madre o tutor (solo si el consumidor es menor de edad)
						</summary>
						<div class="mt-4 grid gap-5 sm:grid-cols-2">
							<Field
								label="Nombre completo"
								forId="guardianFullname"
								optional
								error={errors.guardianFullname}
							>
								<input
									id="guardianFullname"
									name="guardianFullname"
									class={inputClass}
									value={values.guardianFullname ?? ''}
								/>
							</Field>
							<Field
								label="Tipo de documento"
								forId="guardianIdentificationType"
								optional
								error={errors.guardianIdentificationType}
							>
								<select
									id="guardianIdentificationType"
									name="guardianIdentificationType"
									class={inputClass}
									value={values.guardianIdentificationType ?? ''}
								>
									<option value="">Selecciona</option>
									{#each identificationTypes as type (type.value)}
										<option value={type.value}>{type.label}</option>
									{/each}
								</select>
							</Field>
							<Field
								label="Número de documento"
								forId="guardianIdentificationNumber"
								optional
								error={errors.guardianIdentificationNumber}
							>
								<input
									id="guardianIdentificationNumber"
									name="guardianIdentificationNumber"
									class={inputClass}
									value={values.guardianIdentificationNumber ?? ''}
								/>
							</Field>
							<Field label="Correo" forId="guardianEmail" optional error={errors.guardianEmail}>
								<input
									id="guardianEmail"
									name="guardianEmail"
									type="email"
									class={inputClass}
									value={values.guardianEmail ?? ''}
								/>
							</Field>
							<Field label="Teléfono" forId="guardianPhone" optional error={errors.guardianPhone}>
								<input
									id="guardianPhone"
									name="guardianPhone"
									class={inputClass}
									value={values.guardianPhone ?? ''}
								/>
							</Field>
							<Field
								label="Dirección"
								forId="guardianAddress"
								optional
								error={errors.guardianAddress}
							>
								<input
									id="guardianAddress"
									name="guardianAddress"
									class={inputClass}
									value={values.guardianAddress ?? ''}
								/>
							</Field>
						</div>
					</details>
				</section>

				<section
					aria-labelledby="reclamo"
					class="rounded-lg border border-line-weak bg-surface-raised p-5 sm:p-6"
				>
					<h2 id="reclamo" class="text-h2 font-semibold text-ink-strong">2. Detalle del reclamo</h2>
					<div class="mt-5 grid gap-5 sm:grid-cols-2">
						<Field label="Tipo de reclamo" forId="claimType" required error={errors.claimType}>
							<select
								id="claimType"
								name="claimType"
								class={inputClass}
								value={values.claimType ?? 'claim'}
							>
								{#each claimTypes as type (type.value)}
									<option value={type.value}>{type.label}</option>
								{/each}
							</select>
						</Field>
						<Field
							label="Tipo de bien"
							forId="contractedGoodType"
							required
							error={errors.contractedGoodType}
						>
							<select
								id="contractedGoodType"
								name="contractedGoodType"
								class={inputClass}
								value={values.contractedGoodType ?? 'product'}
							>
								{#each goodTypes as type (type.value)}
									<option value={type.value}>{type.label}</option>
								{/each}
							</select>
						</Field>
						<Field
							label="Monto reclamado"
							forId="reclaimedAmount"
							required
							error={errors.reclaimedAmount}
							hint="Indica el monto en soles. Si no aplica, escribe 0."
						>
							<input
								id="reclaimedAmount"
								name="reclaimedAmount"
								class={inputClass}
								inputmode="decimal"
								value={values.reclaimedAmount ?? ''}
								aria-invalid={errors.reclaimedAmount ? 'true' : undefined}
							/>
						</Field>
						<div class="sm:col-span-2">
							<Field
								label="Descripción"
								forId="description"
								required
								error={errors.description}
								hint="Describe el producto o servicio contratado."
							>
								<textarea
									id="description"
									name="description"
									class={textareaClass}
									value={values.description ?? ''}
									aria-invalid={errors.description ? 'true' : undefined}></textarea>
							</Field>
						</div>
						<div class="sm:col-span-2">
							<Field
								label="Detalle del reclamo"
								forId="claimDetail"
								required
								error={errors.claimDetail}
								hint="Explica qué ocurrió."
							>
								<textarea
									id="claimDetail"
									name="claimDetail"
									class={textareaClass}
									value={values.claimDetail ?? ''}
									aria-invalid={errors.claimDetail ? 'true' : undefined}></textarea>
							</Field>
						</div>
						<div class="sm:col-span-2">
							<Field
								label="Pedido del consumidor"
								forId="claimOrden"
								required
								error={errors.claimOrden}
								hint="Indica qué solución solicitas."
							>
								<textarea
									id="claimOrden"
									name="claimOrden"
									class={textareaClass}
									value={values.claimOrden ?? ''}
									aria-invalid={errors.claimOrden ? 'true' : undefined}></textarea>
							</Field>
						</div>
					</div>
				</section>

				<div
					class="rounded-lg border border-line-weak bg-surface-alternate p-4 text-tiny text-ink-weak"
				>
					<p>
						La formulación del reclamo no impide acudir a otras vías de solución de controversias ni
						es requisito previo para interponer una denuncia ante INDECOPI.
					</p>
					<p class="mt-2">
						Afrodita Joyería dará respuesta al reclamo o queja en un plazo no mayor a quince (15)
						días hábiles, el cual es improrrogable.
					</p>
				</div>

				<Button type="submit" size="large">Registrar reclamo</Button>
			</form>
		{/if}
	</article>
</main>
