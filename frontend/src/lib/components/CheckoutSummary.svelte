<script lang="ts">
	import Button from '$lib/components/Button.svelte';
	import { cart } from '$lib/cart.svelte';
	import { formatPrice } from '$lib/format';

	let {
		estimatedTotal,
		shippingCents,
		provinceName,
		fakePayment,
		submitting
	}: {
		estimatedTotal: number;
		shippingCents: number;
		provinceName?: string;
		fakePayment: boolean;
		submitting: boolean;
	} = $props();
</script>

<div class="rounded-card border border-line-weak bg-surface-raised p-6 shadow-raised">
	<h2 class="text-h4 font-semibold">Tu pedido</h2>
	<ul class="mt-4 divide-y divide-line-weak border-y border-line-weak">
		{#each cart.items as item (item.variantId)}
			<li class="flex gap-3 py-3">
				<div class="h-14 w-14 shrink-0 overflow-hidden rounded-lg bg-surface-sunken">
					{#if item.image}
						<img src={item.image} alt="" loading="lazy" class="h-full w-full object-cover" />
					{/if}
				</div>
				<div class="min-w-0 flex-1">
					<p class="text-small font-semibold text-ink-strong">{item.name}</p>
					<p class="mt-1 text-tiny text-ink-weak">
						{[item.color, item.size].filter(Boolean).join(' · ')}{[item.color, item.size].filter(
							Boolean
						).length > 0
							? ' · '
							: ''}Cantidad {item.quantity}
					</p>
				</div>
				<p class="text-small font-semibold text-ink-strong">
					{formatPrice(item.price * item.quantity)}
				</p>
			</li>
		{/each}
	</ul>
	<dl class="mt-4 space-y-2 text-small">
		<div class="flex justify-between gap-4">
			<dt class="text-ink-weak">Subtotal</dt>
			<dd class="font-semibold text-ink-strong">{formatPrice(cart.subtotal)}</dd>
		</div>
		<div class="flex justify-between gap-4">
			<dt class="text-ink-weak">Envío</dt>
			<dd class="text-ink-strong">
				{provinceName ? formatPrice(shippingCents) : 'Elige tu provincia'}
			</dd>
		</div>
		<div class="flex justify-between gap-4 border-t border-line-weak pt-3">
			<dt class="font-semibold text-ink-strong">Total</dt>
			<dd class="text-h4 font-semibold text-ink-strong">{formatPrice(estimatedTotal)}</dd>
		</div>
	</dl>
	<div class="mt-6 lg:hidden">
		<Button type="submit" full disabled={submitting}>
			{submitting
				? 'Procesando pago…'
				: fakePayment
					? `Confirmar pedido de prueba · ${formatPrice(estimatedTotal)}`
					: `Pagar ${formatPrice(estimatedTotal)}`}
		</Button>
	</div>
	<p class="mt-4 text-tiny text-ink-weak">
		Pago seguro con Culqi. No guardamos los datos de tu tarjeta.
	</p>
</div>
