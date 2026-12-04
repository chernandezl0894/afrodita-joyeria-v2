<script lang="ts">
	import Button from '$lib/components/Button.svelte';
	import JsonLd from '$lib/components/JsonLd.svelte';
	import ProductCard from '$lib/components/ProductCard.svelte';
	import ReviewCard from '$lib/components/ReviewCard.svelte';
	import ReviewMarquee from '$lib/components/ReviewMarquee.svelte';
	import Stars from '$lib/components/Stars.svelte';
	import { productImage, productImageResponsive, responsiveImage } from '$lib/images';
	import { organizationJsonLd, websiteJsonLd } from '$lib/seo';
	import { siteUrl } from '$lib/site';
	import type { Product } from '$lib/types';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let reviewsPaused = $state(false);

	const site = siteUrl();
	const canonical = `${site}/`;
	const heroPieces = $derived.by(() => {
		const leads: Product[] = [];
		const extras: Product[] = [];

		for (const section of data.sections) {
			const [lead, ...rest] = section.products;
			if (lead) {
				leads.push(lead);
			}
			extras.push(...rest);
		}

		return [...leads, ...extras]
			.filter((piece) => Boolean(productImage(piece, 'small')))
			.slice(0, 6);
	});
	const heroProduct = $derived(heroPieces[0]);
	const heroImage = $derived(heroProduct ? productImage(heroProduct, 'gallery') : undefined);
	const ogImage = $derived(heroImage ?? `${site}/og-default.jpg`);
	const hasReviewMarquee = $derived(data.storeReviews.items.length >= 4);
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
	<meta property="og:image:alt" content="Afrodita Joyería, joyería fina en Perú" />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content="Afrodita Joyería | Joyería fina en Perú" />
	<meta
		name="twitter:description"
		content="Piezas de joyería fina en plata 925 y oro. Anillos, collares, pulseras y aros con envío a todo el Perú."
	/>
	<meta name="twitter:image" content={ogImage} />
</svelte:head>

<JsonLd data={[organizationJsonLd(site), websiteJsonLd(site)]} />

