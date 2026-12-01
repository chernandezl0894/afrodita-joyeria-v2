<script lang="ts">
	import { page } from '$app/state';
	import Button from '$lib/components/Button.svelte';

	const description = $derived(
		page.status === 404
			? 'La página que buscas no existe o cambió de dirección.'
			: page.status >= 500
				? 'No pudimos cargar esta página. Inténtalo de nuevo en unos minutos.'
				: (page.error?.message ?? 'No pudimos mostrar esta página. Inténtalo de nuevo.')
	);
</script>

<svelte:head>
	<title>{page.status} | Afrodita Joyería</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<main class="page-container py-10 sm:py-14">
	<div class="mx-auto max-w-xl text-center">
		<span
			class="inline-flex rounded-full bg-fill-weak px-3 py-1 text-tiny font-semibold text-ink-weak"
		>
			Error {page.status}
		</span>
		<h1 class="mt-4 text-h1 font-semibold text-ink-strong">
			{page.status === 404 ? 'Página no encontrada' : 'Algo salió mal'}
		</h1>
		<p class="mt-4 text-small text-ink-weak">{description}</p>
		<div class="mt-8 flex justify-center">
			<Button href="/">Volver al inicio</Button>
		</div>
	</div>
</main>
