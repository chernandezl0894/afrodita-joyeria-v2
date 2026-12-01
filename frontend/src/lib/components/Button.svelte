<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		href,
		variant = 'primary',
		size = 'medium',
		type = 'button',
		full = false,
		disabled = false,
		class: className = '',
		onclick,
		children
	}: {
		href?: string;
		variant?: 'primary' | 'secondary' | 'tertiary';
		size?: 'small' | 'medium' | 'large';
		type?: 'button' | 'submit';
		full?: boolean;
		disabled?: boolean;
		class?: string;
		onclick?: (event: MouseEvent) => void;
		children: Snippet;
	} = $props();

	const base =
		'inline-flex items-center justify-center gap-2 rounded-lg font-semibold transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-line-focus focus-visible:ring-offset-2 focus-visible:ring-offset-surface-base disabled:cursor-not-allowed disabled:opacity-60';

	const sizes = {
		small: 'min-h-8 px-3 text-tiny',
		medium: 'min-h-12 px-5 text-small',
		large: 'min-h-14 px-6 text-small'
	};

	const variants = {
		primary: 'bg-fill-brand text-ink-inverse-strong hover:brightness-110 active:brightness-95',
		secondary: 'border border-line-brand bg-surface-base text-ink-strong hover:bg-fill-weak',
		tertiary: 'text-ink-strong underline underline-offset-4 hover:no-underline'
	};

	const classes = $derived(
		[base, sizes[size], variants[variant], full ? 'w-full' : '', className].join(' ')
	);
</script>

{#if href}
	<a {href} class={classes} {onclick}>
		{@render children()}
	</a>
{:else}
	<button {type} {disabled} {onclick} class={classes}>
		{@render children()}
	</button>
{/if}
