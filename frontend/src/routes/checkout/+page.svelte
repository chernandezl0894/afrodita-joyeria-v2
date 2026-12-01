<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import Alert from '$lib/components/Alert.svelte';
	import Button from '$lib/components/Button.svelte';
	import CheckoutSummary from '$lib/components/CheckoutSummary.svelte';
	import Field from '$lib/components/Field.svelte';
	import { cart } from '$lib/cart.svelte';
	import {
		CheckoutError,
		confirmCheckout,
		fetchShippingAddresses,
		prepareCheckout
	} from '$lib/checkout-api';
	import { fakeSourceId, isFakePaymentMode, requestCulqiToken } from '$lib/culqi';
	import { formatPrice } from '$lib/format';
	import { inputClass } from '$lib/form';
	import {
		activeDistricts,
		activeProvinces,
		parseShippingCents,
		type ShippingCountry
	} from '$lib/shipping';

	const GEO_CACHE_KEY = 'afrodita-shipping-v1';

	let ready = $state(false);
	let loadingGeo = $state(true);
	let geoError = $state('');
	let addresses = $state<ShippingCountry[]>([]);
	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let stockDetails = $state<string[]>([]);
	let fieldErrors = $state<Record<string, string>>({});
	let formElement: HTMLFormElement | undefined = $state();

	const fakePayment = isFakePaymentMode();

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

	onMount(async () => {
		cart.init();
		if (cart.ready && cart.items.length === 0) {
			await goto('/carrito', { replaceState: true });
			return;
		}
		ready = true;

		const cached = sessionStorage.getItem(GEO_CACHE_KEY);
		if (cached) {
			try {
				const parsed = JSON.parse(cached) as ShippingCountry[];
				if (Array.isArray(parsed) && parsed.length > 0) {
					addresses = parsed;
					loadingGeo = false;
					return;
				}
			} catch {
				// Ignore broken cache and load again.
			}
		}

		try {
			addresses = await fetchShippingAddresses();
			sessionStorage.setItem(GEO_CACHE_KEY, JSON.stringify(addresses));
		} catch {
			geoError =
				'No pudimos cargar las zonas de envío. Recarga la página para intentarlo otra vez.';
		} finally {
			loadingGeo = false;
		}
	});

	function resetProvince(): void {
		form.provinceId = 0;
		form.districtId = 0;
	}

	function resetDistrict(): void {
		form.districtId = 0;
	}

	function inputClassFor(field: keyof typeof form): string {
		return `${inputClass} ${fieldErrors[field] ? 'border-2 border-line-error-strong bg-fill-error-weak' : ''}`;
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
			formError = `Revisa ${Object.keys(errors).length === 1 ? 'el campo marcado' : `los ${Object.keys(errors).length} campos marcados`}.`;
			formElement?.scrollIntoView({ behavior: 'smooth', block: 'start' });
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
			return;
		}

		submitting = true;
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

			const sourceId = fakePayment
				? fakeSourceId()
				: await requestCulqiToken(preparation.amount, `Pedido ${preparation.orderId}`);

			await confirmCheckout(preparation.orderToken, sourceId);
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
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Checkout | Afrodita Joyería</title>
	<meta name="robots" content="noindex" />
</svelte:head>

