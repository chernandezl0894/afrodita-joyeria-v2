<script lang="ts">
	import { onMount } from 'svelte';
	import { trackEvent } from '$lib/analytics';
	import Alert from '$lib/components/Alert.svelte';
	import Button from '$lib/components/Button.svelte';
	import JsonLd from '$lib/components/JsonLd.svelte';
	import Price from '$lib/components/Price.svelte';
	import ProductCard from '$lib/components/ProductCard.svelte';
	import ReviewCard from '$lib/components/ReviewCard.svelte';
	import QuantityStepper from '$lib/components/QuantityStepper.svelte';
	import Stars from '$lib/components/Stars.svelte';
	import { cart } from '$lib/cart.svelte';
	import { responsiveImage } from '$lib/images';
	import { currentPrice, displayVariant, originalPrice } from '$lib/pricing';
	import {
		productCare,
		productDelivery,
		productMaterial,
		productSizeAndFit
	} from '$lib/product-info';
	import { breadcrumbJsonLd, productJsonLd, stripHtml, truncate } from '$lib/seo';
	import { siteUrl } from '$lib/site';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const product = $derived(data.product);
	const variants = $derived(product.variants ?? []);
	const gallery = $derived([...(product.images ?? [])].sort((a, b) => a.sortOrder - b.sortOrder));
	const primaryImage = $derived(
		gallery.find((image) => image.isPrimary)?.url ?? gallery[0]?.url ?? product.image
	);

	let selectedId = $state(0);
	let initializedProduct = $state(0);
	let manualImage = $state<string | null>(null);
	let quantity = $state(1);
	let added = $state(false);
	let videoOpen = $state(false);
	let videoButton = $state<HTMLButtonElement>();
	let closeVideoButton = $state<HTMLButtonElement>();

	const selectedVariant = $derived(
		variants.find((variant) => variant.id === selectedId) ?? displayVariant(product) ?? variants[0]
	);

	$effect(() => {
		if (initializedProduct === product.id) {
			return;
		}
		initializedProduct = product.id;
		selectedId = displayVariant(product)?.id ?? product.variants?.[0]?.id ?? 0;
		manualImage = null;
		quantity = 1;
		added = false;
	});
	const current = $derived(selectedVariant ? currentPrice(selectedVariant) : 0);
	const original = $derived(selectedVariant ? originalPrice(selectedVariant) : undefined);
	const available = $derived((selectedVariant?.stockAvailable ?? 0) > 0);
	const stock = $derived(selectedVariant?.stockAvailable ?? 0);
	const priceAmount = $derived((current / 100).toFixed(2));

	const colors = $derived([
		...new Set(
			variants.map((variant) => variant.color).filter((color): color is string => Boolean(color))
		)
	]);
	const sizes = $derived([
		...new Set(
			variants
				.filter(
					(variant) =>
						colors.length === 0 ||
						!selectedVariant?.color ||
						variant.color === selectedVariant.color
				)
				.map((variant) => variant.size)
				.filter((size): size is string => Boolean(size))
		)
	]);

	const imageSrc = $derived(
		manualImage ?? selectedVariant?.imageSizes?.gallery ?? selectedVariant?.image ?? primaryImage
	);
	const heroImage = $derived(
		responsiveImage(
			manualImage
				? gallery.find((image) => image.url === manualImage)?.sizes
				: (selectedVariant?.imageSizes ?? product.imageSizes),
			imageSrc,
			'(min-width: 1024px) 58vw, 100vw'
		)
	);
	const imageIndex = $derived(gallery.findIndex((image) => image.url === imageSrc) + 1);
	const description = $derived(truncate(stripHtml(product.description), 160));
	const shortDescription = $derived(product.shortDescription?.trim() ?? '');
	const reviews = $derived(data.productReviews);
	const storeReviews = $derived(data.storeReviews);
	const site = siteUrl();
	const canonical = $derived(`${site}/producto/${product.slug}`);
	const category = $derived(data.categories.find((entry) => entry.id === product.categoryId));
	const breadcrumbs = $derived([
		{ name: 'Inicio', path: '/' },
		...(category ? [{ name: category.name, path: `/categoria/${category.slug}` }] : []),
		{ name: product.name, path: `/producto/${product.slug}` }
	]);
	const whatsapp = $derived(
		`https://wa.me/51970866290?text=${encodeURIComponent(
			`Hola, me interesa ${product.name}${selectedVariant?.size ? ` (talla ${selectedVariant.size})` : ''}`
		)}`
	);

	onMount(() => {
		trackEvent('Product view', current);
	});

	$effect(() => {
		if (!videoOpen) {
			return;
		}
		closeVideoButton?.focus();
		const previousOverflow = document.body.style.overflow;
		document.body.style.overflow = 'hidden';
		return () => {
			document.body.style.overflow = previousOverflow;
		};
	});

	function variantForSize(size: string) {
		return variants.find(
			(variant) => variant.size === size && variant.color === selectedVariant?.color
		);
	}

	function pickColor(color: string) {
		const candidate =
			variants.find(
				(variant) => variant.color === color && variant.size === selectedVariant?.size
			) ??
			variants.find((variant) => variant.color === color && variant.stockAvailable > 0) ??
			variants.find((variant) => variant.color === color);
		if (candidate) {
			selectedId = candidate.id;
			manualImage = null;
			quantity = 1;
			added = false;
		}
	}

	function pickSize(size: string) {
		const candidate = variantForSize(size);
		if (candidate) {
			selectedId = candidate.id;
			manualImage = null;
			quantity = 1;
			added = false;
		}
	}

	function addToCart() {
		if (!selectedVariant) {
			return;
		}
		cart.add(
			{
				variantId: selectedVariant.id,
				productId: product.id,
				slug: product.slug,
				name: product.name,
				sku: selectedVariant.sku,
				image: selectedVariant.image || product.image,
				imageSizes: selectedVariant.imageSizes ?? product.imageSizes,
				price: currentPrice(selectedVariant),
				originalPrice: originalPrice(selectedVariant),
				color: selectedVariant.color ?? undefined,
				size: selectedVariant.size ?? undefined,
				stockAvailable: selectedVariant.stockAvailable
			},
			quantity
		);
		added = true;
		trackEvent('Add to cart', current * quantity);
	}

	function closeVideo() {
		videoOpen = false;
		videoButton?.focus();
	}
