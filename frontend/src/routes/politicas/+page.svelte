<script lang="ts">
	import { policyList } from '$lib/content/policies';
	import { siteUrl } from '$lib/site';

	const canonical = `${siteUrl()}/politicas`;
	const ogImage = `${siteUrl()}/og-default.jpg`;
</script>

<svelte:head>
	<title>Políticas | Afrodita Joyería</title>
	<meta
		name="description"
		content="Políticas de privacidad, términos, devoluciones y envíos de Afrodita Joyería."
	/>
	<link rel="canonical" href={canonical} />
	<meta property="og:type" content="website" />
	<meta property="og:title" content="Políticas | Afrodita Joyería" />
	<meta property="og:url" content={canonical} />
	<meta property="og:image" content={ogImage} />
	<meta property="og:image:alt" content="Afrodita Joyería" />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:image" content={ogImage} />
</svelte:head>

<main class="page-container py-10 sm:py-14">
	<nav class="mb-6 text-tiny text-ink-weak" aria-label="Migas de pan">
		<a class="underline-offset-4 hover:text-ink-strong hover:underline" href="/">Inicio</a>
		<span aria-hidden="true"> / </span>
		<span class="text-ink-strong" aria-current="page">Políticas</span>
	</nav>

	<h1 class="text-h1 font-semibold text-ink-strong">Políticas</h1>
	<p class="mt-3 max-w-2xl text-small text-ink-weak">
		Consulta cómo tratamos tus datos, las condiciones de compra, los envíos y las devoluciones.
	</p>

	<ul class="mt-8 grid gap-4 sm:grid-cols-2">
		{#each policyList as policy (policy.slug)}
			<li>
				<a
					class="block rounded-lg border border-line-weak bg-surface-raised p-6 transition hover:border-line-strong"
					href={`/politicas/${policy.slug}`}
				>
					<h2 class="text-h3 font-semibold text-ink-strong">{policy.title}</h2>
					<p class="mt-2 text-small text-ink-weak">{policy.description}</p>
				</a>
			</li>
		{/each}
	</ul>
</main>
