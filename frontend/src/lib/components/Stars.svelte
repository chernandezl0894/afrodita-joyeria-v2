<script lang="ts">
	let { rating, class: className = '' }: { rating: number; class?: string } = $props();

	const stars = [1, 2, 3, 4, 5];
	const rounded = $derived(Math.round(rating));
</script>

<span
	class="inline-flex items-center gap-0.5 {className}"
	role="img"
	aria-label={`${rating.toFixed(1)} de 5 estrellas`}
>
	{#each stars as star (star)}
		<svg
			class="h-4 w-4 {star <= rounded ? 'text-fill-yellow' : 'text-line-weak'}"
			viewBox="0 0 24 24"
			fill="currentColor"
			aria-hidden="true"
		>
			<path
				d="M12 2.5l2.9 5.88 6.49.94-4.7 4.58 1.11 6.46L12 17.31l-5.8 3.05 1.1-6.46-4.69-4.58 6.49-.94L12 2.5z"
			/>
		</svg>
	{/each}
</span>
