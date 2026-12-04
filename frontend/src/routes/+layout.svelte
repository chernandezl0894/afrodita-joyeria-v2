<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { initAnalytics } from '$lib/analytics';
	import { cart } from '$lib/cart.svelte';
	import type { LayoutProps } from './$types';

	let { children, data }: LayoutProps = $props();

	const isAdmin = $derived(page.url.pathname.startsWith('/admin'));

	onMount(() => {
		cart.init();
		if (!isAdmin) {
			initAnalytics();
		}
	});
</script>

<svelte:head>
	<link rel="icon" href="/favicon.svg" />
	<link rel="apple-touch-icon" href="/favicon-96x96.png" />
	<link rel="preconnect" href="https://ec-shop.store" />
	<link rel="dns-prefetch" href="https://ec-shop.store" />
	<meta property="og:site_name" content="Afrodita Joyería" />
	<meta property="og:locale" content="es_PE" />
	<meta name="theme-color" content="#12131A" />
</svelte:head>

{#if isAdmin}
	{@render children()}
{:else}
	<a
		class="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded-lg focus:bg-surface-inverse focus:px-4 focus:py-3 focus:text-small focus:text-ink-inverse-strong"
		href="#contenido"
	>
		Saltar al contenido
	</a>

	<div class="flex min-h-screen flex-col bg-surface-base text-ink-strong">
		<header class="sticky top-0 z-40 border-b border-line-weak bg-surface-base">
			<div class="page-container flex h-16 items-center gap-6 sm:h-[72px]">
				<a class="flex items-center" href="/" aria-label="Afrodita Joyería, ir al inicio">
					<img
						src="/afrodita-logo.png"
						alt="Afrodita Joyería"
						width="437"
						height="65"
						class="h-8 w-auto sm:h-9"
					/>
				</a>

				<nav class="hidden h-full items-center gap-6 xl:flex" aria-label="Categorías">
					{#each data.categories as category (category.id)}
						<a
							class="flex h-full items-center whitespace-nowrap border-b-4 px-1 text-small transition hover:text-ink-strong {page
								.url.pathname === `/categoria/${category.slug}`
								? 'border-line-focus font-semibold text-ink-strong'
								: 'border-transparent text-ink-weak'}"
							href={`/categoria/${category.slug}`}
							aria-current={page.url.pathname === `/categoria/${category.slug}`
								? 'page'
								: undefined}
						>
							{category.name}
						</a>
					{/each}
				</nav>

				<a
					class="relative ml-auto inline-flex min-h-12 items-center gap-2 rounded-lg px-3 text-small font-semibold text-ink-strong transition hover:bg-fill-hover"
					href="/carrito"
					aria-label={cart.count > 0 ? `Carrito, ${cart.count} artículos` : 'Carrito'}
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
						<path d="M6 2 3 6v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6l-3-4Z" />
						<path d="M3 6h18" />
						<path d="M16 10a4 4 0 0 1-8 0" />
					</svg>
					<span class="hidden sm:inline">Carrito</span>
					{#if cart.ready && cart.count > 0}
						<span
							class="absolute -right-1 -top-1 inline-flex h-6 min-w-6 items-center justify-center rounded-full bg-fill-brand px-1 text-tiny font-semibold text-ink-inverse-strong"
						>
							{cart.count}
						</span>
					{/if}
				</a>
			</div>

			{#if data.categories.length > 0}
				<div class="border-t border-line-weak xl:hidden">
					<nav class="page-container flex gap-5 overflow-x-auto" aria-label="Categorías">
						{#each data.categories as category (category.id)}
							<a
								class="inline-flex min-h-12 shrink-0 items-center whitespace-nowrap border-b-2 text-small {page
									.url.pathname === `/categoria/${category.slug}`
									? 'border-line-focus font-semibold text-ink-strong'
									: 'border-transparent text-ink-weak'}"
								href={`/categoria/${category.slug}`}
								aria-current={page.url.pathname === `/categoria/${category.slug}`
									? 'page'
									: undefined}
							>
								{category.name}
							</a>
						{/each}
					</nav>
				</div>
			{/if}
		</header>

		<div id="contenido" class="flex-1">{@render children()}</div>

		<footer class="border-t border-line-weak bg-surface-alternate">
			<div class="page-container grid gap-8 py-12 md:grid-cols-3">
				<div>
					<img
						src="/afrodita-logo.png"
						alt="Afrodita Joyería"
						width="437"
						height="65"
						class="h-7 w-auto"
					/>
					<p class="mt-3 max-w-sm text-small text-ink-weak">
						Afrodita Joyería: piezas finas en plata 925 y oro. Anillos de compromiso, aretes,
						collares y pulseras con envío a todo el Perú y pago seguro.
					</p>
				</div>
				<nav aria-label="Comprar">
					<h2 class="text-small font-semibold">Comprar</h2>
					<ul class="mt-3 space-y-2 text-small text-ink-weak">
						{#each data.categories.slice(0, 5) as category (category.id)}
							<li>
								<a
									class="underline-offset-4 hover:text-ink-strong hover:underline"
									href={`/categoria/${category.slug}`}
								>
									{category.name}
								</a>
							</li>
						{/each}
					</ul>
				</nav>
				<nav aria-label="Ayuda">
					<h2 class="text-small font-semibold">Ayuda</h2>
					<ul class="mt-3 space-y-2 text-small text-ink-weak">
						<li>
							<a
								class="underline-offset-4 hover:text-ink-strong hover:underline"
								href="https://wa.me/51970866290"
								target="_blank"
								rel="noopener"
							>
								Escríbenos por WhatsApp
							</a>
						</li>
						<li>
							<a
								class="underline-offset-4 hover:text-ink-strong hover:underline"
								href="/politicas/envios"
							>
								Política de envíos
							</a>
						</li>
						<li>
							<a
								class="underline-offset-4 hover:text-ink-strong hover:underline"
								href="/politicas/devoluciones"
							>
								Devoluciones
							</a>
						</li>
						<li>
							<a
								class="underline-offset-4 hover:text-ink-strong hover:underline"
								href="/politicas/privacidad"
							>
								Privacidad
							</a>
						</li>
						<li>
							<a
								class="underline-offset-4 hover:text-ink-strong hover:underline"
								href="/politicas/terminos-y-condiciones"
							>
								Términos y condiciones
							</a>
						</li>
						<li>
							<a
								class="underline-offset-4 hover:text-ink-strong hover:underline"
								href="/libro-de-reclamaciones"
							>
								Libro de reclamaciones
							</a>
						</li>
					</ul>
				</nav>
			</div>
			<div class="border-t border-line-weak">
				<p class="page-container py-6 text-tiny text-ink-weak">
					© {new Date().getFullYear()} Afrodita Joyería. Todos los derechos reservados.
				</p>
			</div>
		</footer>
	</div>
{/if}
