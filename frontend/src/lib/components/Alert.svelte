<script lang="ts">
	let {
		tone = 'error',
		title,
		message
	}: {
		tone?: 'error' | 'warning' | 'success' | 'information';
		title?: string;
		message: string;
	} = $props();

	const tones = {
		error: 'border-line-error-strong/30 bg-fill-error-weak',
		warning: 'border-line-warning-strong/30 bg-fill-warning-weak',
		success: 'border-line-success-strong/30 bg-fill-success-weak',
		information: 'border-line-information-strong/30 bg-fill-information-weak'
	};
</script>

<div class="rounded-lg border p-4 {tones[tone]}" role="alert">
	{#if title}<p class="text-small font-semibold text-ink-strong">{title}</p>{/if}
	<p class="text-small text-ink-weak">{message}</p>
</div>
