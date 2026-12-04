<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { PUBLIC_CHECKOUT_DRY_RUN } from '$app/env/public';
	import { goto } from '$app/navigation';
	import { trackEvent } from '$lib/analytics';
	import Alert from '$lib/components/Alert.svelte';
	import CheckoutSummary from '$lib/components/CheckoutSummary.svelte';
	import Field from '$lib/components/Field.svelte';
	import { cart } from '$lib/cart.svelte';
	import {
		cancelCheckout,
		CheckoutError,
		confirmCheckout,
		fetchShippingAddresses,
		prepareCheckout
	} from '$lib/checkout-api';
	import {
		authenticateCulqi3DS,
		fakeSourceId,
		generateCulqiDevice,
		isFakePaymentMode,
		requestCulqiToken
	} from '$lib/culqi';
	import { inputClass } from '$lib/form';
	import {
		activeDistricts,
		activeProvinces,
		parseShippingCents,
		type ShippingCountry
	} from '$lib/shipping';

	const GEO_CACHE_KEY = 'afrodita-shipping-v1';

	type CheckoutStage = 'idle' | 'preparing' | 'gateway' | 'paying' | '3ds';

	const stageMessages: Record<Exclude<CheckoutStage, 'idle'>, string> = {
		preparing: 'Validando stock, precios y datos de envío…',
		gateway: 'Completa el pago en la ventana segura de Culqi…',
		paying: 'Procesando el pago. No cierres ni recargues esta página…',
		'3ds': 'Completa la autenticación 3DS en la ventana de Culqi…'
	};

	const stageButtonLabels: Record<Exclude<CheckoutStage, 'idle'>, string> = {
		preparing: 'Validando…',
		gateway: 'Abriendo Culqi…',
		paying: 'Procesando pago…',
		'3ds': 'Esperando 3DS…'
	};

	let ready = $state(false);
	let loadingGeo = $state(true);
	let geoError = $state('');
	let addresses = $state<ShippingCountry[]>([]);
	let stage = $state<CheckoutStage>('idle');
	const submitting = $derived(stage !== 'idle');
	const stageLabel = $derived(stage === 'idle' ? '' : stageMessages[stage]);
	const stageButtonLabel = $derived(stage === 'idle' ? '' : stageButtonLabels[stage]);
	let formError = $state<string | null>(null);
	let stockDetails = $state<string[]>([]);
	let fieldErrors = $state<Record<string, string>>({});

	const fakePayment = isFakePaymentMode();
	const testMode = fakePayment || PUBLIC_CHECKOUT_DRY_RUN;

	let form = $state({
		email: '',
		firstName: '',
		lastName: '',
		phone: '',
		docType: 'dni',
		docNumber: '',
		departmentId: 0,
		provinceId: 0,
		districtId: 0,
		addressLine: '',
		reference: '',
		observation: ''
	});

	const country = $derived(addresses[0]);
	const departments = $derived(country?.departments ?? []);
	const department = $derived(departments.find((entry) => entry.id === form.departmentId));
	const provinces = $derived(activeProvinces(department));
	const province = $derived(provinces.find((entry) => entry.id === form.provinceId));
	const districts = $derived(activeDistricts(province));
	const district = $derived(districts.find((entry) => entry.id === form.districtId));
	const shippingCents = $derived(parseShippingCents(province?.shipping_price));
	const estimatedTotal = $derived(cart.subtotal + shippingCents);
	const hasFieldErrors = $derived(Object.keys(fieldErrors).length > 0);

	const fieldLabels: Record<string, string> = {
		email: 'Email',
		firstName: 'Nombres',
		lastName: 'Apellidos',
		phone: 'Teléfono',
		departmentId: 'Departamento',
		provinceId: 'Provincia',
		districtId: 'Distrito',
		addressLine: 'Dirección'
	};

	onMount(async () => {
		cart.init();
		if (cart.ready && cart.items.length === 0) {
			await goto('/carrito', { replaceState: true });
			return;
		}
		ready = true;
		if (cart.items.length > 0) {
			trackEvent('Begin checkout', cart.subtotal);
		}

		const cached = sessionStorage.getItem(GEO_CACHE_KEY);
		if (cached) {
			try {
				const parsed = JSON.parse(cached) as { at: number; data: ShippingCountry[] };
				if (
					Array.isArray(parsed.data) &&
					parsed.data.length > 0 &&
					Date.now() - parsed.at < 60 * 60 * 1000
				) {
					addresses = parsed.data;
					loadingGeo = false;
					return;
				}
			} catch {
				// Ignore broken cache and load again.
			}
		}

		try {
			addresses = await fetchShippingAddresses();
			sessionStorage.setItem(GEO_CACHE_KEY, JSON.stringify({ at: Date.now(), data: addresses }));
		} catch {
			geoError =
				'No pudimos cargar las zonas de envío. Recarga la página para intentarlo otra vez.';
		} finally {
			loadingGeo = false;
		}
	});

	onMount(() => {
		const warnBeforeLeaving = (event: BeforeUnloadEvent) => {
			if (stage === 'idle') {
				return;
			}
			event.preventDefault();
			event.returnValue = '';
		};

		window.addEventListener('beforeunload', warnBeforeLeaving);
		return () => window.removeEventListener('beforeunload', warnBeforeLeaving);
	});

	function resetProvince(): void {
		form.provinceId = 0;
		form.districtId = 0;
	}

	function resetDistrict(): void {
		form.districtId = 0;
	}

	function validationMessage(count: number): string {
		return count === 1 ? 'Hay un campo por corregir.' : `Hay ${count} campos por corregir.`;
	}

	function clearFieldError(field: keyof typeof form): void {
		if (!fieldErrors[field]) {
			return;
		}
		const rest = { ...fieldErrors };
		delete rest[field];
		fieldErrors = rest;
		formError = Object.keys(rest).length > 0 ? validationMessage(Object.keys(rest).length) : null;
	}

	function handleDepartmentChange(): void {
		resetProvince();
		clearFieldError('departmentId');
		clearFieldError('provinceId');
		clearFieldError('districtId');
	}

	function handleProvinceChange(): void {
		resetDistrict();
		clearFieldError('provinceId');
		clearFieldError('districtId');
	}

	function handleDistrictChange(): void {
		clearFieldError('districtId');
	}

	function validate(): boolean {
		const errors: Record<string, string> = {};
		if (!form.email.trim()) {
			errors.email = 'Ingresa un email para enviarte la confirmación.';
		} else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email.trim())) {
			errors.email = 'Revisa el formato del email.';
		}
		if (!form.firstName.trim()) {
			errors.firstName = 'Ingresa tus nombres.';
		}
		if (!form.lastName.trim()) {
			errors.lastName = 'Ingresa tus apellidos.';
		}
		if (!form.phone.trim()) {
			errors.phone = 'Ingresa un teléfono de contacto.';
		} else if (!/^[+\d\s()-]{6,}$/.test(form.phone.trim())) {
			errors.phone = 'Revisa el número de teléfono.';
		}
		if (!department) {
			errors.departmentId = 'Selecciona un departamento.';
		}
		if (!province) {
			errors.provinceId = 'Selecciona una provincia.';
		}
		if (districts.length > 0 && !district) {
			errors.districtId = 'Selecciona un distrito.';
		}
		if (!form.addressLine.trim()) {
			errors.addressLine = 'Ingresa la dirección de entrega.';
		}

		fieldErrors = errors;
		if (Object.keys(errors).length > 0) {
			formError = validationMessage(Object.keys(errors).length);
			return false;
		}

		formError = null;
		return true;
	}

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (submitting) {
			return;
		}

		stockDetails = [];
		if (!validate()) {
			await tick();
			const firstField = Object.keys(fieldErrors)[0];
			if (firstField) {
				const element = document.getElementById(firstField);
				element?.focus({ preventScroll: true });
				element?.scrollIntoView({ behavior: 'smooth', block: 'center' });
			}
			return;
		}

		stage = 'preparing';
		formError = null;

		try {
			const preparation = await prepareCheckout({
				items: cart.items.map((item) => ({
					variantId: item.variantId,
					quantity: item.quantity
				})),
				customer: {
					email: form.email.trim(),
					firstName: form.firstName.trim(),
					lastName: form.lastName.trim(),
					phone: form.phone.trim(),
					docType: form.docType,
					docNumber: form.docNumber.trim(),
					observation: form.observation.trim()
				},
				shipping: {
					countryId: country?.id ?? 1,
					departmentId: form.departmentId,
					provinceId: form.provinceId,
					districtId: form.districtId,
					departmentName: department?.name,
					provinceName: province?.name,
					districtName: district?.name,
					addressLine: form.addressLine.trim(),
					reference: form.reference.trim(),
					method: 'delivery'
				}
			});

			stage = 'gateway';
			const deviceId = fakePayment ? undefined : await generateCulqiDevice();
			const sourceId = fakePayment
				? fakeSourceId()
				: await requestCulqiToken(preparation.amount, {
						email: form.email.trim(),
						firstName: form.firstName.trim(),
						lastName: form.lastName.trim()
					});

			stage = 'paying';
			let confirmation = await confirmCheckout(preparation.orderToken, sourceId, deviceId);

			if (confirmation.requires3ds) {
				try {
					stage = '3ds';
					const authentication3DS = await authenticateCulqi3DS(
						sourceId,
						preparation.amount,
						form.email.trim()
					);
					stage = 'paying';
					confirmation = await confirmCheckout(
						preparation.orderToken,
						sourceId,
						deviceId,
						authentication3DS
					);
				} catch (error) {
					await cancelCheckout(preparation.orderToken).catch(() => undefined);
					throw error;
				}
			}

			cart.clear();
			await goto(`/checkout/gracias/${preparation.orderToken}`, { replaceState: true });
		} catch (error) {
			if (error instanceof CheckoutError) {
				formError = error.message;
				stockDetails = error.details;
			} else if (error instanceof Error) {
				formError = error.message;
			} else {
				formError = 'No pudimos procesar el pedido. Inténtalo de nuevo.';
			}
		} finally {
			stage = 'idle';
		}
	}
