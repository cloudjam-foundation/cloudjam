<!-- ported from shad (eventually we should make this simpler and better) -->
<script lang="ts">
	import Spinner from '$lib/components/ui/Spinner.svelte';
	import type { Snippet } from 'svelte';
	import type { HTMLButtonAttributes } from 'svelte/elements';
	import { cn } from 'tailwind-variants';
	import { CheckIcon } from '@lucide/svelte';

	type Variant = 'primary' | 'ghost' | 'jam' | 'destructive';
	type ButtonState = 'idle' | 'success' | 'failed';

	interface Props extends HTMLButtonAttributes {
		variant: Variant;
		hint?: string;
		processing?: boolean;
		class?: string;
		children: Snippet;
		buttonState?: ButtonState;
		timeout?: number;
	}

	const variants: Record<Variant, string> = {
		primary: 'glass text-primary/80 hover:text-primary',
		ghost: 'hover:bg-primary/5 text-primary/80 hover:text-primary',
		jam: 'jam-glass text-jam-foreground/80 hover:text-jam-foreground',
		destructive: 'destructive-glass text-destructive/60 hover:text-destructive/80'
	};

	let {
		processing,
		hint,
		variant,
		class: className,
		children,
		buttonState = 'idle',
		onclick,
		timeout = 500,
		...restProps
	}: Props = $props();

	const buttonColorByState: Record<ButtonState, string> = {
		idle: '',
		success: 'bg-green-600/85 hover:bg-green-700/85 text-white',
		failed: 'bg-red-600/85 hover:bg-red-700/85 text-white opacity-85'
	};

	let timeoutId: ReturnType<typeof setTimeout> | null = null;
</script>

<button
	disabled={processing}
	class={cn(
		'relative flex cursor-pointer items-center justify-center rounded-md px-3 py-1.5 transition-all active:translate-y-px ',
		variants[variant],
		buttonColorByState[buttonState],
		className
	)}
	{...restProps}
	onclick={async (e) => {
		if (onclick) {
			await onclick(e);
		}
		if (timeoutId) {
			clearTimeout(timeoutId);
		}
		timeoutId = setTimeout(() => {
			buttonState = 'idle';
		}, timeout);
	}}
>
	<span
		class="absolute top-1/2 left-1/2 flex -translate-x-1/2 -translate-y-1/2 shimmer flex-row items-center justify-center gap-2 overflow-hidden transition-all shimmer-color-muted-foreground {processing
			? ''
			: 'opacity-0'}"
	>
		{#if hint}
			{hint}
		{:else}
			<Spinner />
		{/if}
	</span>
	<span class="flex flex-row items-center justify-center gap-1 {processing ? 'opacity-0' : ''}">
		{#if buttonState === 'success'}
			<CheckIcon />
		{/if}
		{@render children()}
	</span>
</button>