<main>
	<section
		class="page-container grid items-center gap-10 pb-14 pt-10 md:pb-24 md:pt-16 lg:grid-cols-2 lg:gap-16"
	>
		<div class="max-w-xl">
			<h1 class="text-h1 font-semibold text-ink-strong md:text-display lg:text-h1 xl:text-display">
				Piezas que cuentan tu historia
			</h1>
			<p class="mt-6 max-w-md text-body text-ink-weak">
				Anillos, collares y pulseras en plata 925 y oro. Diseños atemporales para celebrar lo que
				importa.
			</p>
			<div class="mt-8 flex flex-col gap-3 sm:flex-row">
				<Button href="#novedades">Ver novedades</Button>
				<Button href="https://wa.me/51970866290" variant="secondary">Hablar por WhatsApp</Button>
			</div>
			<p class="mt-8 text-tiny text-ink-weak">
				Plata 925 y oro · Envíos a todo el Perú · Pagos seguros con Culqi
			</p>
		</div>
		{#if heroPieces.length > 0}
			<div class="grid grid-cols-3 gap-2 sm:gap-3">
				{#each heroPieces as piece, index (piece.id)}
					{@const image = productImageResponsive(piece, '(min-width: 1024px) 17vw, 33vw')}
					<a
						class="group block aspect-square overflow-hidden rounded-lg bg-surface-sunken"
						href={`/producto/${piece.slug}`}
					>
						<img
							src={image.src}
							srcset={image.srcset}
							sizes={image.sizes}
							width={image.width}
							height={image.height}
							alt={piece.name}
							loading={index < 3 ? 'eager' : 'lazy'}
							fetchpriority={index === 0 ? 'high' : 'auto'}
							decoding="async"
							class="h-full w-full object-cover transition duration-500 group-hover:scale-[1.04]"
						/>
					</a>
				{/each}
			</div>
		{/if}
	</section>

	{#if data.categories.length > 0}
		<section class="page-container pb-14 pt-10 md:pb-20 md:pt-16" aria-labelledby="colecciones">
			<h2 id="colecciones" class="text-h2 font-semibold text-ink-strong">Colecciones</h2>
			<div class="mt-8 grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 lg:grid-cols-5 lg:gap-x-6">
				{#each data.categories as category (category.id)}
					<a class="group flex flex-col gap-3" href={`/categoria/${category.slug}`}>
						<div class="aspect-[4/5] overflow-hidden rounded-lg bg-surface-sunken">
							{#if category.image}
								{@const image = responsiveImage(
									category.imageSizes,
									category.image,
									'(min-width: 1024px) 20vw, (min-width: 640px) 33vw, 50vw'
								)}
								<img
									src={image.src}
									srcset={image.srcset}
									sizes={image.sizes}
									width={image.width}
									height={image.height}
									alt=""
									loading="lazy"
									decoding="async"
									class="h-full w-full object-cover transition duration-500 group-hover:scale-[1.03]"
								/>
							{/if}
						</div>
						<span
							class="text-small font-semibold text-ink-strong underline-offset-4 group-hover:underline"
						>
							{category.name}
						</span>
					</a>
				{/each}
			</div>
		</section>
	{/if}

	{#if data.sections.length > 0}
		<section
			id="novedades"
			class="scroll-mt-32 border-t border-line-weak"
			aria-labelledby="novedades-titulo"
		>
			<div class="page-container py-14 md:py-20">
				<h2 id="novedades-titulo" class="text-h2 font-semibold text-ink-strong">Novedades</h2>
				<p class="mt-3 max-w-prose text-small text-ink-weak">
					Las piezas más recientes de cada colección.
				</p>

				<div class="mt-10 space-y-14 md:mt-14 md:space-y-20">
					{#each data.sections as section (section.category.id)}
						<section aria-labelledby={`categoria-${section.category.id}`}>
							<div class="flex flex-wrap items-end justify-between gap-x-6 gap-y-2">
								<h3
									id={`categoria-${section.category.id}`}
									class="text-h3 font-semibold text-ink-strong"
								>
									{section.category.name}
								</h3>
								<a
									class="group inline-flex min-h-12 items-center gap-2 text-small text-ink-strong underline decoration-line-strong underline-offset-4 hover:decoration-ink-strong"
									href={`/categoria/${section.category.slug}`}
									aria-label={`Ver todos los productos de ${section.category.name}`}
								>
									Ver todo
									<svg
										aria-hidden="true"
										class="h-4 w-4 transition group-hover:translate-x-0.5"
										viewBox="0 0 24 24"
										fill="none"
										stroke="currentColor"
										stroke-width="1.75"
										stroke-linecap="round"
										stroke-linejoin="round"
									>
										<path d="M5 12h14" />
										<path d="m13 6 6 6-6 6" />
									</svg>
								</a>
							</div>
							<div class="mt-5 grid grid-cols-2 gap-x-4 gap-y-8 sm:gap-x-6 md:grid-cols-4">
								{#each section.products as product (product.id)}
									<ProductCard {product} />
								{/each}
							</div>
						</section>
					{/each}
				</div>
			</div>
		</section>
	{/if}

	{#if data.storeReviews.count > 0}
		<section class="border-t border-line-weak" aria-labelledby="opiniones">
			<div class="page-container py-14 md:py-20">
				<div class="flex flex-wrap items-end justify-between gap-x-6 gap-y-3">
					<div>
						<h2 id="opiniones" class="text-h2 font-semibold text-ink-strong">
							Lo que dicen nuestras clientas
						</h2>
						<div class="mt-3 flex items-center gap-2">
							<Stars rating={data.storeReviews.average} />
							<span class="text-small text-ink-weak">
								{data.storeReviews.average.toFixed(1)} · {data.storeReviews.count}
								{data.storeReviews.count === 1 ? 'reseña' : 'reseñas'}
							</span>
						</div>
					</div>
					{#if hasReviewMarquee}
						<button
							type="button"
							class="ml-auto inline-flex min-h-12 items-center gap-2 rounded-lg px-3 text-small text-ink-weak transition hover:bg-fill-hover hover:text-ink-strong focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus focus-visible:ring-offset-2 motion-reduce:hidden"
							aria-label={reviewsPaused ? 'Reanudar las reseñas' : 'Pausar las reseñas'}
							aria-controls="resenas-marquesina"
							onclick={() => (reviewsPaused = !reviewsPaused)}
						>
							{#if reviewsPaused}
								<svg aria-hidden="true" class="h-4 w-4" viewBox="0 0 24 24" fill="currentColor">
									<path d="M8 5v14l11-7z" />
								</svg>
							{:else}
								<svg aria-hidden="true" class="h-4 w-4" viewBox="0 0 24 24" fill="currentColor">
									<rect x="6" y="4" width="4" height="16" rx="1" />
									<rect x="14" y="4" width="4" height="16" rx="1" />
								</svg>
							{/if}
							{reviewsPaused ? 'Reanudar' : 'Pausar'}
						</button>
					{/if}
				</div>

				{#if hasReviewMarquee}
					<div class="mt-8">
						<ReviewMarquee reviews={data.storeReviews.items} paused={reviewsPaused} />
					</div>
				{:else}
					<ul class="mt-8 grid gap-4 md:grid-cols-2 lg:grid-cols-3">
						{#each data.storeReviews.items as review (review.id)}
							<ReviewCard {review} />
						{/each}
					</ul>
				{/if}
			</div>
		</section>
	{/if}
</main>
