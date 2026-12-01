<script lang="ts">
	import { page } from '$app/state';
</script>

<svelte:head>
	<title>{page.status} | Afrodita Joyería</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<main class="mx-auto max-w-xl px-4 py-24 text-center">
	<p class="text-tiny uppercase tracking-[2px] text-ink-weak">Error {page.status}</p>
	<h1 class="mt-3 text-h2 font-semibold text-ink-strong">
		{page.status === 404 ? 'Página no encontrada' : 'Algo salió mal'}
	</h1>
	<p class="mt-4 text-small text-ink-weak">
		{page.error?.message ?? 'No pudimos mostrar esta página. Inténtalo de nuevo.'}
	</p>
	<a
		class="mt-8 inline-flex min-h-12 items-center justify-center rounded-lg bg-fill-brand px-6 text-small font-semibold text-ink-inverse-strong shadow-raised transition hover:brightness-95 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus focus-visible:ring-offset-2"
		href="/"
	>
		Volver al inicio
	</a>
</main>
