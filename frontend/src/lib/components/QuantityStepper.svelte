<script lang="ts">
	let {
		value,
		min = 1,
		max = 99,
		onchange
	}: { value: number; min?: number; max?: number; onchange: (value: number) => void } = $props();

	function set(next: number) {
		onchange(Math.max(min, Math.min(max, next)));
	}
</script>

<div class="inline-flex items-center rounded-lg border border-line-strong bg-surface-base">
	<button
		type="button"
		class="flex h-12 w-12 items-center justify-center text-h4 text-ink-strong transition hover:bg-fill-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus"
		aria-label="Disminuir cantidad"
		onclick={() => set(value - 1)}
	>
		−
	</button>
	<span class="min-w-10 text-center text-small font-semibold">{value}</span>
	<button
		type="button"
		class="flex h-12 w-12 items-center justify-center text-h4 text-ink-strong transition hover:bg-fill-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus"
		aria-label="Aumentar cantidad"
		onclick={() => set(value + 1)}
	>
		+
	</button>
</div>
