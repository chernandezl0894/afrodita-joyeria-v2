<script lang="ts">
	import ReviewCard from './ReviewCard.svelte';
	import type { ProductReview } from '$lib/types';

	let { reviews, paused = false }: { reviews: ProductReview[]; paused?: boolean } = $props();
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<div
	id="resenas-marquesina"
	class="reviews-marquee rounded-lg {paused ? 'is-paused' : ''}"
	role="region"
	aria-roledescription="carrusel"
	aria-label="Reseñas de clientas"
	tabindex="0"
>
	<div class="reviews-viewport">
		<div class="reviews-track">
			<ul class="reviews-group">
				{#each reviews as review (review.id)}
					<ReviewCard {review} class="w-[19rem] shrink-0 sm:w-[21rem]" />
				{/each}
			</ul>
			<ul class="reviews-group" aria-hidden="true">
				{#each reviews as review (review.id)}
					<ReviewCard {review} class="w-[19rem] shrink-0 sm:w-[21rem]" />
				{/each}
			</ul>
		</div>
	</div>
</div>

<style>
	.reviews-marquee {
		position: relative;
		outline-offset: 4px;
	}

	.reviews-viewport {
		overflow: hidden;
		border-radius: 0.5rem;
		-webkit-mask-image: linear-gradient(
			to right,
			transparent,
			#000 3rem,
			#000 calc(100% - 3rem),
			transparent
		);
		mask-image: linear-gradient(
			to right,
			transparent,
			#000 3rem,
			#000 calc(100% - 3rem),
			transparent
		);
	}

	.reviews-track {
		display: flex;
		width: max-content;
		animation: reviews-marquee 64s linear infinite;
		will-change: transform;
	}

	.reviews-group {
		display: flex;
		gap: 1rem;
		padding-right: 1rem;
	}

	.reviews-marquee:hover .reviews-track,
	.reviews-marquee:focus-within .reviews-track,
	.reviews-marquee.is-paused .reviews-track {
		animation-play-state: paused;
	}

	@keyframes reviews-marquee {
		from {
			transform: translate3d(0, 0, 0);
		}
		to {
			transform: translate3d(-50%, 0, 0);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.reviews-marquee {
			overflow-x: auto;
		}

		.reviews-viewport {
			overflow: visible;
			-webkit-mask-image: none;
			mask-image: none;
		}

		.reviews-track {
			animation: none;
		}

		.reviews-group[aria-hidden='true'] {
			display: none;
		}
	}
</style>
