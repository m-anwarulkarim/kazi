<script lang="ts">
	import { fly } from 'svelte/transition';
	import type { NavbarIntentCta, NavbarIntentIcon } from '$lib/stores/navbar-intent.svelte';
	import {
		Briefcase,
		Car,
		Clock,
		Gift,
		Globe,
		HeartPulse,
		Package,
		ShoppingBasket,
		Sparkles,
		Utensils,
		UtensilsCrossed,
		Wallet,
		X,
		Zap
	} from 'lucide-svelte';

	interface Props {
		cta: NavbarIntentCta | null;
		onNavigate: () => void;
		onDismiss: () => void;
	}

	let { cta, onNavigate, onDismiss }: Props = $props();

	const ICONS: Record<NavbarIntentIcon, any> = {
		UtensilsCrossed,
		Zap,
		ShoppingBasket,
		HeartPulse,
		Car,
		Package,
		Utensils,
		Sparkles,
		Clock,
		Briefcase,
		Gift,
		Wallet,
		Globe
	};

	const pillToneClass = $derived.by(() => {
		const accent = cta?.accent ?? 'emerald';
		if (accent === 'indigo') {
			return 'border-indigo-300/90 bg-indigo-50/90 text-indigo-700 hover:bg-indigo-100/90 dark:border-indigo-500/50 dark:bg-indigo-950/70 dark:text-indigo-300 dark:hover:bg-indigo-900/70 shadow-[0_2px_12px_-4px_rgba(99,102,241,0.35)]';
		}
		if (accent === 'sky') {
			return 'border-sky-300/90 bg-sky-50/90 text-sky-700 hover:bg-sky-100/90 dark:border-sky-500/50 dark:bg-sky-950/70 dark:text-sky-300 dark:hover:bg-sky-900/70 shadow-[0_2px_12px_-4px_rgba(14,165,233,0.32)]';
		}
		if (accent === 'teal') {
			return 'border-teal-300/90 bg-teal-50/90 text-teal-700 hover:bg-teal-100/90 dark:border-teal-500/50 dark:bg-teal-950/70 dark:text-teal-300 dark:hover:bg-teal-900/70 shadow-[0_2px_12px_-4px_rgba(20,184,166,0.32)]';
		}
		if (accent === 'amber') {
			return 'border-amber-300/90 bg-amber-50/90 text-amber-800 hover:bg-amber-100/90 dark:border-amber-500/50 dark:bg-amber-950/70 dark:text-amber-300 dark:hover:bg-amber-900/70 shadow-[0_2px_12px_-4px_rgba(245,158,11,0.3)]';
		}
		return 'border-emerald-300/90 bg-emerald-50/90 text-emerald-700 hover:bg-emerald-100/90 dark:border-emerald-700/70 dark:bg-emerald-950/70 dark:text-emerald-300 dark:hover:bg-emerald-900/70 shadow-[0_2px_12px_-4px_rgba(16,185,129,0.35)]';
	});
</script>

{#if cta}
	{@const Icon = ICONS[cta.iconKey] || Sparkles}
	<div
		transition:fly={{ x: 8, duration: 180 }}
		class="hidden sm:inline-flex items-center rounded-full border transition-all whitespace-nowrap shrink-0 {pillToneClass}"
	>
		<a
			href={cta.href}
			onclick={onNavigate}
			class="inline-flex items-center gap-1.5 pl-3 pr-1.5 py-1.5 text-[12px] md:text-[13px] font-bold"
		>
			<Icon class="w-3.5 h-3.5 shrink-0" />
			<span>{cta.label}</span>
		</a>
		<button
			type="button"
			onclick={onDismiss}
			aria-label="Clear suggested action"
			title="Dismiss"
			class="mr-1 w-5 h-5 rounded-full hover:bg-black/10 dark:hover:bg-white/10 inline-flex items-center justify-center opacity-70 hover:opacity-100 transition-opacity cursor-pointer"
		>
			<X class="w-3 h-3" />
		</button>
	</div>
{/if}
