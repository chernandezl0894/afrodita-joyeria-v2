<script lang="ts">
	import { formatDateTime } from '$lib/date';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const report = $derived(data.report);
</script>

<svelte:head>
	<title>Sync | Afrodita Admin</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<h1 class="text-2xl font-semibold">Sincronización</h1>
<p class="mt-1 text-sm text-neutral-500">
	Estado incremental del catálogo desde la tienda principal (cada 15 minutos).
</p>

{#if !report}
	<p class="mt-4 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">
		No pudimos cargar el estado del sync.
	</p>
{:else}
	<section class="mt-6">
		<h2 class="text-lg font-semibold">Recursos</h2>
		<div class="mt-3 overflow-x-auto rounded-2xl border border-neutral-200 bg-white">
			<table class="min-w-full text-sm">
				<thead class="bg-neutral-50 text-left text-xs uppercase tracking-wide text-neutral-500">
					<tr>
						<th class="px-4 py-3">Recurso</th>
						<th class="px-4 py-3">Estado</th>
						<th class="px-4 py-3">Último éxito</th>
						<th class="px-4 py-3">Ítems</th>
						<th class="px-4 py-3">Error</th>
					</tr>
				</thead>
				<tbody>
					{#each report.states as state (state.resource)}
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
							<td class="px-4 py-3 text-neutral-600">
								{formatDateTime(state.lastSuccessAt)}
							</td>
							<td class="px-4 py-3">{state.items}</td>
							<td class="px-4 py-3 text-xs text-red-600">{state.lastError ?? ''}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</section>

	<section class="mt-8">
		<h2 class="text-lg font-semibold">Ejecuciones recientes</h2>
		<div class="mt-3 overflow-x-auto rounded-2xl border border-neutral-200 bg-white">
			<table class="min-w-full text-sm">
				<thead class="bg-neutral-50 text-left text-xs uppercase tracking-wide text-neutral-500">
					<tr>
						<th class="px-4 py-3">Recurso</th>
						<th class="px-4 py-3">Estado</th>
						<th class="px-4 py-3">Inicio</th>
						<th class="px-4 py-3">Fin</th>
						<th class="px-4 py-3">Ítems</th>
					</tr>
				</thead>
				<tbody>
					{#each report.runs as run, index (run.startedAt + run.resource + index)}
						<tr class="border-t border-neutral-100">
							<td class="px-4 py-3 font-medium">{run.resource}</td>
							<td class="px-4 py-3">{run.status}</td>
							<td class="px-4 py-3 text-neutral-600">{formatDateTime(run.startedAt)}</td>
							<td class="px-4 py-3 text-neutral-600">{formatDateTime(run.finishedAt)}</td>
							<td class="px-4 py-3">{run.items}</td>
						</tr>
					{:else}
						<tr>
							<td class="px-4 py-6 text-center text-neutral-500" colspan="5">
								Sin ejecuciones registradas.
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</section>
{/if}
