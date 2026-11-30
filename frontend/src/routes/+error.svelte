<script lang="ts">
	import { page } from '$app/state';
</script>

<svelte:head>
	<title>{page.status} | Afrodita Joyería</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<main class="mx-auto max-w-xl px-4 py-24 text-center">
	<p class="text-sm text-neutral-500">Error {page.status}</p>
	<h1 class="mt-2 text-3xl font-semibold">
		{page.status === 404 ? 'Página no encontrada' : 'Algo salió mal'}
	</h1>
	<p class="mt-4 text-neutral-600">{page.error?.message ?? 'Error inesperado'}</p>
	<a class="mt-8 inline-flex rounded-full bg-neutral-900 px-6 py-3 text-sm text-white" href="/">
		Volver al inicio
	</a>
</main>
