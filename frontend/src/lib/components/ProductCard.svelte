<script lang="ts">
	import { formatPrice } from '$lib/format';
	import { productImage } from '$lib/images';
	import { inStock, productPrice } from '$lib/pricing';
	import type { Product } from '$lib/types';

	let { product }: { product: Product } = $props();

	const price = $derived(productPrice(product));
	const image = $derived(productImage(product, 'small'));
	const discount = $derived(
		price.original && price.original > price.current
			? Math.round((1 - price.current / price.original) * 100)
			: 0
	);
</script>

<a class="group flex h-full flex-col gap-2" href={`/producto/${product.slug}`}>
	<div class="relative aspect-square overflow-hidden rounded-lg bg-surface-sunken">
		{#if image}
			<img
				src={image}
				alt={product.name}
				loading="lazy"
				decoding="async"
				class="h-full w-full object-cover transition duration-500 group-hover:scale-[1.03]"
			/>
		{/if}
		{#if discount > 0}
			<span
				class="absolute left-2 top-2 rounded bg-surface-base/90 px-2 py-1 text-tiny font-semibold text-ink-strong"
			>
				<span class="sr-only">{discount}% de descuento</span>
				<span aria-hidden="true">-{discount}%</span>
			</span>
		{/if}
	</div>
	<div class="flex flex-1 flex-col">
		<h3 class="text-small text-ink-strong underline-offset-4 group-hover:underline">
			{product.name}
		</h3>
		<div class="mt-auto pt-1">
			<p class="text-small text-ink-strong">
				{formatPrice(price.current)}
				{#if price.original}
					<span class="ml-1 text-tiny text-ink-weak line-through">
						{formatPrice(price.original)}
					</span>
				{/if}
			</p>
			{#if !inStock(product)}
				<p class="mt-1 text-tiny text-ink-error">Agotado</p>
			{/if}
		</div>
	</div>
</a>
