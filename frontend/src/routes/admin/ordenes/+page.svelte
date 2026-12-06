<script lang="ts">
	import { formatDateTime } from '$lib/date';
	import { formatPrice } from '$lib/format';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
</script>

<svelte:head>
	<title>Órdenes | Afrodita Admin</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<h1 class="text-2xl font-semibold">Órdenes</h1>
<p class="mt-1 text-sm text-neutral-500">
	Órdenes creadas desde la nueva tienda. Las órdenes con estado <code>sync_failed</code> se reintentan
	automáticamente cada hora, o manualmente desde esta pantalla.
</p>

<div class="mt-4 flex flex-wrap gap-3 text-sm">
	<a
		href="/admin/ordenes"
		class="rounded-full border px-3 py-1"
		class:border-neutral-900={!data.status}
		class:bg-neutral-900={!data.status}
		class:text-white={!data.status}
	>
		Todas
	</a>
	<a
		href="/admin/ordenes?status=sync_failed"
		class="rounded-full border px-3 py-1"
		class:border-neutral-900={data.status === 'sync_failed'}
		class:bg-neutral-900={data.status === 'sync_failed'}
		class:text-white={data.status === 'sync_failed'}
	>
		Solo sync fallido
	</a>
</div>

{#if form?.message}
	<p
		class="mt-4 rounded-xl border px-4 py-3 text-sm"
		class:border-red-200={!form.success}
		class:bg-red-50={!form.success}
		class:text-red-700={!form.success}
		class:border-emerald-200={form.success}
		class:bg-emerald-50={form.success}
		class:text-emerald-700={form.success}
	>
		{form.message}
	</p>
{/if}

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
				<th class="px-4 py-3">Acción</th>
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
					<td class="px-4 py-3">
						{#if order.status === 'sync_failed'}
							<form method="POST" action="?/retry">
								<input type="hidden" name="orderId" value={order.id} />
								<button
									type="submit"
									class="rounded-lg border border-neutral-300 px-2 py-1 text-xs hover:bg-neutral-50"
								>
									Reintentar sync
								</button>
							</form>
						{:else}
							<span class="text-neutral-400">—</span>
						{/if}
					</td>
				</tr>
			{:else}
				<tr>
					<td class="px-4 py-10 text-center text-neutral-500" colspan="7">
						No hay órdenes para este filtro.
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>
