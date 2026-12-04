<script lang="ts">
	import { onMount } from 'svelte';
	import { trackPurchaseOnce } from '$lib/analytics';
	import Button from '$lib/components/Button.svelte';
	import { formatPrice } from '$lib/format';
	import { shippingAddressLabel } from '$lib/shipping';
	import type { OrderStatus } from '$lib/types';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const order = $derived(data.order);
	const createdAt = $derived(
		new Intl.DateTimeFormat('es-PE', {
			dateStyle: 'long',
			timeZone: 'America/Lima'
		}).format(new Date(order.createdAt))
	);
	const address = $derived(shippingAddressLabel(order));

	const statusCopy: Record<
		OrderStatus,
		{ label: string; tone: 'success' | 'warning' | 'error' | 'information' }
	> = {
		synced: { label: 'Pago confirmado', tone: 'success' },
		paid: { label: 'Pago confirmado, sincronizando pedido', tone: 'success' },
		reserved: { label: 'Reservando stock', tone: 'information' },
		pending_payment: { label: 'Pago pendiente', tone: 'warning' },
		sync_failed: { label: 'Pago recibido, confirmación pendiente', tone: 'information' },
		payment_failed: { label: 'Pago no completado', tone: 'error' },
		cancelled: { label: 'Pedido cancelado', tone: 'error' },
		refunded: { label: 'Pedido reembolsado', tone: 'information' }
	};
	const status = $derived(statusCopy[order.status] ?? statusCopy.pending_payment);
	const isSuccess = $derived(order.status === 'synced' || order.status === 'paid');
	const isRefunded = $derived(order.status === 'refunded');
	const heading = $derived(
		isSuccess
			? '¡Gracias por tu compra!'
			: isRefunded
				? 'Tu pedido fue reembolsado'
				: order.status === 'payment_failed'
					? 'No pudimos completar el pago'
					: 'Tu pedido está en proceso'
	);
	const intro = $derived(
		isSuccess
			? `Recibimos tu pedido. Te enviamos la confirmación a ${order.customer.email}.`
			: isRefunded
				? 'Procesamos el reembolso de tu pedido. Si tienes dudas, escríbenos por WhatsApp.'
				: order.status === 'payment_failed'
					? 'No se realizó ningún cobro. Vuelve al carrito para intentarlo de nuevo.'
					: `Estamos confirmando tu pedido. Te avisaremos en ${order.customer.email} cuando esté listo.`
	);

	const toneClasses = {
		success: 'border-line-success-strong/30 bg-fill-success-weak text-ink-success',
		warning: 'border-line-warning-strong/30 bg-fill-warning-weak text-ink-warning',
		error: 'border-line-error-strong/30 bg-fill-error-weak text-ink-error',
		information: 'border-line-information-strong/30 bg-fill-information-weak text-ink-information'
	};

	onMount(() => {
		if (isSuccess) {
			trackPurchaseOnce(order.publicToken, order.grandTotal);
		}
	});
</script>

<svelte:head>
	<title>{isSuccess ? 'Gracias por tu compra' : 'Estado del pedido'} | Afrodita Joyería</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<main class="page-container py-10 sm:py-14">
	<div class="mx-auto max-w-3xl">
		<div class="text-center">
			<span
				class="mx-auto inline-flex h-14 w-14 items-center justify-center rounded-full border {toneClasses[
					status.tone
				]}"
				aria-hidden="true"
			>
				{#if isSuccess}
					<svg
						class="h-7 w-7"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="m5 12 5 5L20 7" />
					</svg>
				{:else}
					<svg
						class="h-7 w-7"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<circle cx="12" cy="12" r="9" />
						<path d="M12 8v5" />
						<path d="M12 16h.01" />
					</svg>
				{/if}
			</span>
			<h1 class="mt-5 text-h1 font-semibold text-ink-strong">{heading}</h1>
			<p class="mx-auto mt-3 max-w-lg break-words text-body text-ink-weak">{intro}</p>
			<span
				class="mt-5 inline-flex items-center gap-2 rounded-full border px-3 py-1 text-tiny font-semibold {toneClasses[
					status.tone
				]}"
			>
				{status.label}
			</span>
		</div>

		<section class="mt-10 rounded-lg border border-line-weak bg-surface-raised">
			<div
				class="flex flex-col gap-2 border-b border-line-weak p-5 sm:flex-row sm:items-center sm:justify-between"
			>
				<div>
					<p class="text-tiny uppercase tracking-[2px] text-ink-weak">Pedido</p>
					<p class="mt-1 text-small font-semibold text-ink-strong">{order.id}</p>
				</div>
				<p class="text-tiny text-ink-weak">{createdAt}</p>
			</div>

			<ul class="divide-y divide-line-weak p-5">
				{#each order.items as item (item.variantId)}
					<li class="flex gap-4 py-4 first:pt-0 last:pb-0">
						<div class="h-16 w-16 shrink-0 overflow-hidden rounded-lg bg-surface-sunken">
							{#if item.image}
								<img
									src={item.image}
									alt=""
									width="1000"
									height="1000"
									loading="lazy"
									decoding="async"
									class="h-full w-full object-cover"
								/>
							{/if}
						</div>
						<div class="min-w-0 flex-1">
							<p class="text-small font-semibold text-ink-strong">{item.name}</p>
							<p class="mt-1 text-tiny text-ink-weak">
								Cantidad {item.quantity} · {formatPrice(item.unitPrice)}
							</p>
						</div>
						<p class="text-small font-semibold text-ink-strong">{formatPrice(item.lineTotal)}</p>
					</li>
				{/each}
			</ul>

			<dl class="space-y-2 border-t border-line-weak p-5 text-small">
				<div class="flex justify-between gap-4">
					<dt class="text-ink-weak">Subtotal</dt>
					<dd class="text-ink-strong">{formatPrice(order.subtotal)}</dd>
				</div>
				<div class="flex justify-between gap-4">
					<dt class="text-ink-weak">Envío</dt>
					<dd class="text-ink-strong">{formatPrice(order.shippingTotal)}</dd>
				</div>
				{#if order.discountTotal > 0}
					<div class="flex justify-between gap-4">
						<dt class="text-ink-weak">Descuento</dt>
						<dd class="text-ink-success">-{formatPrice(order.discountTotal)}</dd>
					</div>
				{/if}
				<div class="flex justify-between gap-4 border-t border-line-weak pt-3">
					<dt class="font-semibold text-ink-strong">Total</dt>
					<dd class="text-h4 font-semibold text-ink-strong">{formatPrice(order.grandTotal)}</dd>
				</div>
			</dl>
		</section>

		<section class="mt-6 rounded-lg border border-line-weak bg-surface-alternate p-5">
			<h2 class="text-small font-semibold text-ink-strong">Envío</h2>
			<p class="mt-2 text-small text-ink-weak">{address || 'Dirección por confirmar'}</p>
			{#if order.customer.firstName || order.customer.lastName}
				<p class="mt-1 text-small text-ink-weak">
					{[order.customer.firstName, order.customer.lastName].filter(Boolean).join(' ')}
				</p>
			{/if}
			{#if order.customer.phone}
				<p class="mt-1 text-small text-ink-weak">Teléfono: {order.customer.phone}</p>
			{/if}
		</section>

		<div class="mt-8 flex flex-col gap-3 sm:flex-row">
			{#if order.status === 'payment_failed'}
				<Button href="/carrito">Volver al carrito</Button>
			{:else}
				<Button href="/">Seguir comprando</Button>
			{/if}
			<Button href="https://wa.me/51970866290" variant="secondary">Consultar por WhatsApp</Button>
		</div>
	</div>
</main>
