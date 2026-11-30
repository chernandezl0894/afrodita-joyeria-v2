<script lang="ts">
	import { formatPrice } from '../lib/format';

	const ejemplo = formatPrice(24900);
</script>

<svelte:head>
	<title>Afrodita Joyería</title>
	<meta
		name="description"
		content="Afrodita Joyería: piezas de joyería fina en Perú. Catálogo sincronizado y envíos a todo el país."
	/>
</svelte:head>

<main
	class="mx-auto flex min-h-screen max-w-3xl flex-col items-center justify-center gap-4 p-8 text-center"
>
	<h1 class="text-4xl font-semibold tracking-tight text-neutral-900">Afrodita Joyería</h1>
	<p class="text-neutral-600">Nueva tienda serverless. Precio de ejemplo: {ejemplo}</p>
</main>
