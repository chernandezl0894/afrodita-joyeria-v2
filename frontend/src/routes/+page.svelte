<script lang="ts">
	import JsonLd from '$lib/components/JsonLd.svelte';
	import ProductCard from '$lib/components/ProductCard.svelte';
	import { organizationJsonLd } from '$lib/seo';
	import { siteUrl } from '$lib/site';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const site = siteUrl();
	const canonical = `${site}/`;
	const ogImage = $derived(data.products[0]?.image ?? `${site}/favicon.svg`);
</script>

<svelte:head>
	<title>Afrodita Joyería | Joyería fina en Perú</title>
	<meta
		name="description"
		content="Piezas de joyería fina en plata y oro. Anillos, collares, pulseras y aros con envío a todo el Perú."
	/>
	<link rel="canonical" href={canonical} />
	<meta property="og:type" content="website" />
	<meta property="og:title" content="Afrodita Joyería" />
	<meta property="og:description" content="Piezas de joyería fina en plata y oro. Envíos a todo el Perú." />
	<meta property="og:url" content={canonical} />
	<meta property="og:image" content={ogImage} />
	<meta name="twitter:card" content="summary_large_image" />
	<JsonLd data={organizationJsonLd(site)} />
</svelte:head>

<main class="mx-auto max-w-6xl px-4">
	<section class="py-16 text-center">
		<p class="text-xs uppercase tracking-[0.3em] text-neutral-500">Joyería fina</p>
		<h1 class="mt-4 text-4xl font-semibold tracking-tight sm:text-5xl">Afrodita Joyería</h1>
		<p class="mx-auto mt-4 max-w-xl text-neutral-600">
			Piezas atemporales en plata y oro. Diseños para celebrar lo que importa.
		</p>
	</section>

	{#if data.categories.length > 0}
		<section class="pb-12">
			<h2 class="mb-4 text-lg font-semibold">Categorías</h2>
			<div class="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-5">
				{#each data.categories as category (category.id)}
					<a
						class="rounded-xl border border-neutral-200 p-4 text-sm transition hover:border-neutral-400"
						href={`/categoria/${category.slug}`}
					>
						{category.name}
					</a>
				{/each}
			</div>
		</section>
	{/if}

	<section class="pb-16">
		<h2 class="mb-4 text-lg font-semibold">Destacados</h2>
		<div class="grid grid-cols-2 gap-6 md:grid-cols-4">
			{#each data.products as product (product.id)}
				<ProductCard {product} />
			{/each}
		</div>
	</section>
</main>
