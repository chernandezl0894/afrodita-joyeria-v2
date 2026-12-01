<script lang="ts">
	import type { Snippet } from 'svelte';

	let { title, message, action }: { title: string; message: string; action?: Snippet } = $props();
</script>

<div class="rounded-card border border-line-weak bg-surface-raised p-10 text-center">
	<h2 class="text-h3 font-semibold text-ink-strong">{title}</h2>
	<p class="mx-auto mt-2 max-w-md text-small text-ink-weak">{message}</p>
	{#if action}<div class="mt-6 flex justify-center">{@render action()}</div>{/if}
</div>
