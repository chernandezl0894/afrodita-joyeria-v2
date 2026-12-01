<script lang="ts">
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>Admin | Afrodita Joyería</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<main class="mx-auto max-w-md px-4 py-24">
	<p class="text-xs uppercase tracking-[0.3em] text-neutral-500">Afrodita Joyería</p>
	<h1 class="mt-3 text-2xl font-semibold">Panel de administración</h1>
	<p class="mt-2 text-sm text-neutral-600">Accede con tu cuenta de administrador.</p>

	{#if data.configured}
		<a
			class="mt-8 inline-flex rounded-full bg-neutral-900 px-6 py-3 text-sm text-white hover:bg-neutral-700"
			href="/admin/login/start"
		>
			Iniciar sesión
		</a>
	{:else}
		<p class="mt-6 text-sm text-red-600">Cognito no está configurado en este entorno.</p>
	{/if}

	<a class="mt-8 block text-sm text-neutral-500 hover:text-neutral-900" href="/">← Volver a la tienda</a>
</main>
