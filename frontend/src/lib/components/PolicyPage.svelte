<script lang="ts">
	import type { Snippet } from 'svelte';
	import { siteUrl } from '$lib/site';

	let {
		slug,
		title,
		description,
		updated,
		children
	}: {
		slug: string;
		title: string;
		description: string;
		updated: string;
		children: Snippet;
	} = $props();

	const canonical = $derived(`${siteUrl()}/politicas/${slug}`);
	const ogImage = `${siteUrl()}/og-default.jpg`;
</script>

<svelte:head>
	<title>{title} | Afrodita Joyería</title>
	<meta name="description" content={description} />
	<link rel="canonical" href={canonical} />
	<meta property="og:type" content="article" />
	<meta property="og:title" content={`${title} | Afrodita Joyería`} />
	<meta property="og:description" content={description} />
	<meta property="og:url" content={canonical} />
	<meta property="og:image" content={ogImage} />
	<meta property="og:image:alt" content={`${title} de Afrodita Joyería`} />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content={`${title} | Afrodita Joyería`} />
	<meta name="twitter:description" content={description} />
	<meta name="twitter:image" content={ogImage} />
</svelte:head>

<main class="page-container py-10 sm:py-14">
	<nav class="mb-6 text-tiny text-ink-weak" aria-label="Migas de pan">
		<a class="underline-offset-4 hover:text-ink-strong hover:underline" href="/">Inicio</a>
		<span aria-hidden="true"> / </span>
		<a class="underline-offset-4 hover:text-ink-strong hover:underline" href="/politicas">
			Políticas
		</a>
		<span aria-hidden="true"> / </span>
		<span class="text-ink-strong" aria-current="page">{title}</span>
	</nav>

	<article class="max-w-3xl">
		<h1 class="text-h1 font-semibold text-ink-strong">{title}</h1>
		<p class="mt-3 text-small text-ink-weak">Última actualización: {updated}</p>
		<div class="prose mt-8 max-w-none">
			{@render children()}
		</div>
	</article>
</main>