{#if !ready}
	<main class="mx-auto max-w-6xl px-4 py-16 sm:px-6">
		<p class="text-small text-ink-weak">Preparando tu checkout…</p>
	</main>
{:else}
	<main class="mx-auto max-w-6xl px-4 py-10 sm:px-6 sm:py-14">
		<h1 class="text-h1 font-semibold text-ink-strong">Finalizar compra</h1>
		<p class="mt-2 text-small text-ink-weak">Completa tus datos y elige dónde recibir tu pedido.</p>

		<form
			class="mt-8 grid gap-8 lg:grid-cols-[minmax(0,1fr)_380px] lg:items-start"
			bind:this={formElement}
			onsubmit={submit}
			novalidate
		>
			<div class="flex flex-col gap-10">
				{#if formError}
					<Alert tone="error" title="No pudimos completar el pedido" message={formError} />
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
								class={inputClassFor('email')}
								aria-invalid={Boolean(fieldErrors.email)}
								bind:value={form.email}
							/>
						</Field>

						<Field label="Nombres" forId="firstName" required error={fieldErrors.firstName}>
							<input
								id="firstName"
								type="text"
								autocomplete="given-name"
								class={inputClassFor('firstName')}
								aria-invalid={Boolean(fieldErrors.firstName)}
								bind:value={form.firstName}
							/>
						</Field>

						<Field label="Apellidos" forId="lastName" required error={fieldErrors.lastName}>
							<input
								id="lastName"
								type="text"
								autocomplete="family-name"
								class={inputClassFor('lastName')}
								aria-invalid={Boolean(fieldErrors.lastName)}
								bind:value={form.lastName}
							/>
						</Field>

						<Field label="Teléfono" forId="phone" required error={fieldErrors.phone}>
							<input
								id="phone"
								type="tel"
								autocomplete="tel"
								class={inputClassFor('phone')}
								aria-invalid={Boolean(fieldErrors.phone)}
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
								<input id="docNumber" type="text" class={inputClass} bind:value={form.docNumber} />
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
							error={fieldErrors.departmentId}
						>
							<select
								id="departmentId"
								class={inputClassFor('departmentId')}
								aria-invalid={Boolean(fieldErrors.departmentId)}
								autocomplete="address-level1"
								bind:value={form.departmentId}
								onchange={resetProvince}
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
								class={inputClassFor('provinceId')}
								aria-invalid={Boolean(fieldErrors.provinceId)}
								autocomplete="address-level2"
								bind:value={form.provinceId}
								onchange={resetDistrict}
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
								class={inputClassFor('districtId')}
								aria-invalid={Boolean(fieldErrors.districtId)}
								autocomplete="address-level3"
								bind:value={form.districtId}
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
								class={inputClassFor('addressLine')}
								aria-invalid={Boolean(fieldErrors.addressLine)}
								bind:value={form.addressLine}
							/>
						</Field>

						<Field
							label="Referencia"
							forId="reference"
							optional
							hint="Un dato que ayude al repartidor a llegar."
						>
							<input id="reference" type="text" class={inputClass} bind:value={form.reference} />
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
								bind:value={form.observation}></textarea>
						</Field>
					</div>
				</section>

				<section aria-labelledby="pago">
					<h2 id="pago" class="text-h3 font-semibold">Pago</h2>
					<p class="mt-1 text-small text-ink-weak">
						Al confirmar, se abrirá la pasarela segura de Culqi para ingresar los datos de tu
						tarjeta.
					</p>

					{#if fakePayment}
						<div class="mt-4">
							<Alert
								tone="information"
								title="Modo de prueba"
								message="Culqi no está configurado: no se hará un cobro real ni se reservará stock en la tienda."
							/>
						</div>
					{/if}
				</section>

				<div class="lg:hidden">
					<CheckoutSummary
						{estimatedTotal}
						{shippingCents}
						provinceName={province?.name}
						{fakePayment}
						{submitting}
					/>
				</div>

				<div class="hidden lg:block">
					<Button type="submit" full disabled={submitting || loadingGeo}>
						{submitting
							? 'Procesando pago…'
							: fakePayment
								? `Confirmar pedido de prueba · ${formatPrice(estimatedTotal)}`
								: `Pagar ${formatPrice(estimatedTotal)}`}
					</Button>
					<p class="mt-3 text-tiny text-ink-weak">
						Al confirmar aceptas que revisemos tu pedido antes de prepararlo.
					</p>
				</div>
			</div>

			<aside class="hidden lg:sticky lg:top-24 lg:block">
				<CheckoutSummary
					{estimatedTotal}
					{shippingCents}
					provinceName={province?.name}
					{fakePayment}
					{submitting}
				/>
			</aside>
		</form>
	</main>
{/if}
