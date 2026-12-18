<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { cn } from '$lib/utils.js';
	import { Heart, Share2, Check } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';

	interface Props {
		productId: string;
		productName: string;
		class?: string;
	}

	let { productId, productName, class: className = '' }: Props = $props();

	const STORAGE_KEY = 'kazi-saved-products-v1';
	const isBrowser = () => typeof window !== 'undefined';

	function readSavedIds(): string[] {
		if (!isBrowser()) return [];
		try {
			const raw = localStorage.getItem(STORAGE_KEY);
			const parsed = raw ? JSON.parse(raw) : [];
			return Array.isArray(parsed) ? parsed.filter((x) => typeof x === 'string') : [];
		} catch {
			return [];
		}
	}

	let saved = $state(false);
	let copied = $state(false);

	$effect(() => {
		saved = Boolean(productId && readSavedIds().includes(productId));
	});

	function toggleSave() {
		if (!isBrowser() || !productId) return;
		const list = readSavedIds();
		const next = list.includes(productId)
			? list.filter((id) => id !== productId)
			: [productId, ...list.slice(0, 199)];
		try {
			localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
		} catch {
			// Ignore storage quota errors
		}
		saved = next.includes(productId);
		toast.success(saved ? `Saved "${productName}"` : `Removed "${productName}" from saved items`);
	}

	async function shareProduct() {
		if (!isBrowser()) return;
		const url = window.location.href;
		try {
			if (navigator.share) {
				await navigator.share({ title: productName, text: `Check out ${productName} on KAZI`, url });
				return;
			}
		} catch {
			// Fall back to clipboard if user cancels or share fails
		}
		try {
			await navigator.clipboard.writeText(url);
			copied = true;
			toast.success('Link copied!');
			setTimeout(() => (copied = false), 2000);
		} catch {
			toast.error('Could not copy link');
		}
	}
</script>

<div class={cn('inline-flex items-center gap-2', className)}>
	<Button
		type="button"
		variant="outline"
		size="sm"
		onclick={toggleSave}
		class={cn(
			'h-9 rounded-xl text-xs font-bold gap-1.5 cursor-pointer',
			saved
				? 'border-rose-300 bg-rose-50 text-rose-600 hover:bg-rose-100 dark:border-rose-800 dark:bg-rose-950/40 dark:text-rose-300'
				: 'border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200'
		)}
	>
		<Heart class={cn('h-3.5 w-3.5', saved && 'fill-current')} />
		<span>{saved ? 'Saved' : 'Save'}</span>
	</Button>

	<Button
		type="button"
		variant="outline"
		size="sm"
		onclick={shareProduct}
		class="h-9 rounded-xl border-slate-200 dark:border-slate-700 text-xs font-bold text-slate-700 dark:text-slate-200 gap-1.5 cursor-pointer"
	>
		{#if copied}
			<Check class="h-3.5 w-3.5 text-emerald-600" />
			<span>Copied</span>
		{:else}
			<Share2 class="h-3.5 w-3.5" />
			<span>Share</span>
		{/if}
	</Button>
</div>
