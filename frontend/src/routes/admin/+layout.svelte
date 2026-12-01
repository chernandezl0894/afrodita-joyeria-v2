<script lang="ts">
	import { page } from '$app/state';
	import type { LayoutProps } from './$types';

	let { children, data }: LayoutProps = $props();

	const isAuthPage = $derived(
		page.url.pathname.startsWith('/admin/login') ||
			page.url.pathname.startsWith('/admin/callback')
	);
</script>

{#if isAuthPage}
	{@render children()}
{:else}
	<div class="flex min-h-screen flex-col bg-neutral-50 text-neutral-900">
		<header class="border-b border-neutral-200 bg-white">
			<div class="mx-auto flex max-w-6xl items-center justify-between px-4 py-4">
				<div class="flex items-center gap-6">
					<a href="/admin" class="text-lg font-semibold">Afrodita Admin</a>
					<nav class="flex gap-4 text-sm text-neutral-600">
						<a class="hover:text-neutral-900" href="/admin">Dashboard</a>
						<a class="hover:text-neutral-900" href="/admin/inventario">Inventario</a>
						<a class="hover:text-neutral-900" href="/admin/ordenes">Órdenes</a>
						<a class="hover:text-neutral-900" href="/admin/sync">Sync</a>
					</nav>
				</div>
				<div class="flex items-center gap-4 text-sm text-neutral-500">
					<span>{data.email}</span>
					<a
						class="rounded-full border border-neutral-300 px-3 py-1 hover:border-neutral-500"
						href="/admin/logout"
					>
						Salir
					</a>
				</div>
			</div>
		</header>
		<main class="mx-auto w-full max-w-6xl flex-1 px-4 py-8">{@render children()}</main>
	</div>
{/if}
