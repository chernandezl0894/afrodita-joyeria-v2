<script lang="ts">
	import { formatPrice } from '$lib/format';

	let {
		current,
		original,
		class: className = ''
	}: { current: number; original?: number; class?: string } = $props();
</script>

<span class="inline-flex items-baseline gap-2 {className}">
	<span class="font-semibold">{formatPrice(current)}</span>
	{#if original}
		<span class="text-tiny text-ink-weak line-through">{formatPrice(original)}</span>
	{/if}
</span>
