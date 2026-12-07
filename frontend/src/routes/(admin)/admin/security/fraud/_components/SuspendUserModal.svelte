<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { UserX, AlertTriangle, Loader2 } from 'lucide-svelte';

	let {
		isBn,
		show,
		submitting,
		userName,
		userPhone,
		closeModal,
		onConfirm
	}: {
		isBn: boolean;
		show: boolean;
		submitting: boolean;
		userName?: string | null;
		userPhone?: string | null;
		closeModal: () => void;
		onConfirm: (status: 'suspended' | 'banned', reason: string) => Promise<void>;
	} = $props();

	let status = $state<'suspended' | 'banned'>('suspended');
	let reason = $state('');

	$effect(() => {
		if (show) {
			reason = t('ui_suspended_due_to_critical_fraud_risk_flag');
		}
	});
</script>

{#if show}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm animate-in fade-in duration-200"
		onclick={(e) => {
			if (e.target === e.currentTarget && !submitting) closeModal();
		}}
		role="dialog"
		aria-modal="true"
	>
		<div class="bg-white dark:bg-slate-900 rounded-3xl max-w-md w-full border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden animate-in zoom-in-95 duration-150">
			<!-- Header -->
			<div class="p-5 border-b border-slate-100 dark:border-slate-800 flex items-center gap-3">
				<div class="w-10 h-10 rounded-2xl bg-rose-50 dark:bg-rose-950/60 border border-rose-200 dark:border-rose-800 text-rose-600 flex items-center justify-center shrink-0">
					<UserX class="w-5 h-5" />
				</div>
				<div>
					<h3 class="text-base font-black text-slate-900 dark:text-white">
						{t('ui_suspend_ban_customer_account')}
					</h3>
					<p class="text-xs text-slate-500 mt-0.5">
						{userName || 'Customer'} {userPhone ? `(${userPhone})` : ''}
					</p>
				</div>
			</div>

			<!-- Body -->
			<div class="p-5 space-y-4 text-xs">
				<!-- Warning Callout -->
				<div class="p-3.5 bg-rose-50/70 dark:bg-rose-950/40 rounded-xl border border-rose-200/80 dark:border-rose-800/80 text-rose-800 dark:text-rose-300 flex items-start gap-2.5">
					<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5 text-rose-600" />
					<div class="leading-relaxed text-[11px]">
						{t('ui_this_customer_will_be_prevented_from_placi')}
					</div>
				</div>

				<!-- Action Type (Suspended vs Banned) -->
				<div class="space-y-1.5">
					<label class="font-bold text-slate-700 dark:text-slate-300 block">
						{t('ui_suspension_level')}
					</label>
					<div class="grid grid-cols-2 gap-2">
						<button
							type="button"
							class="p-2.5 rounded-xl border text-center font-bold transition-all cursor-pointer {status === 'suspended' ? 'bg-amber-50 dark:bg-amber-950/50 border-amber-300 text-amber-800 dark:text-amber-300 ring-2 ring-amber-500/20' : 'bg-slate-50 dark:bg-slate-800/50 border-slate-200 text-slate-600'}"
							onclick={() => (status = 'suspended')}
						>
							<div class="text-xs">{t('ui_suspend')}</div>
							<div class="text-[10px] text-slate-400 font-normal mt-0.5">{t('ui_can_be_reviewed')}</div>
						</button>
						<button
							type="button"
							class="p-2.5 rounded-xl border text-center font-bold transition-all cursor-pointer {status === 'banned' ? 'bg-rose-50 dark:bg-rose-950/50 border-rose-300 text-rose-800 dark:text-rose-300 ring-2 ring-rose-500/20' : 'bg-slate-50 dark:bg-slate-800/50 border-slate-200 text-slate-600'}"
							onclick={() => (status = 'banned')}
						>
							<div class="text-xs">{t('ui_permanent_ban')}</div>
							<div class="text-[10px] text-slate-400 font-normal mt-0.5">{t('ui_strict_enforcement')}</div>
						</button>
					</div>
				</div>

				<!-- Reason Input -->
				<div class="space-y-1.5">
					<label class="font-bold text-slate-700 dark:text-slate-300 block">
						{t('ui_reason_for_suspension')}
					</label>
					<Input
						bind:value={reason}
						placeholder={t('ui_enter_reason')}
						class="text-xs"
					/>
				</div>
			</div>

			<!-- Footer -->
			<div class="p-4 bg-slate-50 dark:bg-slate-800/40 border-t border-slate-100 dark:border-slate-800 flex items-center justify-end gap-2.5">
				<Button
					variant="outline"
					size="sm"
					disabled={submitting}
					onclick={closeModal}
					class="font-semibold text-xs"
				>
					{t('p4_cancel')}
				</Button>

				<Button
					size="sm"
					disabled={submitting}
					onclick={() => onConfirm(status, reason)}
					class="bg-rose-600 hover:bg-rose-700 text-white font-bold text-xs"
				>
					{#if submitting}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{t('ui_suspending')}
					{:else}
						<UserX class="w-3.5 h-3.5 mr-1.5" />
						{t('ui_confirm_suspend')}
					{/if}
				</Button>
			</div>
		</div>
	</div>
{/if}
