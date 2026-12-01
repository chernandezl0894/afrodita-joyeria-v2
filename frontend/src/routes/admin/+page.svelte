<script lang="ts">
	import { formatDateTime } from '$lib/date';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const dashboard = $derived(data.dashboard);
</script>

<svelte:head>
	<title>Dashboard | Afrodita Admin</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<h1 class="text-2xl font-semibold">Dashboard</h1>

{#if !dashboard}
	<p class="mt-4 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">
		No pudimos cargar el dashboard. Revisa la sesión o intenta de nuevo.
	</p>
{:else}
	<div class="mt-6 grid gap-4 sm:grid-cols-3">
		<div class="rounded-2xl border border-neutral-200 bg-white p-5">
			<p class="text-sm text-neutral-500">Productos</p>
			<p class="mt-2 text-3xl font-semibold">{dashboard.products}</p>
		</div>
		<div class="rounded-2xl border border-neutral-200 bg-white p-5">
			<p class="text-sm text-neutral-500">Variantes</p>
			<p class="mt-2 text-3xl font-semibold">{dashboard.variants}</p>
		</div>
		<div class="rounded-2xl border border-neutral-200 bg-white p-5">
			<p class="text-sm text-neutral-500">Órdenes</p>
			<p class="mt-2 text-3xl font-semibold">{dashboard.orders}</p>
		</div>
	</div>

	<section class="mt-8">
		<h2 class="text-lg font-semibold">Estado del sync</h2>
		<div class="mt-3 overflow-x-auto rounded-2xl border border-neutral-200 bg-white">
			<table class="min-w-full text-sm">
				<thead class="bg-neutral-50 text-left text-xs uppercase tracking-wide text-neutral-500">
					<tr>
						<th class="px-4 py-3">Recurso</th>
						<th class="px-4 py-3">Estado</th>
						<th class="px-4 py-3">Último run</th>
						<th class="px-4 py-3">Ítems</th>
					</tr>
				</thead>
				<tbody>
					{#each dashboard.sync as state (state.resource)}
						<tr class="border-t border-neutral-100">
							<td class="px-4 py-3 font-medium">{state.resource}</td>
							<td class="px-4 py-3">
								<span
									class="rounded-full px-2 py-0.5 text-xs {state.status === 'success'
										? 'bg-emerald-50 text-emerald-700'
										: 'bg-red-50 text-red-700'}"
								>
									{state.status}
								</span>
							</td>
							<td class="px-4 py-3 text-neutral-600">{formatDateTime(state.lastRunAt)}</td>
							<td class="px-4 py-3">{state.items}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</section>

	<section class="mt-8">
		<h2 class="text-lg font-semibold">Últimas ejecuciones</h2>
		<div class="mt-3 overflow-x-auto rounded-2xl border border-neutral-200 bg-white">
			<table class="min-w-full text-sm">
				<thead class="bg-neutral-50 text-left text-xs uppercase tracking-wide text-neutral-500">
					<tr>
						<th class="px-4 py-3">Recurso</th>
						<th class="px-4 py-3">Estado</th>
						<th class="px-4 py-3">Inicio</th>
						<th class="px-4 py-3">Ítems</th>
					</tr>
				</thead>
				<tbody>
					{#each dashboard.recentRuns as run, index (run.startedAt + run.resource + index)}
						<tr class="border-t border-neutral-100">
							<td class="px-4 py-3 font-medium">{run.resource}</td>
							<td class="px-4 py-3">{run.status}</td>
							<td class="px-4 py-3 text-neutral-600">{formatDateTime(run.startedAt)}</td>
							<td class="px-4 py-3">{run.items}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</section>
{/if}
