<script lang="ts">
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
			aria-label={isBn ? "মোডাল বন্ধ করুন" : "Close modal"}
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
							{isBn ? 'নতুন ম্যানুয়াল ফ্রড অ্যালার্ট তৈরি করুন' : 'Create New Manual Fraud Alert'}
						</h3>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{isBn ? 'সন্দেহজনক অর্ডার, IP বা আচরণ ম্যানুয়ালি ফ্ল্যাগ করুন' : 'Manually flag suspicious orders, IPs or behaviors'}
						</p>
					</div>
				</div>

				<button
					type="button"
					onclick={closeManualModal}
					aria-label={isBn ? "বন্ধ করুন" : "Close"}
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
							{isBn ? 'অ্যালার্টের ধরন *' : 'Alert Type *'}
						</label>
						<select
							id="manual-alert-type"
							bind:value={manualForm.alert_type}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						>
							<option value="manual_flag">{isBn ? "ম্যানুয়াল ফ্ল্যাগ (manual_flag)" : "Manual Flag (manual_flag)"}</option>
							<option value="velocity">{isBn ? "ভেলোসিটি অ্যালার্ট (velocity)" : "Velocity Alert (velocity)"}</option>
							<option value="promo_abuse">{isBn ? "কুপন অপব্যবহার (promo_abuse)" : "Promo Abuse (promo_abuse)"}</option>
							<option value="high_value_cod">{isBn ? "হাই-ভ্যালু COD (high_value_cod)" : "High-Value COD (high_value_cod)"}</option>
							<option value="geo_mismatch">{isBn ? "জিও-মিসম্যাচ (geo_mismatch)" : "Geo-Mismatch (geo_mismatch)"}</option>
						</select>
					</div>

					<div>
						<div class="flex items-center justify-between mb-1.5">
							<label for="manual-risk-score" class="font-bold text-slate-700 dark:text-slate-200">
								{isBn ? 'রিস্ক স্কোর (০–১০০) *' : 'Risk Score (0–100) *'}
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
								aria-label={isBn ? "রিস্ক স্কোর স্লাইডার" : "Risk score slider"}
								bind:value={manualForm.risk_score}
								class="flex-1 accent-rose-600 cursor-pointer"
							/>
						</div>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
					<div>
						<label for="manual-ip" class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5">
							{isBn ? 'IP অ্যাড্রেস (ঐচ্ছিক)' : 'IP Address (Optional)'}
						</label>
						<input
							id="manual-ip"
							type="text"
							bind:value={manualForm.ip}
							placeholder={isBn ? "যেমন: 103.42.19.88" : "e.g. 103.42.19.88"}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-mono focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						/>
					</div>

					<div>
						<label for="manual-rule" class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5">
							{isBn ? 'রুল কোড (ঐচ্ছিক)' : 'Rule Code (Optional)'}
						</label>
						<input
							id="manual-rule"
							type="text"
							bind:value={manualForm.rule}
							placeholder={isBn ? "যেমন: multiple_coupons_same_ip" : "e.g. multiple_coupons_same_ip"}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-mono focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						/>
					</div>
				</div>

				<div>
					<label for="manual-note" class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5">
						{isBn ? 'নোট / পর্যবেক্ষণ (ঐচ্ছিক)' : 'Notes / Observations (Optional)'}
					</label>
					<textarea
						id="manual-note"
						rows="3"
						bind:value={manualForm.note}
						placeholder={isBn ? "সন্দেহজনক কার্যকলাপের বিস্তারিত লিখুন..." : "Enter details of suspicious activity..."}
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
						বাতিল
					</Button>
					<Button
						type="submit"
						disabled={creatingManual}
						class="h-9 px-5 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold shadow-xs cursor-pointer"
					>
						{#if creatingManual}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
							<span>{isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...'}</span>
						{:else}
							<Plus class="w-4 h-4 mr-1" />
							<span>{isBn ? 'অ্যালার্ট তৈরি করুন' : 'Create Alert'}</span>
						{/if}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}