</script>

<svelte:head>
	<title>{product.name} | Afrodita Joyería</title>
	<meta name="description" content={description} />
	<link rel="canonical" href={canonical} />
	<meta property="og:type" content="product" />
	<meta property="og:title" content={product.name} />
	<meta property="og:description" content={description} />
	<meta property="og:image" content={imageSrc} />
	<meta property="og:url" content={canonical} />
	<meta property="og:image" content={imageSrc} />
	<meta property="og:image:alt" content={product.name} />
	<meta property="product:price:amount" content={priceAmount} />
	<meta property="product:price:currency" content="PEN" />
	<meta property="product:availability" content={available ? 'in stock' : 'out of stock'} />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content={product.name} />
	<meta name="twitter:description" content={description} />
	<meta name="twitter:image" content={imageSrc} />
</svelte:head>

<JsonLd data={[productJsonLd(product, site, reviews), breadcrumbJsonLd(breadcrumbs, site)]} />

<svelte:window
	onkeydown={(event) => {
		if (event.key === 'Escape') closeVideo();
	}}
/>

<main class="page-container py-10 sm:py-14">
	<nav class="mb-6 text-tiny text-ink-weak" aria-label="Migas de pan">
		<a class="underline-offset-4 hover:text-ink-strong hover:underline" href="/">Inicio</a>
		{#if category}
			<span aria-hidden="true"> / </span>
			<a
				class="underline-offset-4 hover:text-ink-strong hover:underline"
				href={`/categoria/${category.slug}`}
			>
				{category.name}
			</a>
		{/if}
		<span aria-hidden="true"> / </span>
		<span class="text-ink-strong" aria-current="page">{product.name}</span>
	</nav>

	<div class="flex flex-col gap-10 lg:flex-row lg:gap-16">
		<div class="contents lg:flex lg:w-7/12 lg:flex-col lg:gap-12">
			<div class="order-1 min-w-0">
				<div class="relative aspect-[687/747] overflow-hidden rounded-lg bg-surface-sunken">
					{#if heroImage.src}
						<img
							src={heroImage.src}
							srcset={heroImage.srcset}
							sizes={heroImage.sizes}
							width={heroImage.width}
							height={heroImage.height}
							alt={product.name}
							class="h-full w-full object-cover"
							fetchpriority="high"
						/>
					{/if}
					{#if gallery.length > 0 && imageIndex > 0}
						<span
							class="absolute bottom-4 left-4 rounded-full bg-surface-base px-2 py-1 text-tiny font-semibold text-ink-weak"
						>
							{imageIndex} / {gallery.length}
						</span>
					{/if}
					{#if product.youtubeVideoId}
						<button
							type="button"
							class="absolute bottom-4 right-4 inline-flex min-h-12 items-center gap-2 rounded-lg bg-fill-brand px-3 text-tiny font-semibold text-ink-inverse-strong transition hover:brightness-110 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus focus-visible:ring-offset-2"
							onclick={() => (videoOpen = true)}
							bind:this={videoButton}
						>
							<svg aria-hidden="true" class="h-4 w-4" viewBox="0 0 24 24" fill="currentColor">
								<path d="M8 5v14l11-7z" />
							</svg>
							Ver video
						</button>
					{/if}
				</div>
				{#if gallery.length > 1}
					<div class="mt-3 flex max-w-full gap-2 overflow-x-auto pb-1">
						{#each gallery as image (image.id)}
							<button
								type="button"
								class="h-20 w-20 shrink-0 overflow-hidden rounded-lg border bg-surface-sunken transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus focus-visible:ring-offset-2 {image.url ===
								imageSrc
									? 'border-line-focus ring-2 ring-line-focus ring-inset'
									: 'border-line-weak hover:border-line-strong'}"
								aria-label={`Ver imagen ${gallery.indexOf(image) + 1} de ${product.name}`}
								aria-pressed={image.url === imageSrc}
								onclick={() => (manualImage = image.url)}
							>
								<img
									src={image.sizes?.thumbnail ?? image.url}
									alt=""
									width="240"
									height="240"
									loading="lazy"
									decoding="async"
									class="h-full w-full object-cover"
								/>
							</button>
						{/each}
					</div>
				{/if}
			</div>
		</div>

		<div class="order-2 min-w-0 lg:w-5/12 lg:pt-2">
			<h1 class="text-h2 font-semibold text-ink-strong sm:text-h1">{product.name}</h1>
			<div class="mt-2 flex items-baseline gap-3">
				<Price {current} {original} class="text-h3 text-ink-strong" />
			</div>
			{#if reviews && reviews.count > 0}
				<div class="mt-2 flex items-center gap-2">
					<Stars rating={reviews.average} />
					<span class="text-tiny text-ink-weak">
						{reviews.average.toFixed(1)} · {reviews.count} reseñas
					</span>
				</div>
			{/if}
			{#if shortDescription}
				<p class="mt-3 max-w-prose text-small text-ink-weak">{shortDescription}</p>
			{/if}
			<p class="mt-2 text-small {available ? 'text-ink-success' : 'text-ink-error'}">
				{available
					? stock <= 3
						? `Últimas ${stock} unidades`
						: 'Disponible'
					: 'Agotado por ahora'}
			</p>

			{#if colors.length > 0}
				<fieldset class="mt-8">
					<legend class="text-small text-ink-strong">
						Color: <span class="font-semibold">{selectedVariant?.color}</span>
					</legend>
					<div class="mt-3 flex flex-wrap gap-2">
						{#each colors as color (color)}
							<button
								type="button"
								class="inline-flex min-h-12 items-center gap-2 rounded-lg border px-3 text-small transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus focus-visible:ring-offset-2 {selectedVariant?.color ===
								color
									? 'border-line-focus bg-surface-raised font-semibold text-ink-strong'
									: 'border-line-strong bg-surface-base text-ink-weak hover:bg-fill-hover'}"
								aria-pressed={selectedVariant?.color === color}
								onclick={() => pickColor(color)}
							>
								<span
									class="h-4 w-4 rounded-full border border-line-weak"
									style={`background:${variants.find((variant) => variant.color === color)?.hex ?? 'transparent'}`}
								></span>
								{color}
							</button>
						{/each}
					</div>
				</fieldset>
			{/if}

			{#if sizes.length > 0}
				{@const soldOutSizes = sizes.filter(
					(size) => (variantForSize(size)?.stockAvailable ?? 0) === 0
				)}
				<fieldset class="mt-6">
					<legend class="text-small text-ink-strong">
						Talla: <span class="font-semibold">{selectedVariant?.size}</span>
					</legend>
					<div
						class="mt-3 inline-flex max-w-full flex-wrap rounded-lg border border-line-weak bg-fill-weak"
					>
						{#each sizes as size (size)}
							{@const option = variantForSize(size)}
							{@const optionStock = option?.stockAvailable ?? 0}
							<button
								type="button"
								class="inline-flex min-h-12 min-w-12 items-center justify-center rounded-lg border px-4 text-small transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus focus-visible:ring-offset-2 {selectedVariant?.size ===
								size
									? 'border-line-focus bg-surface-raised font-semibold text-ink-strong'
									: 'border-transparent text-ink-weak hover:bg-fill-hover'} {optionStock === 0
									? 'line-through'
									: ''}"
								aria-pressed={selectedVariant?.size === size}
								aria-label={optionStock === 0 ? `Talla ${size}, agotada` : `Talla ${size}`}
								onclick={() => pickSize(size)}
							>
								{size}
							</button>
						{/each}
					</div>
					{#if soldOutSizes.length > 0}
						<p class="mt-2 text-tiny text-ink-weak">Las tallas tachadas están agotadas.</p>
					{/if}
				</fieldset>
			{/if}

			{#if available}
				<div class="mt-8">
					<p class="text-small text-ink-strong">Cantidad</p>
					<div class="mt-3">
						<QuantityStepper
							value={quantity}
							max={Math.max(1, stock)}
							onchange={(next) => (quantity = next)}
						/>
					</div>
				</div>
			{/if}

			<div class="mt-8">
				{#if !available}
					<Alert
						tone="warning"
						title="Esta opción está agotada"
						message="Elige otra talla o color. Si necesitas ayuda, escríbenos por WhatsApp."
					/>
				{/if}
				<div
					class="flex flex-col gap-3 sm:flex-row lg:flex-col xl:flex-row {!available ? 'mt-4' : ''}"
				>
					{#if available}
						<Button onclick={addToCart} class="w-full sm:w-auto lg:w-full xl:w-auto">
							Agregar al carrito
						</Button>
					{/if}
					<Button
						href={whatsapp}
						variant={available ? 'secondary' : 'primary'}
						class="w-full sm:w-auto lg:w-full xl:w-auto"
						onclick={() => trackEvent('Contact WhatsApp')}
					>
						Consultar por WhatsApp
					</Button>
				</div>
				{#if added}
					<div class="mt-4">
						<Alert tone="success" message="Agregamos la pieza a tu carrito." />
						<a
							class="mt-2 inline-block text-small font-semibold text-ink-brand underline underline-offset-4 hover:no-underline"
							href="/carrito"
						>
							Ver carrito
						</a>
					</div>
				{/if}
			</div>

			<ul class="mt-8 space-y-3 text-small text-ink-weak">
				<li class="flex items-center gap-3">
					<svg
						aria-hidden="true"
						class="h-6 w-6 shrink-0"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="M14 18V6a1 1 0 0 0-1-1H3a1 1 0 0 0-1 1v11a1 1 0 0 0 1 1h1" />
						<path d="M14 9h4l3 3v5a1 1 0 0 1-1 1h-1" />
						<circle cx="7" cy="18" r="2" />
						<circle cx="17" cy="18" r="2" />
					</svg>
					Envío a todo el Perú
				</li>
				<li class="flex items-center gap-3">
					<svg
						aria-hidden="true"
						class="h-6 w-6 shrink-0"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<rect x="3" y="11" width="18" height="11" rx="2" />
						<path d="M7 11V7a5 5 0 0 1 10 0v4" />
					</svg>
					Pagos seguros con Culqi
				</li>
				<li class="flex items-center gap-3">
					<svg
						aria-hidden="true"
						class="h-6 w-6 shrink-0"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z" />
					</svg>
					Atención por WhatsApp de lunes a sábado
				</li>
			</ul>
		</div>
	</div>

	{#if data.related.length > 0}
		<section class="mt-16 border-t border-line-weak pt-8" aria-labelledby="combina-con">
			<h2 id="combina-con" class="text-h3 font-semibold">Combina con</h2>
			<div class="mt-4 grid grid-cols-2 gap-4 sm:gap-6 md:grid-cols-4">
				{#each data.related as relatedProduct (relatedProduct.id)}
					<ProductCard product={relatedProduct} />
				{/each}
			</div>
		</section>
	{/if}

	<section class="mt-16 border-t border-line-weak pt-8" aria-labelledby="resenas">
		<div class="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
			<div>
				<p class="text-eyebrow uppercase text-ink-weak">Opiniones</p>
				<h2 id="resenas" class="mt-2 text-h3 font-semibold">Reseñas</h2>
			</div>
			{#if reviews && reviews.count > 0}
				<div class="flex items-center gap-2">
					<Stars rating={reviews.average} />
					<span class="text-small text-ink-weak">
						{reviews.average.toFixed(1)} · {reviews.count}
						{reviews.count === 1 ? 'reseña' : 'reseñas'}
					</span>
				</div>
			{/if}
		</div>

		{#if reviews && reviews.items.length > 0}
			<ul class="mt-6 grid gap-4 md:grid-cols-2">
				{#each reviews.items as review (review.id)}
					<ReviewCard {review} />
				{/each}
			</ul>
		{:else}
			<p class="mt-4 max-w-prose text-small text-ink-weak">
				Aún no hay reseñas de este producto. Si ya lo compraste, cuéntanos tu experiencia por
				<a
					class="font-semibold text-ink-strong underline underline-offset-4 hover:no-underline"
					href="https://wa.me/51970866290"
					target="_blank"
					rel="noopener"
				>
					WhatsApp
				</a>. Estamos incorporando las opiniones de nuestras clientas.
			</p>
		{/if}
	</section>

	{#if storeReviews.count > 0}
		<section class="mt-12 border-t border-line-weak pt-8" aria-labelledby="opiniones-tienda">
			<div class="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
				<div>
					<p class="text-eyebrow uppercase text-ink-weak">Opiniones de la tienda</p>
					<h2 id="opiniones-tienda" class="mt-2 text-h3 font-semibold">
						Lo que dicen nuestras clientas
					</h2>
				</div>
				<div class="flex items-center gap-2">
					<Stars rating={storeReviews.average} />
					<span class="text-small text-ink-weak">
						{storeReviews.average.toFixed(1)} · {storeReviews.count}
						{storeReviews.count === 1 ? 'reseña' : 'reseñas'}
					</span>
				</div>
			</div>
			<ul class="mt-6 grid gap-4 md:grid-cols-2 lg:grid-cols-3">
				{#each storeReviews.items.slice(0, 6) as review (review.id)}
					<ReviewCard {review} />
				{/each}
			</ul>
		</section>
	{/if}

	<section class="mt-12" aria-labelledby="informacion-producto">
		<h2 id="informacion-producto" class="text-h3 font-semibold">Información del producto</h2>

		<div class="mt-4 border-t border-line-weak">
			<details class="group border-b border-line-weak py-4">
				<summary
					class="flex cursor-pointer list-none items-center justify-between gap-4 text-small font-semibold text-ink-strong [&::-webkit-details-marker]:hidden"
				>
					Detalles
					<svg
						aria-hidden="true"
						class="h-5 w-5 shrink-0 transition group-open:rotate-180"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="m6 9 6 6 6-6" />
					</svg>
				</summary>
				<div class="prose mt-3 max-w-prose text-ink-weak">
					<!-- eslint-disable-next-line svelte/no-at-html-tags -->
					{@html product.description}
				</div>
			</details>

			<details class="group border-b border-line-weak py-4">
				<summary
					class="flex cursor-pointer list-none items-center justify-between gap-4 text-small font-semibold text-ink-strong [&::-webkit-details-marker]:hidden"
				>
					Talla y ajuste
					<svg
						aria-hidden="true"
						class="h-5 w-5 shrink-0 transition group-open:rotate-180"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="m6 9 6 6 6-6" />
					</svg>
				</summary>
				<p class="mt-3 max-w-prose text-small text-ink-weak">
					{productSizeAndFit(product, selectedVariant)}
				</p>
			</details>

			<details class="group border-b border-line-weak py-4">
				<summary
					class="flex cursor-pointer list-none items-center justify-between gap-4 text-small font-semibold text-ink-strong [&::-webkit-details-marker]:hidden"
				>
					Material
					<svg
						aria-hidden="true"
						class="h-5 w-5 shrink-0 transition group-open:rotate-180"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="m6 9 6 6 6-6" />
					</svg>
				</summary>
				<p class="mt-3 max-w-prose text-small text-ink-weak">{productMaterial(product)}</p>
			</details>

			<details class="group border-b border-line-weak py-4">
				<summary
					class="flex cursor-pointer list-none items-center justify-between gap-4 text-small font-semibold text-ink-strong [&::-webkit-details-marker]:hidden"
				>
					Cuidados
					<svg
						aria-hidden="true"
						class="h-5 w-5 shrink-0 transition group-open:rotate-180"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="m6 9 6 6 6-6" />
					</svg>
				</summary>
				<p class="mt-3 max-w-prose text-small text-ink-weak">{productCare(product)}</p>
			</details>

			<details class="group border-b border-line-weak py-4">
				<summary
					class="flex cursor-pointer list-none items-center justify-between gap-4 text-small font-semibold text-ink-strong [&::-webkit-details-marker]:hidden"
				>
					Envío
					<svg
						aria-hidden="true"
						class="h-5 w-5 shrink-0 transition group-open:rotate-180"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="m6 9 6 6 6-6" />
					</svg>
				</summary>
				<p class="mt-3 max-w-prose text-small text-ink-weak">{productDelivery(product)}</p>
			</details>
		</div>
	</section>
</main>

{#if videoOpen && product.youtubeVideoId}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-surface-inverse/90 p-4"
		role="dialog"
		aria-modal="true"
		aria-label="Video del producto"
		tabindex="-1"
		onclick={(event) => {
			if (event.target === event.currentTarget) {
				closeVideo();
			}
		}}
		onkeydown={(event) => {
			if (event.key === 'Escape') {
				closeVideo();
			}
		}}
	>
		<div class="w-full max-w-4xl overflow-hidden rounded-lg bg-surface-base">
			<div class="flex items-center justify-between border-b border-line-weak px-4 py-3">
				<p class="text-small font-semibold">Video del producto</p>
				<button
					type="button"
					class="flex min-h-12 min-w-12 items-center justify-center rounded-lg text-ink-weak transition hover:bg-fill-hover hover:text-ink-strong focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus focus-visible:ring-offset-2"
					aria-label="Cerrar video"
					onclick={closeVideo}
					bind:this={closeVideoButton}
				>
					<svg
						aria-hidden="true"
						class="h-5 w-5"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="M18 6 6 18M6 6l12 12" />
					</svg>
				</button>
			</div>
			<div class="aspect-video bg-black">
				<iframe
					class="h-full w-full"
					src={`https://www.youtube.com/embed/${product.youtubeVideoId}?autoplay=1&rel=0`}
					title={`Video de ${product.name}`}
					allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
					allowfullscreen
				></iframe>
			</div>
		</div>
	</div>
{/if}
