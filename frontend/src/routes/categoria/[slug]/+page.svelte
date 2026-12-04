<script lang="ts">
	import Button from '$lib/components/Button.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';
	import JsonLd from '$lib/components/JsonLd.svelte';
	import ProductCard from '$lib/components/ProductCard.svelte';
	import { breadcrumbJsonLd } from '$lib/seo';
	import { siteUrl } from '$lib/site';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const site = siteUrl();
	const canonical = $derived(`${site}/categoria/${data.category.slug}`);
	const description = $derived(
		`Descubre ${data.category.name.toLowerCase()} de Afrodita Joyería. Joyería fina en plata 925 y oro con envío a todo el Perú.`
	);
	const ogImage = $derived(
		data.category.imageSizes?.gallery ?? data.category.image ?? `${site}/og-default.jpg`
	);
</script>

<svelte:head>
	<title>{data.category.name} | Afrodita Joyería</title>
	<meta name="description" content={description} />
	<link rel="canonical" href={canonical} />
	<meta property="og:type" content="website" />
	<meta property="og:title" content={`${data.category.name} | Afrodita Joyería`} />
	<meta property="og:description" content={description} />
	<meta property="og:image" content={ogImage} />
	<meta property="og:image:alt" content={`${data.category.name} de Afrodita Joyería`} />
	<meta property="og:url" content={canonical} />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content={`${data.category.name} | Afrodita Joyería`} />
	<meta name="twitter:description" content={description} />
	<meta name="twitter:image" content={ogImage} />
</svelte:head>

<JsonLd
	data={breadcrumbJsonLd(
		[
			{ name: 'Inicio', path: '/' },
			{ name: data.category.name, path: `/categoria/${data.category.slug}` }
		],
		site
	)}
/>

<main class="page-container py-10 sm:py-14">
	<nav class="mb-6 text-tiny text-ink-weak" aria-label="Migas de pan">
		<a class="underline-offset-4 hover:text-ink-strong hover:underline" href="/">Inicio</a>
		<span aria-hidden="true"> / </span>
		<span class="text-ink-strong" aria-current="page">{data.category.name}</span>
	</nav>

	<h1 class="text-h1 font-semibold text-ink-strong">{data.category.name}</h1>

	{#if data.products.length > 0}
		<p class="mt-2 text-small text-ink-weak">
			{data.products.length}
			{data.products.length === 1 ? 'pieza' : 'piezas'}
		</p>
		<div class="mt-8 grid grid-cols-2 gap-x-4 gap-y-8 sm:gap-x-6 md:grid-cols-4">
			{#each data.products as product (product.id)}
				<ProductCard {product} />
			{/each}
		</div>
	{:else}
		<div class="mt-8">
			<EmptyState
				title="Aún no hay piezas en esta categoría"
				message="Explora las demás colecciones de la tienda."
			>
				{#snippet action()}
					<Button href="/#novedades">Ver novedades</Button>
				{/snippet}
			</EmptyState>
		</div>
	{/if}
</main>
