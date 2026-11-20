<script lang="ts">
	/**
	 * Accessible modal confirm dialog shared by the merchant portal.
	 * Focus trap (Tab cycles inside), focus moves in on open and is restored on close, Esc / backdrop cancel
	 * (ignored while `busy`). Put `data-autofocus` on any element in the body to choose the initial focus,
	 * otherwise the first focusable control (the close button) is focused; the confirm button is a safe default
	 * for non-destructive tones.
	 */
	import type { Snippet } from 'svelte';
	import { tick } from 'svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { X, AlertTriangle, Info } from 'lucide-svelte';
	import { tr } from '../_lib/format';

	let {
		open,
		title,
		tone = 'danger',
		confirmLabel,
		cancelLabel,
		confirmDisabled = false,
		busy = false,
		onconfirm,
		oncancel,
		children
	}: {
		open: boolean;
		title: string;
		tone?: 'danger' | 'warn' | 'info';
		confirmLabel: string;
		cancelLabel?: string;
		confirmDisabled?: boolean;
		busy?: boolean;
		onconfirm: () => void;
		oncancel: () => void;
		children?: Snippet;
	} = $props();

	const uid = `mdlg-${Math.random().toString(36).slice(2, 8)}`;
	let panel = $state<HTMLDivElement | null>(null);
	let previouslyFocused: HTMLElement | null = null;

	const FOCUSABLE =
		'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

	$effect(() => {
		if (!open) return;
		previouslyFocused = document.activeElement instanceof HTMLElement ? document.activeElement : null;
		void tick().then(() => {
			const first =
				panel?.querySelector<HTMLElement>('[data-autofocus]') ?? panel?.querySelector<HTMLElement>(FOCUSABLE);
			first?.focus();
		});
		return () => {
			previouslyFocused?.focus?.();
		};
	});

	function onKeydown(e: KeyboardEvent) {
		if (!open) return;
		if (e.key === 'Escape') {
			e.preventDefault();
			e.stopPropagation();
			if (!busy) oncancel();
			return;
		}
		if (e.key !== 'Tab' || !panel) return;
		const nodes = Array.from(panel.querySelectorAll<HTMLElement>(FOCUSABLE)).filter((n) => n.offsetParent !== null);
		if (nodes.length === 0) return;
		const first = nodes[0];
		const last = nodes[nodes.length - 1];
		const active = document.activeElement;
		if (e.shiftKey && (active === first || !panel.contains(active))) {
			e.preventDefault();
			last.focus();
		} else if (!e.shiftKey && (active === last || !panel.contains(active))) {
			e.preventDefault();
			first.focus();
		}
	}

	const toneText = $derived(tone === 'danger' ? 'text-rose-600' : tone === 'warn' ? 'text-amber-600' : 'text-[#5B4DFF]');
	const toneBtn = $derived(
		tone === 'danger' ? 'bg-rose-600 hover:bg-rose-700' : tone === 'warn' ? 'bg-amber-600 hover:bg-amber-700' : 'bg-[#5B4DFF] hover:bg-[#4838F5]'
	);
</script>

<svelte:window onkeydown={onKeydown} />

{#if open}
	<div class="fixed inset-0 z-[60] flex items-end sm:items-center justify-center p-0 sm:p-4" role="dialog" aria-modal="true" aria-labelledby="{uid}-title">
		<button
			type="button"
			tabindex="-1"
			aria-label={tr('Close', 'বন্ধ করুন')}
			onclick={() => !busy && oncancel()}
			class="absolute inset-0 w-full h-full bg-black/50 backdrop-blur-xs cursor-default"
		></button>
		<div bind:this={panel} class="relative z-10 bg-white rounded-t-3xl sm:rounded-3xl border border-slate-200 shadow-2xl w-full max-w-md max-h-[92vh] overflow-y-auto">
			<div class="px-5 py-4 border-b border-slate-100 flex items-center justify-between">
				<h2 id="{uid}-title" class="text-sm font-black flex items-center gap-2 {toneText}">
					{#if tone === 'info'}<Info class="w-4 h-4" />{:else}<AlertTriangle class="w-4 h-4" />{/if}
					{title}
				</h2>
				<button
					type="button"
					onclick={() => !busy && oncancel()}
					class="w-10 h-10 rounded-xl hover:bg-slate-100 flex items-center justify-center cursor-pointer text-slate-500"
					aria-label={tr('Close dialog', 'ডায়ালগ বন্ধ করুন')}
				>
					<X class="w-4 h-4" />
				</button>
			</div>
			<div class="p-5 space-y-4 text-xs text-slate-700">
				{@render children?.()}
				<div class="flex gap-2 pt-1">
					<Button variant="outline" onclick={oncancel} disabled={busy} class="flex-1 h-11 rounded-xl text-xs font-bold cursor-pointer">
						{cancelLabel ?? tr('Go back', 'ফিরে যান')}
					</Button>
					<Button onclick={onconfirm} disabled={busy || confirmDisabled} class="flex-1 h-11 rounded-xl text-white text-xs font-black cursor-pointer {toneBtn}">
						{busy ? tr('Please wait…', 'অপেক্ষা করুন…') : confirmLabel}
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}
