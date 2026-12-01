<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		label,
		forId,
		hint,
		error,
		required = false,
		optional = false,
		children
	}: {
		label: string;
		forId: string;
		hint?: string;
		error?: string;
		required?: boolean;
		optional?: boolean;
		children: Snippet;
	} = $props();
</script>

<div class="flex flex-col gap-1">
	<label for={forId} class="text-small text-ink-strong">
		{label}
		{#if required}<span class="text-ink-weak"> *</span>{/if}
		{#if optional}<span class="text-ink-weak"> (opcional)</span>{/if}
	</label>
	{#if hint}<p class="text-tiny text-ink-weak">{hint}</p>{/if}
	{#if error}<p class="text-tiny text-ink-error">{error}</p>{/if}
	{@render children()}
</div>
