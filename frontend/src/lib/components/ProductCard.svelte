<script lang="ts">
	import { formatPrice } from '../format';
	import { inStock, productPrice } from '../pricing';
	import type { Product } from '../types';

	let { product }: { product: Product } = $props();

	const price = $derived(productPrice(product));
	const image = $derived(product.imageSizes?.small ?? product.image);
</script>

<a class="group block" href={`/producto/${product.slug}`}>
	<div class="aspect-square overflow-hidden rounded-xl bg-neutral-100">
		{#if image}
			<img
				src={image}
				alt={product.name}
				loading="lazy"
				class="h-full w-full object-cover transition duration-300 group-hover:scale-105"
			/>
		{/if}
	</div>
	<h3 class="mt-3 text-sm font-medium text-neutral-900">{product.name}</h3>
	<p class="mt-1 text-sm text-neutral-600">
		{formatPrice(price.current)}
		{#if price.original}
			<span class="ml-2 text-xs text-neutral-400 line-through">{formatPrice(price.original)}</span>
		{/if}
		{#if !inStock(product)}
			<span class="ml-2 text-xs text-red-600">Agotado</span>
		{/if}
	</p>
</a>
