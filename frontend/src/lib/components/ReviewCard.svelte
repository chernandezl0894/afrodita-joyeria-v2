<script lang="ts">
	import Stars from './Stars.svelte';
	import { reviewDate } from '$lib/product-info';
	import type { ProductReview } from '$lib/types';

	let { review, class: className = '' }: { review: ProductReview; class?: string } = $props();
</script>

<li class="flex h-full flex-col rounded-lg bg-surface-alternate p-5 {className}">
	<figure class="flex h-full flex-col">
		<div class="flex items-center justify-between gap-3">
			<Stars rating={review.rating} />
			{#if reviewDate(review.submittedAt)}
				<time class="text-tiny text-ink-weak" datetime={review.submittedAt ?? undefined}>
					{reviewDate(review.submittedAt)}
				</time>
			{/if}
		</div>
		{#if review.comment}
			<blockquote class="mt-3 flex-1 text-small text-ink-strong">{review.comment}</blockquote>
		{/if}
		<figcaption class="mt-auto flex flex-wrap items-center gap-x-3 gap-y-1 pt-4">
			<span class="text-tiny font-semibold text-ink-strong">{review.reviewerName}</span>
			{#if review.isVerifiedPurchase}
				<span class="inline-flex items-center gap-1 text-tiny text-ink-success">
					<svg
						aria-hidden="true"
						class="h-4 w-4"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
						stroke-linejoin="round"
					>
						<path d="m5 12 5 5L20 7" />
					</svg>
					Compra verificada
				</span>
			{/if}
		</figcaption>
	</figure>
</li>
