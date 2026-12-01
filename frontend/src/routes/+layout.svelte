<script lang="ts">
	import '../app.css';
	import { page } from '$app/state';
	import favicon from '$lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';

	let { children, data }: LayoutProps = $props();

	const isAdmin = $derived(page.url.pathname.startsWith('/admin'));
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{#if isAdmin}
	{@render children()}
{:else}
	<div class="flex min-h-screen flex-col bg-white text-neutral-900">
		<header class="border-b border-neutral-200">
			<div class="mx-auto flex max-w-6xl items-center justify-between px-4 py-4">
				<a href="/" class="text-lg font-semibold tracking-tight">Afrodita Joyería</a>
				<nav class="hidden items-center gap-5 text-sm text-neutral-600 md:flex">
					{#each data.categories as category (category.id)}
						<a class="hover:text-neutral-900" href={`/categoria/${category.slug}`}>{category.name}</a>
					{/each}
				</nav>
			</div>
		</header>

		<div class="flex-1">{@render children()}</div>

		<footer class="mt-16 border-t border-neutral-200 py-8 text-center text-xs text-neutral-500">
			<p>© {new Date().getFullYear()} Afrodita Joyería · Joyería fina en Perú</p>
		</footer>
	</div>
{/if}
