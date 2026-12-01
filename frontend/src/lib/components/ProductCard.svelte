<script lang="ts">
	import { productImage } from '$lib/images';
	import { inStock, productPrice } from '$lib/pricing';
	import type { Product } from '$lib/types';
	import Price from './Price.svelte';

	let { product }: { product: Product } = $props();

	const price = $derived(productPrice(product));
	const image = $derived(productImage(product, 'small'));
	const discount = $derived(
		price.original && price.original > price.current
			? Math.round((1 - price.current / price.original) * 100)
			: 0
	);
</script>

<a
	class="group flex h-full flex-col overflow-hidden rounded-card border border-line-weak bg-surface-raised p-3 shadow-raised transition hover:-translate-y-0.5 hover:shadow-overlay"
	href={`/producto/${product.slug}`}
>
	<div class="relative aspect-square overflow-hidden rounded-xl bg-surface-sunken">
		{#if image}
			<img
				src={image}
				alt={product.name}
				loading="lazy"
				class="h-full w-full object-cover transition duration-300 group-hover:scale-105"
			/>
		{/if}
		{#if discount > 0}
			<span
				class="absolute left-2 top-2 rounded-full bg-fill-brand px-2 py-1 text-tiny font-semibold text-ink-inverse-strong"
			>
				-{discount}%
			</span>
		{/if}
	</div>
	<div class="mt-3 flex flex-1 flex-col">
		<h3 class="text-small font-semibold text-ink-strong">{product.name}</h3>
		<div class="mt-auto pt-2">
			<Price current={price.current} original={price.original} />
			{#if !inStock(product)}
				<p class="mt-1 text-tiny text-ink-error">Agotado</p>
			{/if}
		</div>
	</div>
</a>
