<script lang="ts">
	import { formatPrice } from '$lib/format';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let query = $state('');
	const rows = $derived(
		data.rows.filter((row) => {
			const term = query.trim().toLowerCase();
			if (!term) {
				return true;
			}
			return (
				row.productName.toLowerCase().includes(term) ||
				row.sku.toLowerCase().includes(term)
			);
		})
	);
</script>

<svelte:head>
	<title>Inventario | Afrodita Admin</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="flex flex-wrap items-end justify-between gap-4">
	<div>
		<h1 class="text-2xl font-semibold">Inventario</h1>
		<p class="mt-1 text-sm text-neutral-500">Stock sincronizado desde la tienda principal.</p>
	</div>
	<input
		class="w-64 rounded-full border border-neutral-300 bg-white px-4 py-2 text-sm outline-none focus:border-neutral-500"
		placeholder="Buscar por producto o SKU"
		bind:value={query}
	/>
</div>

<div class="mt-6 overflow-x-auto rounded-2xl border border-neutral-200 bg-white">
	<table class="min-w-full text-sm">
		<thead class="bg-neutral-50 text-left text-xs uppercase tracking-wide text-neutral-500">
			<tr>
				<th class="px-4 py-3">Producto</th>
				<th class="px-4 py-3">SKU</th>
				<th class="px-4 py-3">Precio</th>
				<th class="px-4 py-3">Stock</th>
			</tr>
		</thead>
		<tbody>
			{#each rows as row (`${row.productId}-${row.variantId}`)}
				<tr class="border-t border-neutral-100">
					<td class="px-4 py-3">
						<a class="font-medium hover:underline" href={`/producto/${row.productSlug}`}>
							{row.productName}
						</a>
					</td>
					<td class="px-4 py-3 font-mono text-xs text-neutral-600">{row.sku}</td>
					<td class="px-4 py-3">{formatPrice(row.price)}</td>
					<td class="px-4 py-3">
						<span
							class="rounded-full px-2 py-0.5 text-xs {row.stockAvailable > 0
								? 'bg-emerald-50 text-emerald-700'
								: 'bg-red-50 text-red-700'}"
						>
							{row.stockAvailable}
						</span>
					</td>
				</tr>
			{:else}
				<tr>
					<td class="px-4 py-6 text-center text-neutral-500" colspan="4">
						Sin variantes para mostrar.
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>
