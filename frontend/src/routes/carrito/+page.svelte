<script lang="ts">
	import { onMount } from 'svelte';
	import { trackEvent } from '$lib/analytics';
	import Button from '$lib/components/Button.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';
	import QuantityStepper from '$lib/components/QuantityStepper.svelte';
	import { cart } from '$lib/cart.svelte';
	import { formatPrice } from '$lib/format';

	onMount(() => {
		cart.init();
		if (cart.items.length > 0) {
			trackEvent('View cart', cart.subtotal);
		}
	});

	function variantLabel(color?: string, size?: string): string {
		return [color, size].filter(Boolean).join(' · ');
	}
</script>

<svelte:head>
	<title>Carrito | Afrodita Joyería</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<main class="page-container py-10 sm:py-14">
	<h1 class="text-h1 font-semibold text-ink-strong">Carrito</h1>

	{#if !cart.ready}
		<p class="mt-4 text-small text-ink-weak">Cargando tu carrito…</p>
	{:else if cart.items.length === 0}
		<div class="mt-8">
			<EmptyState
				title="Tu carrito está vacío"
				message="Explora nuestras piezas y agrega las que más te gusten."
			>
				{#snippet action()}
					<Button href="/">Ver piezas</Button>
				{/snippet}
			</EmptyState>
		</div>
	{:else}
		<div class="mt-8 grid gap-8 lg:grid-cols-[minmax(0,1fr)_360px] lg:items-start lg:gap-10">
			<section aria-label="Piezas en el carrito">
				<ul class="divide-y divide-line-weak border-y border-line-weak">
					{#each cart.items as item (item.variantId)}
						<li class="flex gap-4 py-5">
							<a
								class="h-24 w-24 shrink-0 overflow-hidden rounded-lg bg-surface-sunken sm:h-28 sm:w-28"
								href={`/producto/${item.slug}`}
								tabindex="-1"
								aria-hidden="true"
							>
								{#if item.image}
									<img
										src={item.imageSizes?.thumbnail ?? item.image}
										alt=""
										width="240"
										height="240"
										loading="lazy"
										decoding="async"
										class="h-full w-full object-cover"
									/>
								{/if}
							</a>

							<div class="flex min-w-0 flex-1 flex-col gap-2 sm:flex-row sm:justify-between">
								<div class="min-w-0">
									<a
										class="text-small font-semibold text-ink-strong underline-offset-4 hover:underline"
										href={`/producto/${item.slug}`}
									>
										{item.name}
									</a>
									{#if variantLabel(item.color, item.size)}
										<p class="mt-1 text-tiny text-ink-weak">
											{variantLabel(item.color, item.size)}
										</p>
									{/if}
									<p class="mt-1 text-tiny text-ink-weak">SKU {item.sku}</p>
									<p class="mt-2 text-small text-ink-strong">{formatPrice(item.price)}</p>
								</div>

								<div class="flex items-end justify-between gap-4 sm:flex-col sm:items-end">
									<div>
										<QuantityStepper
											value={item.quantity}
											max={item.stockAvailable}
											onchange={(next) => cart.setQuantity(item.variantId, next)}
										/>
										{#if item.quantity >= item.stockAvailable}
											<p class="mt-1 text-tiny text-ink-weak">Máximo disponible</p>
										{/if}
									</div>
									<div class="text-right">
										<p class="text-small font-semibold text-ink-strong">
											{formatPrice(item.price * item.quantity)}
										</p>
										<button
											type="button"
											class="mt-2 min-h-8 text-tiny font-semibold text-ink-brand underline underline-offset-4 transition hover:no-underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus focus-visible:ring-offset-2"
											onclick={() => {
												trackEvent('Remove from cart', item.price * item.quantity);
												cart.remove(item.variantId);
											}}
										>
											Quitar
										</button>
									</div>
								</div>
							</div>
						</li>
					{/each}
				</ul>
				<a
					class="mt-6 inline-block text-small font-semibold text-ink-brand underline underline-offset-4 hover:no-underline"
					href="/"
				>
					Seguir comprando
				</a>
			</section>

			<aside class="lg:sticky lg:top-24">
				<div class="rounded-lg border border-line-weak bg-surface-raised p-6">
					<div class="flex items-baseline justify-between gap-4">
						<h2 class="text-h4 font-semibold">Tu pedido</h2>
						<span class="text-tiny text-ink-weak">
							{cart.count}
							{cart.count === 1 ? 'artículo' : 'artículos'}
						</span>
					</div>
					<dl class="mt-4 space-y-2 text-small">
						<div class="flex justify-between gap-4">
							<dt class="text-ink-weak">Subtotal</dt>
							<dd class="font-semibold text-ink-strong">{formatPrice(cart.subtotal)}</dd>
						</div>
						<div class="flex justify-between gap-4">
							<dt class="text-ink-weak">Envío</dt>
							<dd class="text-ink-weak">Se calcula al pagar</dd>
						</div>
						<div class="flex justify-between gap-4 border-t border-line-weak pt-3">
							<dt class="font-semibold text-ink-strong">Total estimado</dt>
							<dd class="text-h4 font-semibold text-ink-strong">{formatPrice(cart.subtotal)}</dd>
						</div>
					</dl>
					<div class="mt-6 flex flex-col gap-3">
						<Button href="/checkout" full>Continuar al pago</Button>
					</div>
					<p class="mt-4 text-tiny text-ink-weak">
						Pagos seguros con Culqi. No guardamos los datos de tu tarjeta.
					</p>
				</div>
			</aside>
		</div>
	{/if}
</main>
