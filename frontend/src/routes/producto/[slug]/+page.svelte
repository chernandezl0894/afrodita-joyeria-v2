<script lang="ts">
	import JsonLd from '$lib/components/JsonLd.svelte';
	import { formatPrice } from '$lib/format';
	import { inStock, productPrice, totalStock } from '$lib/pricing';
	import { breadcrumbJsonLd, productJsonLd, stripHtml } from '$lib/seo';
	import { siteUrl } from '$lib/site';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const product = $derived(data.product);
	const price = $derived(productPrice(product));
	const available = $derived(inStock(product));
	const stock = $derived(totalStock(product));
	const gallery = $derived(
		[...(product.images ?? [])].sort((a, b) => a.sortOrder - b.sortOrder)
	);
	const primary = $derived(
		gallery.find((image) => image.isPrimary)?.url ?? gallery[0]?.url ?? product.image
	);
	const description = $derived(stripHtml(product.description).slice(0, 160));
	const site = siteUrl();
	const canonical = $derived(`${site}/producto/${product.slug}`);
	const whatsapp = $derived(
		`https://wa.me/51970866290?text=${encodeURIComponent(`Hola, me interesa ${product.name}`)}`
	);
</script>

<svelte:head>
	<title>{product.name} | Afrodita Joyería</title>
	<meta name="description" content={description} />
	<link rel="canonical" href={canonical} />
	<meta property="og:type" content="product" />
	<meta property="og:title" content={product.name} />
	<meta property="og:description" content={description} />
	<meta property="og:image" content={primary} />
	<meta property="og:url" content={canonical} />
	<meta name="twitter:card" content="summary_large_image" />
	<JsonLd data={productJsonLd(product, site)} />
	<JsonLd
		data={breadcrumbJsonLd(
			[
				{ name: 'Inicio', path: '/' },
				{ name: product.name, path: `/producto/${product.slug}` }
			],
			site
		)}
	/>
</svelte:head>

<main class="mx-auto max-w-6xl px-4 py-10">
	<nav class="mb-6 text-xs text-neutral-500">
		<a class="hover:text-neutral-900" href="/">Inicio</a> / <span>{product.name}</span>
	</nav>

	<div class="grid gap-10 md:grid-cols-2">
		<div>
			<div class="aspect-square overflow-hidden rounded-2xl bg-neutral-100">
				{#if primary}
					<img src={primary} alt={product.name} class="h-full w-full object-cover" />
				{/if}
			</div>
			{#if gallery.length > 1}
				<div class="mt-3 grid grid-cols-5 gap-2">
					{#each gallery as image (image.id)}
						<div class="aspect-square overflow-hidden rounded-lg bg-neutral-100">
							<img
								src={image.sizes?.thumbnail ?? image.url}
								alt={image.alt ?? product.name}
								loading="lazy"
								class="h-full w-full object-cover"
							/>
						</div>
					{/each}
				</div>
			{/if}
		</div>

		<div>
			<h1 class="text-3xl font-semibold tracking-tight">{product.name}</h1>
			<p class="mt-4 text-2xl font-medium">{formatPrice(price.current)}</p>
			{#if price.original}
				<p class="text-sm text-neutral-400 line-through">{formatPrice(price.original)}</p>
			{/if}
			<p class="mt-2 text-sm {available ? 'text-emerald-700' : 'text-red-600'}">
				{available ? `Disponible (${stock} unidades)` : 'Agotado por ahora'}
			</p>

			<a
				class="mt-8 inline-flex rounded-full bg-neutral-900 px-6 py-3 text-sm font-medium text-white transition hover:bg-neutral-700"
				href={whatsapp}
				target="_blank"
				rel="noopener"
			>
				Consultar por WhatsApp
			</a>

			<div class="prose prose-sm mt-10 max-w-none text-neutral-700">
				<!-- eslint-disable-next-line svelte/no-at-html-tags -->
				{@html product.description}
			</div>
		</div>
	</div>
</main>
