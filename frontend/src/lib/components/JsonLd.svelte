<script lang="ts">
	let { data }: { data: unknown } = $props();

	const json = $derived(JSON.stringify(data).replace(/</g, '\\u003c'));
</script>

<!-- JSON-LD vive en el body: dentro de <svelte:head> la hidratación de Svelte elimina el CSS inyectado. -->
<!-- eslint-disable-next-line svelte/no-at-html-tags -->
{@html `<script type="application/ld+json">${json}</script>`}
