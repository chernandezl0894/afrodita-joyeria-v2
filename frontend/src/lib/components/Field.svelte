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

<div class="flex scroll-mt-32 flex-col gap-1">
	<label for={forId} class="text-small text-ink-strong">
		{label}
		{#if required}<span class="text-ink-weak"> *</span>{/if}
		{#if optional}<span class="text-ink-weak"> (opcional)</span>{/if}
	</label>
	{#if hint}
		<p id={`${forId}-hint`} class="text-tiny text-ink-weak">{hint}</p>
	{/if}
	{#if error}
		<p id={`${forId}-error`} class="flex items-start gap-1.5 text-tiny text-ink-error">
			<svg
				aria-hidden="true"
				class="mt-0.5 h-4 w-4 shrink-0"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="1.75"
				stroke-linecap="round"
				stroke-linejoin="round"
			>
				<circle cx="12" cy="12" r="9" />
				<path d="M12 8v5" />
				<path d="M12 16h.01" />
			</svg>
			<span>{error}</span>
		</p>
	{/if}
	{@render children()}
</div>