</script>

<svelte:head>
	<title>Finalizar compra | Afrodita Joyería</title>
	<meta name="robots" content="noindex" />
</svelte:head>

{#if !ready}
	<main class="page-container py-10 sm:py-14">
		<p class="text-small text-ink-weak">Preparando tu compra…</p>
	</main>
{:else}
	<main class="page-container py-10 sm:py-14">
		{#if submitting}
			<div class="pointer-events-none fixed inset-x-0 bottom-5 z-40 flex justify-center px-4">
				<div
					class="flex max-w-md items-center gap-3 rounded-full border border-line-weak bg-surface-raised px-5 py-3 shadow-lg"
					role="status"
					aria-live="polite"
				>
					<svg
						class="h-5 w-5 shrink-0 animate-spin text-ink-strong"
						viewBox="0 0 24 24"
						fill="none"
						aria-hidden="true"
					>
						<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"
						></circle>
						<path
							class="opacity-75"
							fill="currentColor"
							d="M4 12a8 8 0 0 1 8-8V0C5.373 0 0 5.373 0 12h4z"
						></path>
					</svg>
					<span class="text-small font-semibold text-ink-strong">{stageLabel}</span>
				</div>
			</div>
		{/if}
		<a
			class="mb-6 inline-flex min-h-12 items-center gap-2 text-small text-ink-weak transition hover:text-ink-strong"
			href="/carrito"
		>
			<svg
				aria-hidden="true"
				class="h-4 w-4"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="1.75"
				stroke-linecap="round"
				stroke-linejoin="round"
			>
				<path d="M19 12H5" />
				<path d="m12 19-7-7 7-7" />
			</svg>
			Volver al carrito
		</a>

		<h1 class="text-h1 font-semibold text-ink-strong">Finalizar compra</h1>
		<p class="mt-2 text-small text-ink-weak">Completa tus datos y elige dónde recibir tu pedido.</p>
		<p class="mt-1 text-tiny text-ink-weak">Los campos con * son obligatorios.</p>

		<form
			class="mt-8 grid gap-8 lg:grid-cols-[minmax(0,1fr)_360px] lg:items-start lg:gap-10"
			onsubmit={submit}
			novalidate
			aria-busy={submitting}
		>
			<div class="flex flex-col gap-10">
				{#if formError}
					<Alert
						tone="error"
						title={hasFieldErrors ? 'Revisa tus datos' : 'No pudimos completar el pedido'}
						message={formError}
					/>
					{#if hasFieldErrors}
						<ul class="-mt-6 space-y-1 text-small">
							{#each Object.entries(fieldErrors) as [field, message] (field)}
								<li>
									<a
										class="font-semibold text-ink-strong underline decoration-line-strong underline-offset-4 hover:decoration-ink-strong"
										href={`#${field}`}
									>
										{fieldLabels[field] ?? field}: {message}
									</a>
								</li>
							{/each}
						</ul>
					{/if}
					{#if stockDetails.length > 0}
						<ul class="-mt-6 list-disc space-y-1 pl-5 text-small text-ink-weak">
							{#each stockDetails as detail (detail)}
								<li>{detail}</li>
							{/each}
						</ul>
					{/if}
				{/if}

				<section aria-labelledby="contacto">
					<h2 id="contacto" class="text-h3 font-semibold">Contacto</h2>
					<p class="mt-1 text-small text-ink-weak">Te enviaremos la confirmación del pedido.</p>
					<div class="mt-5 flex flex-col gap-5">
						<Field label="Email" forId="email" required error={fieldErrors.email}>
							<input
								id="email"
								type="email"
								autocomplete="email"
								class={inputClass}
								placeholder="tu@email.com"
								aria-invalid={Boolean(fieldErrors.email)}
								aria-errormessage={fieldErrors.email ? 'email-error' : undefined}
								oninput={() => clearFieldError('email')}
								bind:value={form.email}
							/>
						</Field>

						<Field label="Nombres" forId="firstName" required error={fieldErrors.firstName}>
							<input
								id="firstName"
								type="text"
								autocomplete="given-name"
								class={inputClass}
								placeholder="María Fernanda"
								aria-invalid={Boolean(fieldErrors.firstName)}
								aria-errormessage={fieldErrors.firstName ? 'firstName-error' : undefined}
								oninput={() => clearFieldError('firstName')}
								bind:value={form.firstName}
							/>
						</Field>

						<Field label="Apellidos" forId="lastName" required error={fieldErrors.lastName}>
							<input
								id="lastName"
								type="text"
								autocomplete="family-name"
								class={inputClass}
								placeholder="García López"
								aria-invalid={Boolean(fieldErrors.lastName)}
								aria-errormessage={fieldErrors.lastName ? 'lastName-error' : undefined}
								oninput={() => clearFieldError('lastName')}
								bind:value={form.lastName}
							/>
						</Field>

						<Field
							label="Teléfono"
							forId="phone"
							required
							hint="Incluye el código de país."
							error={fieldErrors.phone}
						>
							<input
								id="phone"
								type="tel"
								autocomplete="tel"
								class={inputClass}
								placeholder="+51 987 654 321"
								aria-invalid={Boolean(fieldErrors.phone)}
								aria-describedby="phone-hint"
								aria-errormessage={fieldErrors.phone ? 'phone-error' : undefined}
								oninput={() => clearFieldError('phone')}
								bind:value={form.phone}
							/>
						</Field>

						<div class="grid gap-5 sm:grid-cols-2">
							<Field label="Tipo de documento" forId="docType" optional>
								<select id="docType" class={inputClass} bind:value={form.docType}>
									<option value="dni">DNI</option>
									<option value="passport">Pasaporte</option>
									<option value="ce">Carné de extranjería</option>
								</select>
							</Field>
							<Field label="Número de documento" forId="docNumber" optional>
								<input
									id="docNumber"
									type="text"
									class={inputClass}
									placeholder="Ej. 12345678"
									bind:value={form.docNumber}
								/>
							</Field>
						</div>
					</div>
				</section>

				<section aria-labelledby="envio">
					<h2 id="envio" class="text-h3 font-semibold">Envío</h2>
					<p class="mt-1 text-small text-ink-weak">El costo de envío depende de tu provincia.</p>

					{#if geoError}
						<div class="mt-4">
							<Alert tone="error" message={geoError} />
						</div>
					{/if}

					<div class="mt-5 flex flex-col gap-5">
						<Field
							label="Departamento"
							forId="departmentId"
							required
							hint={loadingGeo
								? 'Cargando zonas de envío…'
								: 'Lo usamos para calcular el costo de envío.'}
							error={fieldErrors.departmentId}
						>
							<select
								id="departmentId"
								class={inputClass}
								aria-invalid={Boolean(fieldErrors.departmentId)}
								aria-describedby="departmentId-hint"
								aria-errormessage={fieldErrors.departmentId ? 'departmentId-error' : undefined}
								autocomplete="address-level1"
								bind:value={form.departmentId}
								onchange={handleDepartmentChange}
								disabled={loadingGeo}
							>
								<option value={0}>Selecciona un departamento</option>
								{#each departments as entry (entry.id)}
									<option value={entry.id}>{entry.name}</option>
								{/each}
							</select>
						</Field>

						<Field label="Provincia" forId="provinceId" required error={fieldErrors.provinceId}>
							<select
								id="provinceId"
								class={inputClass}
								aria-invalid={Boolean(fieldErrors.provinceId)}
								aria-errormessage={fieldErrors.provinceId ? 'provinceId-error' : undefined}
								autocomplete="address-level2"
								bind:value={form.provinceId}
								onchange={handleProvinceChange}
								disabled={!department}
							>
								<option value={0}>Selecciona una provincia</option>
								{#each provinces as entry (entry.id)}
									<option value={entry.id}>{entry.name}</option>
								{/each}
							</select>
						</Field>

						<Field label="Distrito" forId="districtId" required error={fieldErrors.districtId}>
							<select
								id="districtId"
								class={inputClass}
								aria-invalid={Boolean(fieldErrors.districtId)}
								aria-errormessage={fieldErrors.districtId ? 'districtId-error' : undefined}
								autocomplete="address-level3"
								bind:value={form.districtId}
								onchange={handleDistrictChange}
								disabled={!province || districts.length === 0}
							>
								<option value={0}>Selecciona un distrito</option>
								{#each districts as entry (entry.id)}
									<option value={entry.id}>{entry.name}</option>
								{/each}
							</select>
						</Field>

						<Field
							label="Dirección"
							forId="addressLine"
							required
							hint="Calle, número, interior o urbanización."
							error={fieldErrors.addressLine}
						>
							<input
								id="addressLine"
								type="text"
								autocomplete="address-line1"
								class={inputClass}
								placeholder="Av. Ejemplo 123, dpto. 401"
								aria-invalid={Boolean(fieldErrors.addressLine)}
								aria-describedby="addressLine-hint"
								aria-errormessage={fieldErrors.addressLine ? 'addressLine-error' : undefined}
								oninput={() => clearFieldError('addressLine')}
								bind:value={form.addressLine}
							/>
						</Field>

						<Field
							label="Referencia"
							forId="reference"
							optional
							hint="Un dato que ayude al repartidor a llegar."
						>
							<input
								id="reference"
								type="text"
								class={inputClass}
								placeholder="Frente al parque, portón azul"
								aria-describedby="reference-hint"
								bind:value={form.reference}
							/>
						</Field>

						<Field
							label="Observación"
							forId="observation"
							optional
							hint="Indicaciones sobre tu pedido o la entrega."
						>
							<textarea
								id="observation"
								class={`${inputClass} min-h-24 py-3`}
								placeholder="Indicaciones para la entrega o el pedido"
								aria-describedby="observation-hint"
								bind:value={form.observation}></textarea>
						</Field>
					</div>
				</section>

				<section aria-labelledby="pago">
					<h2 id="pago" class="text-h3 font-semibold">Pago</h2>
					{#if testMode}
						<div class="mt-4">
							<Alert
								tone="information"
								title="Modo de prueba"
								message={fakePayment
									? 'Culqi no está configurado. El pedido se registrará en modo de prueba, sin cobro ni reserva de stock.'
									: 'Se abrirá la pasarela de Culqi, pero el pedido no se cobrará ni reservará stock en la tienda hasta conectar el dominio.'}
							/>
						</div>
					{:else}
						<p class="mt-1 text-small text-ink-weak">
							Al confirmar, se abrirá la pasarela segura de Culqi para ingresar los datos de tu
							tarjeta.
						</p>
					{/if}
					<p class="mt-4 text-small text-ink-weak">
						¿Tienes dudas con tu pedido?
						<a
							class="font-semibold text-ink-strong underline underline-offset-4 hover:no-underline"
							href="https://wa.me/51970866290"
							target="_blank"
							rel="noopener"
						>
							Escríbenos por WhatsApp
						</a>.
					</p>
				</section>

				<div class="lg:hidden">
					<CheckoutSummary
						{estimatedTotal}
						{shippingCents}
						provinceName={province?.name}
						{testMode}
						{submitting}
						submittingLabel={stageButtonLabel}
					/>
				</div>
			</div>

			<aside class="hidden lg:sticky lg:top-24 lg:block">
				<CheckoutSummary
					{estimatedTotal}
					{shippingCents}
					provinceName={province?.name}
					{testMode}
					{submitting}
					submittingLabel={stageButtonLabel}
				/>
			</aside>
		</form>
	</main>
{/if}
