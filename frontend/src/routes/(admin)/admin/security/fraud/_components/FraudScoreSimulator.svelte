<script lang="ts">
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { CheckCircle2, Zap, AlertTriangle, BookmarkPlus, Clock, Sparkles, Info, Loader2, Smartphone, MapPin, Ticket } from 'lucide-svelte';
	import { SIM_PRESETS } from '../constants';
	import { getRiskBarColor } from '../helpers';

	let { isBn, sim = $bindable(), activePreset = $bindable(), scoring, savingScoreAlert, scoreResult, breakdownItems, blockThreshold, runScorer, applyPreset } = $props();
</script>

<Card
	class="rounded-3xl border-rose-200/80 dark:border-rose-900/60 bg-gradient-to-br from-rose-50/40 via-white to-white dark:from-rose-950/25 dark:via-slate-900 dark:to-slate-900 shadow-xs overflow-hidden"
>
	<CardHeader class="pb-3 border-b border-rose-100/80 dark:border-slate-800/80">
		<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
			<div>
				<CardTitle
					class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2"
				>
					<Zap class="w-4 h-4 text-rose-600 dark:text-rose-400" />
					<span>{isBn ? '৫-রুল লাইভ ফ্রড স্কোর সিমুলেটর' : '5-Rule Live Fraud Score Simulator'}</span>
				</CardTitle>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{isBn ? 'যেকোনো অর্ডারের ৫টি রিস্ক সিগন্যাল টেস্ট করুন এবং প্রয়োজনে সরাসরি অ্যালার্ট কিউতে সেভ করুন' : 'Test 5 risk signals for any order and directly save to alert queue if needed'}
				</p>
			</div>

			<!-- Quick-Test Scenario Preset Chips -->
			<div class="flex items-center gap-1.5 flex-wrap">
				<span
					class="text-[11px] font-semibold text-slate-400 dark:text-slate-500 inline-flex items-center gap-1 mr-1"
				>
					<Sparkles class="w-3 h-3" /> {isBn ? "কুইক টেস্ট:" : "Quick Test:"}
				</span>
				{#each SIM_PRESETS as preset (preset.id)}
					<button
						type="button"
						onclick={() => applyPreset(preset)}
						disabled={scoring || savingScoreAlert}
						class="text-[11px] font-semibold px-2.5 py-1 rounded-full border transition-all cursor-pointer disabled:opacity-50 {activePreset ===
						preset.id
							? 'bg-rose-600 text-white border-rose-600 shadow-xs'
							: 'bg-white dark:bg-slate-800/90 text-slate-700 dark:text-slate-200 border-slate-200 dark:border-slate-700 hover:border-rose-300 dark:hover:border-rose-700 hover:text-rose-600 dark:hover:text-rose-300'}"
					>
						{isBn ? preset.labelBn : preset.labelEn}
					</button>
				{/each}
			</div>
		</div>
	</CardHeader>

	<CardContent class="p-5 space-y-5">
		<!-- 5-Rule Interactive Inputs Grid -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 text-xs">
			<!-- Rule 1: Order Amount + Payment Method -->
			<div
				class="p-3.5 rounded-2xl bg-white dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800 space-y-2.5"
			>
				<div class="flex items-center justify-between">
					<span class="font-bold text-slate-700 dark:text-slate-200">{isBn ? "১. অর্ডার মূল্য ও পেমেন্ট" : "1. Order Amount & Payment"}</span>
					<span class="text-[10px] font-semibold text-slate-400 dark:text-slate-500">{isBn ? "হাই-ভ্যালু COD" : "High-Value COD"}</span>
				</div>
				<div class="grid grid-cols-2 gap-2">
					<div>
						<label for="sim-amount" class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 block mb-1">
							{isBn ? 'অর্ডার মূল্য (৳)' : 'Order Value (৳)'}
						</label>
						<input
							id="sim-amount"
							type="number"
							min="0"
							step="100"
							bind:value={sim.amount_bdt}
							oninput={() => (activePreset = null)}
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						/>
					</div>
					<div>
						<label for="sim-payment" class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 block mb-1">
							{isBn ? 'পেমেন্ট মাধ্যম' : 'Payment Method'}
						</label>
						<select
							id="sim-payment"
							bind:value={sim.payment_method}
							onchange={() => (activePreset = null)}
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						>
							<option value="cod">{isBn ? "COD (ক্যাশ অন ডেলিভারি)" : "COD (Cash on Delivery)"}</option>
							<option value="bkash">bKash</option>
							<option value="nagad">Nagad</option>
							<option value="card">Card</option>
							<option value="wallet">Wallet</option>
						</select>
					</div>
				</div>
			</div>

			<!-- Rule 2 & Rule 3: Velocity & Geo Distance -->
			<div
				class="p-3.5 rounded-2xl bg-white dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800 space-y-2.5"
			>
				<div class="flex items-center justify-between">
					<span class="font-bold text-slate-700 dark:text-slate-200">{isBn ? "২ ও ৩. ভেলোসিটি ও জিও" : "2 & 3. Velocity & Geo"}</span>
					<span class="text-[10px] font-semibold text-slate-400 dark:text-slate-500">{isBn ? "গতি ও অবস্থান" : "Speed & Location"}</span>
				</div>
				<div class="grid grid-cols-2 gap-2">
					<div>
						<label
							for="sim-velocity"
							class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 mb-1 flex items-center gap-1"
						>
							<Clock class="w-3 h-3" /> {isBn ? "১০ মি. অর্ডার" : "10m Orders"}
						</label>
						<input
							id="sim-velocity"
							type="number"
							min="0"
							max="100"
							bind:value={sim.orders_last_10m}
							oninput={() => (activePreset = null)}
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						/>
					</div>
					<div>
						<label
							for="sim-geo"
							class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 mb-1 flex items-center gap-1"
						>
							<MapPin class="w-3 h-3" /> {isBn ? "জিও দূরত্ব (km)" : "Geo Distance (km)"}
						</label>
						<input
							id="sim-geo"
							type="number"
							min="0"
							step="1"
							bind:value={sim.geo_distance_km}
							oninput={() => (activePreset = null)}
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						/>
					</div>
				</div>
			</div>

			<!-- Rule 4 & Rule 5: Coupon Attempts 24h & New Device Toggle -->
			<div
				class="p-3.5 rounded-2xl bg-white dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800 space-y-2.5"
			>
				<div class="flex items-center justify-between">
					<span class="font-bold text-slate-700 dark:text-slate-200">{isBn ? "৪ ও ৫. কুপন ও নতুন ডিভাইস" : "4 & 5. Coupon & New Device"}</span>
					<span class="text-[10px] font-semibold text-slate-400 dark:text-slate-500">{isBn ? "অপব্যবহার ও ফিঙ্গারপ্রিন্ট" : "Abuse & Fingerprint"}</span>
				</div>
				<div class="grid grid-cols-2 gap-2 items-end">
					<div>
						<label
							for="sim-coupon"
							class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 mb-1 flex items-center gap-1"
						>
							<Ticket class="w-3 h-3" /> {isBn ? "২৪ ঘণ্টায় কুপন চেষ্টা" : "24h Coupon Attempts"}
						</label>
						<input
							id="sim-coupon"
							type="number"
							min="0"
							max="100"
							bind:value={sim.coupon_attempts_24h}
							oninput={() => (activePreset = null)}
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						/>
					</div>

					<div
						class="h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 flex items-center justify-between gap-2"
					>
						<label
							for="sim-new-device"
							class="text-[11px] font-semibold text-slate-700 dark:text-slate-200 flex items-center gap-1 cursor-pointer select-none truncate"
						>
							<Smartphone class="w-3.5 h-3.5 shrink-0 {sim.new_device ? 'text-rose-500' : 'text-slate-400'}" />
							<span>{sim.new_device ? (isBn ? 'নতুন ডিভাইস' : 'New Device') : (isBn ? 'পরিচিত' : 'Known')}</span>
						</label>
						<Switch
							id="sim-new-device"
							bind:checked={sim.new_device}
							onCheckedChange={() => (activePreset = null)}
							class="cursor-pointer"
						/>
					</div>
				</div>
			</div>
		</div>

		<!-- Simulator Actions Row -->
		<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
			<div class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1.5">
				<Info class="w-3.5 h-3.5 text-slate-400 shrink-0" />
				<span>{isBn ? 'অপরিচিত নতুন ডিভাইস:' : 'Unknown New Device:'} <strong class="text-slate-700 dark:text-slate-200">{sim.new_device ? (isBn ? 'সক্রিয় (হ্যাঁ)' : 'Active (Yes)') : (isBn ? 'নিষ্ক্রিয় (না)' : 'Inactive (No)')}</strong></span>
			</div>
			<div class="flex items-center gap-2.5 flex-wrap">
				<Button
					type="button"
					onclick={() => runScorer(false)}
					disabled={scoring || savingScoreAlert}
					class="h-9 px-4 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold shadow-xs cursor-pointer"
				>
					{#if scoring}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						<span>{isBn ? 'যাচাই হচ্ছে...' : 'Checking...'}</span>
					{:else}
						<Zap class="w-3.5 h-3.5 mr-1.5" />
						<span>{isBn ? 'স্কোর যাচাই করুন' : 'Check Score'}</span>
					{/if}
				</Button>

				<Button
					type="button"
					variant="outline"
					onclick={() => runScorer(true)}
					disabled={scoring || savingScoreAlert}
					class="h-9 px-4 rounded-xl border-rose-300 dark:border-rose-800 bg-white dark:bg-slate-900 text-rose-700 dark:text-rose-300 hover:bg-rose-50 dark:hover:bg-rose-950/60 text-xs font-bold cursor-pointer"
				>
					{#if savingScoreAlert}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						<span>{isBn ? 'সেভ হচ্ছে...' : 'Saving...'}</span>
					{:else}
						<BookmarkPlus class="w-3.5 h-3.5 mr-1.5" />
						<span>{isBn ? 'অ্যালার্ট হিসেবে সেভ করুন' : 'Save as Alert'}</span>
					{/if}
				</Button>
			</div>
		</div>

		<!-- Live Score Output & Visual Gauge + 5-Rule Breakdown Pills -->
		{#if scoreResult}
			<div
				class="p-4 sm:p-5 rounded-2xl bg-white dark:bg-slate-950/80 border border-rose-200/90 dark:border-slate-800 space-y-4 shadow-xs"
			>
				<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
					<div class="flex items-center gap-3 flex-wrap">
						<div>
							<div class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500">
								{isBn ? 'কম্পিউটেড রিস্ক স্কোর' : 'Computed Risk Score'}
							</div>
							<div class="flex items-baseline gap-2 mt-0.5">
								<span
									class="text-3xl font-black font-mono {scoreResult.risk_score >= blockThreshold
										? 'text-rose-600 dark:text-rose-400'
										: scoreResult.risk_score >= 45
											? 'text-amber-600 dark:text-amber-400'
											: 'text-emerald-600 dark:text-emerald-400'}"
								>
									{scoreResult.risk_score}
								</span>
								<span class="text-sm font-bold text-slate-400 dark:text-slate-500">/ 100</span>
							</div>
						</div>

						<!-- Verdict Badge -->
						{#if scoreResult.verdict === 'block'}
							<Badge
								class="px-3 py-1 rounded-xl text-xs font-black bg-rose-600 text-white border-rose-600"
							>
								{isBn ? 'BLOCK · অটো-ব্লক সুপারিশ' : 'BLOCK · Auto-block Recommended'}
							</Badge>
						{:else if scoreResult.verdict === 'review'}
							<Badge
								class="px-3 py-1 rounded-xl text-xs font-black bg-amber-500 text-white border-amber-500"
							>
								{isBn ? 'REVIEW · ম্যানুয়াল যাচাই' : 'REVIEW · Manual Review'}
							</Badge>
						{:else}
							<Badge
								class="px-3 py-1 rounded-xl text-xs font-black bg-emerald-600 text-white border-emerald-600"
							>
								{isBn ? 'ALLOW · নিরাপদ অর্ডার' : 'ALLOW · Safe Order'}
							</Badge>
						{/if}

						{#if scoreResult.alert_id}
							<Badge
								variant="outline"
								class="rounded-xl text-[11px] font-semibold border-emerald-300 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-950/50"
							>
								<CheckCircle2 class="w-3 h-3 mr-1" /> {isBn ? "অ্যালার্ট কিউতে সেভ হয়েছে" : "Saved to alert queue"}
							</Badge>
						{/if}
					</div>

					<div class="text-xs text-slate-500 dark:text-slate-400 font-semibold">
						{isBn ? 'ব্লক থ্রেশহোল্ড:' : 'Block Threshold:'}
						<span class="font-mono font-black text-slate-800 dark:text-slate-200">
							{blockThreshold}/100
						</span>
					</div>
				</div>

				<!-- Visual Risk Gauge Bar (0-100) with Threshold Marker -->
				<div class="space-y-1.5">
					<div class="relative h-3 w-full rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
						<div
							class="h-full rounded-full transition-all duration-500 {getRiskBarColor(
								scoreResult.risk_score,
								blockThreshold
							)}"
							style="width: {Math.min(100, Math.max(2, scoreResult.risk_score))}%"
						></div>
						<!-- Threshold indicator line -->
						<div
							class="absolute top-0 bottom-0 w-0.5 bg-slate-900/70 dark:bg-white/80"
							style="left: {Math.min(100, Math.max(0, blockThreshold))}%"
							title="{isBn ? 'ব্লক থ্রেশহোল্ড:' : 'Block Threshold:'} {blockThreshold}"
						></div>
					</div>
					<div class="flex items-center justify-between text-[10px] font-semibold text-slate-400 dark:text-slate-500 font-mono">
						<span>0 ({isBn ? 'নিরাপদ' : 'Safe'})</span>
						<span>45 ({isBn ? 'রিভিউ' : 'Review'})</span>
						<span>{blockThreshold} ({isBn ? 'ব্লক থ্রেশহোল্ড' : 'Block Threshold'})</span>
						<span>100</span>
					</div>
				</div>

				<!-- 5-Rule Breakdown Pills -->
				<div class="space-y-2">
					<div class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
						{isBn ? '৫-রুল বিশ্লেষণ (Rule Breakdown):' : '5-Rule Breakdown:'}
					</div>
					<div class="flex flex-wrap gap-2">
						{#each breakdownItems as item (item.rule)}
							<div
								class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border text-xs font-semibold transition-colors {item.triggered
									? 'bg-rose-50 dark:bg-rose-950/60 border-rose-200 dark:border-rose-800/80 text-rose-700 dark:text-rose-300'
									: 'bg-emerald-50 dark:bg-emerald-950/40 border-emerald-200 dark:border-emerald-800/70 text-emerald-700 dark:text-emerald-300'}"
							>
								{#if item.triggered}
									<AlertTriangle class="w-3.5 h-3.5 shrink-0" />
								{:else}
									<CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
								{/if}
								<span>{item.label}</span>
								<span
									class="font-mono text-[11px] font-black px-1.5 py-0.5 rounded-md {item.triggered
										? 'bg-rose-200/70 dark:bg-rose-900/80 text-rose-800 dark:text-rose-200'
										: 'bg-emerald-200/60 dark:bg-emerald-900/70 text-emerald-800 dark:text-emerald-200'}"
								>
									{item.triggered ? `+${item.points}` : '0'}
								</span>
							</div>
						{/each}
					</div>
				</div>

				{#if scoreResult.reasons && scoreResult.reasons.length > 0}
					<div
						class="text-xs text-slate-600 dark:text-slate-300 bg-slate-50 dark:bg-slate-900/80 border border-slate-200/70 dark:border-slate-800 rounded-xl px-3.5 py-2.5"
					>
						<span class="font-bold text-slate-700 dark:text-slate-200">{isBn ? "চিহ্নিত কারণসমূহ:" : "Triggered Reasons:"}</span>
						<span class="ml-1.5">{scoreResult.reasons.join(' · ')}</span>
					</div>
				{/if}
			</div>
		{/if}
	</CardContent>
</Card>
