<script lang="ts">
	import Button from '$lib/components/Button.svelte';
	import JsonLd from '$lib/components/JsonLd.svelte';
	import ProductCard from '$lib/components/ProductCard.svelte';
	import { productImage } from '$lib/images';
	import { organizationJsonLd } from '$lib/seo';
	import { siteUrl } from '$lib/site';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const site = siteUrl();
	const canonical = `${site}/`;
	const heroImage = $derived(
		data.products[0] ? productImage(data.products[0], 'medium') : undefined
	);
	const ogImage = $derived(heroImage ?? `${site}/favicon.svg`);
</script>

<svelte:head>
	<title>Afrodita Joyería | Joyería fina en Perú</title>
	<meta
		name="description"
		content="Piezas de joyería fina en plata 925 y oro. Anillos, collares, pulseras y aros con envío a todo el Perú."
	/>
	<link rel="canonical" href={canonical} />
	<meta property="og:type" content="website" />
	<meta property="og:title" content="Afrodita Joyería" />
	<meta
		property="og:description"
		content="Piezas de joyería fina en plata y oro. Envíos a todo el Perú."
	/>
	<meta property="og:url" content={canonical} />
	<meta property="og:image" content={ogImage} />
	<meta name="twitter:card" content="summary_large_image" />
</svelte:head>

<JsonLd data={organizationJsonLd(site)} />

<main class="mx-auto max-w-6xl px-4 sm:px-6">
	<section class="grid items-center gap-10 py-12 md:grid-cols-2 md:py-20">
		<div class="max-w-xl">
			<p class="text-eyebrow uppercase text-ink-weak">Joyería fina en Perú</p>
			<h1 class="mt-4 text-h1 font-semibold text-ink-strong sm:text-display">
				Piezas que cuentan tu historia
			</h1>
			<p class="mt-5 text-body text-ink-weak">
				Anillos, collares y pulseras en plata 925 y oro. Diseños atemporales para celebrar lo que
				importa.
			</p>
			<div class="mt-8 flex flex-col gap-3 sm:flex-row">
				<Button href="#destacados">Ver piezas destacadas</Button>
				<Button href="https://wa.me/51970866290" variant="secondary">Hablar por WhatsApp</Button>
			</div>
		</div>
		{#if heroImage}
			<div class="aspect-square overflow-hidden rounded-card bg-surface-sunken shadow-raised">
				<img
					src={heroImage}
					alt="Joyería Afrodita"
					class="h-full w-full object-cover"
					fetchpriority="high"
				/>
			</div>
		{/if}
	</section>

	{#if data.categories.length > 0}
		<section class="border-t border-line-weak py-12" aria-labelledby="categorias">
			<div class="flex items-end justify-between gap-4">
				<div>
					<p class="text-eyebrow uppercase text-ink-weak">Explora</p>
					<h2 id="categorias" class="mt-2 text-h2 font-semibold">Categorías</h2>
				</div>
			</div>
			<div class="mt-6 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
				{#each data.categories as category (category.id)}
					<a
						class="group overflow-hidden rounded-card border border-line-weak bg-surface-raised shadow-raised transition hover:-translate-y-0.5 hover:shadow-overlay"
						href={`/categoria/${category.slug}`}
					>
						<div class="aspect-[4/3] overflow-hidden bg-surface-sunken">
							{#if category.image}
								<img
									src={category.imageSizes?.small ?? category.image}
									alt={category.name}
									loading="lazy"
									class="h-full w-full object-cover transition duration-300 group-hover:scale-105"
								/>
							{/if}
						</div>
						<p class="p-4 text-small font-semibold">{category.name}</p>
					</a>
				{/each}
			</div>
		</section>
	{/if}

	<section
		id="destacados"
		class="scroll-mt-24 border-t border-line-weak py-12"
		aria-labelledby="destacados-titulo"
	>
		<div>
			<p class="text-eyebrow uppercase text-ink-weak">Selección</p>
			<h2 id="destacados-titulo" class="mt-2 text-h2 font-semibold">Destacados</h2>
			<p class="mt-2 text-small text-ink-weak">
				Las piezas que más eligen para regalar y para usar todos los días.
			</p>
		</div>
		<div class="mt-6 grid grid-cols-2 gap-4 sm:gap-6 lg:grid-cols-4">
			{#each data.products as product (product.id)}
				<ProductCard {product} />
			{/each}
		</div>
	</section>
</main>
