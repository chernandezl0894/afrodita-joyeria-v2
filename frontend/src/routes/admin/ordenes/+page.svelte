<script lang="ts">
	import { formatDateTime } from '$lib/date';
	import { formatPrice } from '$lib/format';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>Órdenes | Afrodita Admin</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<h1 class="text-2xl font-semibold">Órdenes</h1>
<p class="mt-1 text-sm text-neutral-500">
	Órdenes creadas desde la nueva tienda (requiere checkout).
</p>

<div class="mt-6 overflow-x-auto rounded-2xl border border-neutral-200 bg-white">
	<table class="min-w-full text-sm">
		<thead class="bg-neutral-50 text-left text-xs uppercase tracking-wide text-neutral-500">
			<tr>
				<th class="px-4 py-3">Orden</th>
				<th class="px-4 py-3">Cliente</th>
				<th class="px-4 py-3">Estado</th>
				<th class="px-4 py-3">Pago</th>
				<th class="px-4 py-3">Total</th>
				<th class="px-4 py-3">Fecha</th>
			</tr>
		</thead>
		<tbody>
			{#each data.rows as order (order.id)}
				<tr class="border-t border-neutral-100">
					<td class="px-4 py-3 font-mono text-xs">{order.id}</td>
					<td class="px-4 py-3">{order.customer}</td>
					<td class="px-4 py-3">{order.status}</td>
					<td class="px-4 py-3">{order.paymentStatus}</td>
					<td class="px-4 py-3">{formatPrice(order.grandTotal)}</td>
					<td class="px-4 py-3 text-neutral-600">{formatDateTime(order.placedAt)}</td>
				</tr>
			{:else}
				<tr>
					<td class="px-4 py-10 text-center text-neutral-500" colspan="6">
						Aún no hay órdenes. El checkout se implementa en la Fase 5.
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>
