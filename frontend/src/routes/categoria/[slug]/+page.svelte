<script lang="ts">
	import JsonLd from '$lib/components/JsonLd.svelte';
	import ProductCard from '$lib/components/ProductCard.svelte';
	import { breadcrumbJsonLd } from '$lib/seo';
	import { siteUrl } from '$lib/site';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const site = siteUrl();
	const canonical = $derived(`${site}/categoria/${data.category.slug}`);
</script>

<svelte:head>
	<title>{data.category.name} | Afrodita Joyería</title>
	<meta
		name="description"
		content={`Descubre ${data.category.name.toLowerCase()} de Afrodita Joyería. Joyería fina con envío a todo el Perú.`}
	/>
	<link rel="canonical" href={canonical} />
	<meta property="og:type" content="website" />
	<meta property="og:title" content={`${data.category.name} | Afrodita Joyería`} />
	<meta property="og:url" content={canonical} />
	<meta name="twitter:card" content="summary_large_image" />
	<JsonLd
		data={breadcrumbJsonLd(
			[
				{ name: 'Inicio', path: '/' },
				{ name: data.category.name, path: `/categoria/${data.category.slug}` }
			],
			site
		)}
	/>
</svelte:head>

<main class="mx-auto max-w-6xl px-4 py-10">
	<nav class="mb-6 text-xs text-neutral-500">
		<a class="hover:text-neutral-900" href="/">Inicio</a> / <span>{data.category.name}</span>
	</nav>

	<h1 class="text-3xl font-semibold tracking-tight">{data.category.name}</h1>

	{#if data.products.length === 0}
		<p class="mt-6 text-neutral-600">No hay productos en esta categoría por ahora.</p>
	{:else}
		<div class="mt-8 grid grid-cols-2 gap-6 md:grid-cols-4">
			{#each data.products as product (product.id)}
				<ProductCard {product} />
			{/each}
		</div>
	{/if}
</main>
