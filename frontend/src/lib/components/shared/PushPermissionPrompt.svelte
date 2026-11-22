<script lang="ts">
	import { onMount } from 'svelte';
	import { Bell, BellOff, X } from 'lucide-svelte';
	import {
		isDesktopNotificationSupported,
		getDesktopNotificationPermission,
		requestDesktopNotificationPermission
	} from '$lib/utils/desktop-notification';

	interface Props {
		/** Delay before the prompt slides in (ms) */
		delay?: number;
		/** localStorage key to remember user's dismiss */
		storageKey?: string;
		/** Role label shown in the prompt body (e.g. "অর্ডার") */
		role?: string;
	}

	let { delay = 4000, storageKey = 'kazi_push_prompt_dismissed', role = '' }: Props = $props();

	let visible = $state(false);
	let entered = $state(false);
	let requesting = $state(false);
	let result = $state<'granted' | 'denied' | null>(null);

	function shouldShow(): boolean {
		if (typeof window === 'undefined') return false;
		if (!isDesktopNotificationSupported()) return false;
		const perm = getDesktopNotificationPermission();
		if (perm === 'granted' || perm === 'denied') return false;
		try {
			if (localStorage.getItem(storageKey) === '1') return false;
		} catch {
			// storage blocked
		}
		return true;
	}

	function dismiss() {
		entered = false;
		try { localStorage.setItem(storageKey, '1'); } catch { /* ignore */ }
		setTimeout(() => { visible = false; }, 400);
	}

	async function allow() {
		requesting = true;
		const perm = await requestDesktopNotificationPermission();
		requesting = false;
		result = perm === 'granted' ? 'granted' : 'denied';
		setTimeout(() => dismiss(), 1800);
	}

	onMount(() => {
		if (!shouldShow()) return;
		const t = setTimeout(() => {
			visible = true;
			requestAnimationFrame(() => { entered = true; });
		}, delay);
		return () => clearTimeout(t);
	});
</script>

{#if visible}
	<div
		role="dialog"
		aria-modal="false"
		aria-label="Enable push notifications"
		class="fixed bottom-6 right-6 z-[9999] w-80 max-w-[calc(100vw-2rem)] bg-white rounded-2xl shadow-2xl border border-slate-100
			transition-all duration-[400ms] ease-out select-none
			{entered ? 'translate-y-0 opacity-100' : 'translate-y-6 opacity-0'}"
	>
		<!-- Gradient header -->
		<div class="relative bg-gradient-to-br from-[#5B4DFF] to-indigo-500 rounded-t-2xl px-5 pt-5 pb-4">
			<button
				type="button"
				onclick={dismiss}
				class="absolute top-3 right-3 w-7 h-7 rounded-full bg-white/20 hover:bg-white/30 flex items-center justify-center text-white transition-colors cursor-pointer"
				aria-label="Dismiss"
			>
				<X class="w-3.5 h-3.5" />
			</button>

			<div class="flex items-center gap-3">
				<div class="w-11 h-11 rounded-2xl bg-white/20 flex items-center justify-center shrink-0">
					{#if result === 'granted'}
						<Bell class="w-5 h-5 text-white" />
					{:else if result === 'denied'}
						<BellOff class="w-5 h-5 text-white/70" />
					{:else}
						<Bell class="w-5 h-5 text-white bell-ring" />
					{/if}
				</div>
				<div class="text-white min-w-0">
					{#if result === 'granted'}
						<div class="font-bold text-sm leading-tight">সব সেট! ✓</div>
						<div class="text-white/80 text-[11px] mt-0.5">নোটিফিকেশন চালু হয়েছে।</div>
					{:else if result === 'denied'}
						<div class="font-bold text-sm leading-tight">ঠিক আছে</div>
						<div class="text-white/80 text-[11px] mt-0.5">ব্রাউজার সেটিংসে পরিবর্তন করুন।</div>
					{:else}
						<div class="font-bold text-sm leading-tight">নোটিফিকেশন চালু করুন</div>
						<div class="text-white/80 text-[11px] mt-0.5">
							{role ? `${role} আপডেট` : 'অর্ডার ও আপডেট'} মিস করবেন না
						</div>
					{/if}
				</div>
			</div>
		</div>

		<!-- Body (hidden once result is known) -->
		{#if !result}
			<div class="px-5 py-4">
				<p class="text-slate-500 text-[12px] leading-relaxed mb-4">
					নতুন অর্ডার, পেমেন্ট ও জরুরি আপডেটের জন্য রিয়েল-টাইম পুশ নোটিফিকেশন পান।
					যেকোনো সময় বন্ধ করা যাবে।
				</p>

				<div class="flex gap-2.5">
					<button
						type="button"
						onclick={allow}
						disabled={requesting}
						class="flex-1 h-9 rounded-xl bg-[#5B4DFF] hover:bg-indigo-600 active:bg-indigo-700
							text-white text-[12.5px] font-bold transition-colors cursor-pointer
							disabled:opacity-60 disabled:cursor-not-allowed flex items-center justify-center gap-1.5"
					>
						{#if requesting}
							<span class="w-3.5 h-3.5 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
							অপেক্ষা করুন
						{:else}
							<Bell class="w-3.5 h-3.5" />
							চালু করুন
						{/if}
					</button>
					<button
						type="button"
						onclick={dismiss}
						class="h-9 px-4 rounded-xl border border-slate-200 text-slate-500 hover:text-slate-700
							hover:bg-slate-50 text-[12.5px] font-semibold transition-colors cursor-pointer"
					>
						পরে
					</button>
				</div>
			</div>
		{/if}
	</div>
{/if}

<style>
	.bell-ring {
		animation: bell-ring 2s ease-in-out 1s infinite;
		transform-origin: top center;
	}
	@keyframes bell-ring {
		0%, 100% { transform: rotate(0deg); }
		10%       { transform: rotate(14deg); }
		20%       { transform: rotate(-12deg); }
		30%       { transform: rotate(10deg); }
		40%       { transform: rotate(-7deg); }
		50%       { transform: rotate(4deg); }
		60%       { transform: rotate(-2deg); }
		70%       { transform: rotate(0deg); }
	}
</style>
