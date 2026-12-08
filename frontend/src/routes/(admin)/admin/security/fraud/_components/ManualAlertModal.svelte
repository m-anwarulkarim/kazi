<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ShieldAlert, Plus, X, Loader2 } from 'lucide-svelte';
	import { getRiskPillClass } from '../helpers';

	let { isBn, showManualModal, creatingManual, manualForm = $bindable(), closeManualModal, submitManualAlert } = $props();
</script>

{#if showManualModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<!-- Backdrop -->
		<button
			type="button"
			aria-label={t('close_modal')}
			onclick={closeManualModal}
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
		></button>

		<!-- Modal Dialog -->
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="manual-alert-modal-title"
			class="relative z-10 w-full max-w-lg rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 flex items-center justify-between gap-3"
			>
				<div class="flex items-center gap-2.5">
					<div
						class="w-9 h-9 rounded-xl bg-rose-100 dark:bg-rose-950/70 text-rose-600 dark:text-rose-400 flex items-center justify-center"
					>
						<ShieldAlert class="w-4 h-4" />
					</div>
					<div>
						<h3
							id="manual-alert-modal-title"
							class="text-sm font-black text-slate-900 dark:text-white"
						>
							{t('create_new_manual_fraud_alert')}
						</h3>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{t('manually_flag_suspicious_orders_ips_or_behaviors')}
						</p>
					</div>
				</div>

				<button
					type="button"
					onclick={closeManualModal}
					aria-label={t('close')}
					class="w-8 h-8 rounded-xl flex items-center justify-center text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/60 dark:hover:bg-slate-800 transition-colors cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<form onsubmit={submitManualAlert} class="p-5 space-y-4 text-xs">
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
					<div>
						<label
							for="manual-alert-type"
							class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5"
						>
							{t('alert_type')}
						</label>
						<select
							id="manual-alert-type"
							bind:value={manualForm.alert_type}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						>
							<option value="manual_flag">{t('manual_flag_manualflag')}</option>
							<option value="velocity">{t('velocity_alert_velocity')}</option>
							<option value="promo_abuse">{t('promo_abuse_promoabuse')}</option>
							<option value="high_value_cod">{t('highvalue_cod_highvaluecod')}</option>
							<option value="geo_mismatch">{t('geomismatch_geomismatch')}</option>
						</select>
					</div>

					<div>
						<div class="flex items-center justify-between mb-1.5">
							<label for="manual-risk-score" class="font-bold text-slate-700 dark:text-slate-200">
								{t('risk_score_0100')}
							</label>
							<span
								class="px-2 py-0.5 rounded-md text-[11px] font-mono font-black border {getRiskPillClass(
									manualForm.risk_score
								)}"
							>
								{manualForm.risk_score}/100
							</span>
						</div>
						<div class="flex items-center gap-2">
							<input
								id="manual-risk-score"
								type="number"
								min="0"
								max="100"
								required
								bind:value={manualForm.risk_score}
								class="w-20 h-10 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-mono font-bold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
							/>
							<input
								type="range"
								min="0"
								max="100"
								aria-label={t('risk_score_slider')}
								bind:value={manualForm.risk_score}
								class="flex-1 accent-rose-600 cursor-pointer"
							/>
						</div>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
					<div>
						<label for="manual-ip" class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5">
							{t('ip_address_optional')}
						</label>
						<input
							id="manual-ip"
							type="text"
							bind:value={manualForm.ip}
							placeholder={t('eg_103421988')}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-mono focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						/>
					</div>

					<div>
						<label for="manual-rule" class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5">
							{t('rule_code_optional')}
						</label>
						<input
							id="manual-rule"
							type="text"
							bind:value={manualForm.rule}
							placeholder={t('eg_multiplecouponssameip')}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-mono focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						/>
					</div>
				</div>

				<div>
					<label for="manual-note" class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5">
						{t('notes_observations_optional')}
					</label>
					<textarea
						id="manual-note"
						rows="3"
						bind:value={manualForm.note}
						placeholder={t('enter_details_of_suspicious_activity')}
						class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-rose-500/40 resize-none"
					></textarea>
				</div>

				<div
					class="flex items-center justify-end gap-2.5 pt-3 border-t border-slate-100 dark:border-slate-800"
				>
					<Button
						type="button"
						variant="outline"
						onclick={closeManualModal}
						disabled={creatingManual}
						class="h-9 px-4 rounded-xl border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 text-xs font-semibold cursor-pointer"
					>
						Cancel
					</Button>
					<Button
						type="submit"
						disabled={creatingManual}
						class="h-9 px-5 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold shadow-xs cursor-pointer"
					>
						{#if creatingManual}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
							<span>{t('saving')}</span>
						{:else}
							<Plus class="w-4 h-4 mr-1" />
							<span>{t('create_alert')}</span>
						{/if}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}
