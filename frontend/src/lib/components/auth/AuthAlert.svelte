<script lang="ts">
	import type { AuthFeedback, FeedbackTone } from '$lib/auth/login-feedback';
	import { AlertCircle, AlertTriangle, Info, CheckCircle2, X, ArrowRight } from 'lucide-svelte';

	interface Props {
		feedback: AuthFeedback | null;
		/** `dark` for the dark portal login pages, `light` for the customer sign-in. */
		variant?: 'dark' | 'light';
		onDismiss?: () => void;
	}

	let { feedback, variant = 'dark', onDismiss }: Props = $props();

	const ICONS = { error: AlertCircle, warning: AlertTriangle, info: Info, success: CheckCircle2 } as const;

	const DARK: Record<FeedbackTone, { box: string; icon: string; title: string }> = {
		error: { box: 'bg-rose-500/10 border-rose-400/30', icon: 'bg-rose-500/20 text-rose-300', title: 'text-rose-100' },
		warning: { box: 'bg-amber-500/10 border-amber-400/30', icon: 'bg-amber-500/20 text-amber-300', title: 'text-amber-100' },
		info: { box: 'bg-sky-500/10 border-sky-400/30', icon: 'bg-sky-500/20 text-sky-300', title: 'text-sky-100' },
		success: { box: 'bg-emerald-500/10 border-emerald-400/30', icon: 'bg-emerald-500/20 text-emerald-300', title: 'text-emerald-100' }
	};
	const LIGHT: Record<FeedbackTone, { box: string; icon: string; title: string }> = {
		error: { box: 'bg-rose-50 border-rose-200', icon: 'bg-rose-100 text-rose-600', title: 'text-rose-900' },
		warning: { box: 'bg-amber-50 border-amber-200', icon: 'bg-amber-100 text-amber-600', title: 'text-amber-900' },
		info: { box: 'bg-sky-50 border-sky-200', icon: 'bg-sky-100 text-sky-600', title: 'text-sky-900' },
		success: { box: 'bg-emerald-50 border-emerald-200', icon: 'bg-emerald-100 text-emerald-600', title: 'text-emerald-900' }
	};

	const theme = $derived(feedback ? (variant === 'dark' ? DARK : LIGHT)[feedback.tone] : null);
	const bodyClass = $derived(variant === 'dark' ? 'text-slate-200' : 'text-slate-700');
	const hintClass = $derived(variant === 'dark' ? 'text-slate-400' : 'text-slate-500');
	const Icon = $derived(feedback ? ICONS[feedback.tone] : AlertCircle);
</script>

{#if feedback && theme}
	<div
		class="auth-alert flex items-start gap-3 rounded-2xl border p-3.5 {theme.box}"
		role={feedback.tone === 'error' || feedback.tone === 'warning' ? 'alert' : 'status'}
		aria-live={feedback.tone === 'error' ? 'assertive' : 'polite'}
		data-code={feedback.code}
	>
		<span class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-xl {theme.icon}">
			<Icon class="h-4 w-4" aria-hidden="true" />
		</span>
		<div class="min-w-0 flex-1">
			<p class="text-sm font-bold leading-snug {theme.title}">{feedback.title}</p>
			<p class="mt-0.5 text-[13px] leading-snug {bodyClass}">{feedback.message}</p>
			{#if feedback.hint}
				<p class="mt-1.5 text-xs leading-snug {hintClass}">{feedback.hint}</p>
			{/if}
			{#if feedback.actionHref && feedback.actionLabel}
				<div class="mt-3 flex flex-wrap items-center gap-2 pt-2 border-t {variant === 'dark' ? 'border-white/10' : 'border-slate-200'}">
					<a
						href={feedback.actionHref}
						class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-bold transition-all shadow-sm {variant === 'dark' ? 'bg-white text-slate-900 hover:bg-slate-100' : 'bg-slate-900 text-white hover:bg-slate-800'}"
					>
						<span>{feedback.actionLabel}</span>
						<ArrowRight class="h-3 w-3" />
					</a>
					{#if feedback.secondaryHref && feedback.secondaryLabel}
						<a
							href={feedback.secondaryHref}
							class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-xl text-xs font-semibold underline underline-offset-4 opacity-80 hover:opacity-100 transition {bodyClass}"
						>
							<span>{feedback.secondaryLabel}</span>
						</a>
					{/if}
				</div>
			{/if}
		</div>
		{#if onDismiss}
			<button
				type="button"
				onclick={onDismiss}
				class="-mr-1 -mt-1 rounded-lg p-1.5 opacity-60 transition hover:opacity-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-current"
				aria-label="Dismiss"
			>
				<X class="h-3.5 w-3.5" aria-hidden="true" />
			</button>
		{/if}
	</div>
{/if}

<style>
	.auth-alert {
		animation: auth-alert-in 0.28s cubic-bezier(0.16, 1, 0.3, 1);
	}
	@keyframes auth-alert-in {
		from {
			opacity: 0;
			transform: translateY(-6px) scale(0.98);
		}
		to {
			opacity: 1;
			transform: translateY(0) scale(1);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.auth-alert {
			animation: none;
		}
	}
</style>
