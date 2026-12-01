<script lang="ts">
	import Stars from './Stars.svelte';
	import { reviewDate } from '$lib/product-info';
	import type { ProductReview } from '$lib/types';

	let { review }: { review: ProductReview } = $props();
</script>

<li class="flex h-full flex-col rounded-lg border border-line-weak p-4">
	<div class="flex items-start justify-between gap-3">
		<div>
			<p class="text-small font-semibold">{review.reviewerName}</p>
			<Stars rating={review.rating} class="mt-1" />
		</div>
		{#if reviewDate(review.submittedAt)}
			<time class="text-tiny text-ink-weak" datetime={review.submittedAt ?? undefined}>
				{reviewDate(review.submittedAt)}
			</time>
		{/if}
	</div>
	{#if review.comment}
		<p class="mt-3 flex-1 text-small text-ink-weak">{review.comment}</p>
	{/if}
	{#if review.isVerifiedPurchase}
		<p class="mt-2 text-tiny text-ink-success">Compra verificada</p>
	{/if}
</li>
