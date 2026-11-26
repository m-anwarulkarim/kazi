<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Zap, CreditCard, CheckCircle2, Loader2, ShieldCheck } from 'lucide-svelte';

	let { onBalanceChanged }: { onBalanceChanged?: () => Promise<void> | void } = $props();

	let isBn = $derived(i18n.isBangla);

	// Auto Top-up
	let isEnabled = $state(false);
	let minBalanceBdt = $state(100);
	let topupAmountBdt = $state(500);
	let sourceMethod = $state('bkash');
	let maxPerDay = $state(3);
	let savingAuto = $state(false);

	// BNPL
	let bnpl = $state<any>(null);
	let drawAmount = $state(500);
	let drawMonths = $state(3);
	let drawLabel = $state('');
	let drawing = $state(false);
	let repayingId = $state<string | null>(null);

	async function loadData() {
		const [autoRes, bnplRes] = await Promise.all([
			api.get<any>('/wallet/auto-topup').catch(() => null),
			api.get<any>('/wallet/bnpl').catch(() => null)
		]);
		if (autoRes?.success && autoRes.data) {
			isEnabled = !!autoRes.data.is_enabled;
			minBalanceBdt = Number(autoRes.data.min_balance_bdt || 100);
			topupAmountBdt = Number(autoRes.data.topup_amount_bdt || 500);
			sourceMethod = autoRes.data.source_method || 'bkash';
			maxPerDay = Number(autoRes.data.max_per_day || 3);
		}
		if (bnplRes?.success && bnplRes.data) {
			bnpl = bnplRes.data;
		}
	}

	async function saveAutoTopUp(e: SubmitEvent) {
		e.preventDefault();
		savingAuto = true;
		try {
			const res = await api.put('/wallet/auto-topup', {
				is_enabled: isEnabled,
				min_balance_bdt: Number(minBalanceBdt),
				topup_amount_bdt: Number(topupAmountBdt),
				source_method: sourceMethod,
				max_per_day: Number(maxPerDay)
			});
			if (res.success) toast.success(isBn ? 'অটো টপ-আপ নিয়ম সেভ হয়েছে' : 'Auto Top-Up rule saved');
			else toast.error(res.error || 'Failed');
		} finally {
			savingAuto = false;
		}
	}

	async function drawBNPL(e: SubmitEvent) {
		e.preventDefault();
		drawing = true;
		try {
			const res = await api.post('/wallet/bnpl/draw', {
				amount_bdt: Number(drawAmount),
				installment_count: Number(drawMonths),
				reference_label: drawLabel.trim() || `KAZI PayLater (${drawMonths}x EMI)`
			});
			if (res.success) {
				toast.success(isBn ? 'PayLater ক্রেডিট ওয়ালেটে যোগ হয়েছে!' : 'PayLater credit added to wallet!');
				drawLabel = '';
				await Promise.all([loadData(), onBalanceChanged?.()]);
			} else toast.error(res.error || 'Failed');
		} catch (err: any) {
			toast.error(err?.message || 'PayLater failed');
		} finally {
			drawing = false;
		}
	}

	async function repayPlan(id: string) {
		repayingId = id;
		try {
			const res = await api.post(`/wallet/bnpl/installments/${id}/repay`, {});
			if (res.success) {
				toast.success(isBn ? 'কিস্তি পরিশোধ সফল হয়েছে!' : 'Installment paid!');
				await Promise.all([loadData(), onBalanceChanged?.()]);
			} else toast.error(res.error || 'Repayment failed');
		} catch (err: any) {
			toast.error(err?.message || 'Repayment failed');
		} finally {
			repayingId = null;
		}
	}

	onMount(loadData);
</script>

<div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
	<!-- Auto Top-Up Rule Card -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 dark:bg-slate-900">
		<CardHeader class="pb-3">
			<CardTitle class="text-sm font-black flex items-center justify-between text-slate-900 dark:text-white">
				<span class="flex items-center gap-2"><Zap class="w-4 h-4 text-[#00EB79]" /> {isBn ? 'স্মার্ট অটো টপ-আপ (Auto Top-Up)' : 'Smart Auto Top-Up'}</span>
				<Badge class={isEnabled ? 'bg-[#00EB79]/20 text-emerald-700 dark:text-[#00EB79] text-[10px]' : 'bg-slate-100 text-slate-500 text-[10px]'}>
					{isEnabled ? (isBn ? 'চালু' : 'Active') : (isBn ? 'বন্ধ' : 'Paused')}
				</Badge>
			</CardTitle>
		</CardHeader>
		<CardContent>
			<form onsubmit={saveAutoTopUp} class="space-y-3 text-xs">
				<label class="flex items-center justify-between p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 cursor-pointer font-bold">
					<span>{isBn ? 'ব্যালেন্স কমে গেলে স্বয়ংক্রিয় রিচার্জ চালু রাখুন' : 'Enable automatic wallet top-up when low'}</span>
					<input type="checkbox" bind:checked={isEnabled} class="rounded" />
				</label>

				<div class="grid grid-cols-2 gap-3">
					<div>
						<label for="at-min" class="font-bold block mb-1">{isBn ? 'সর্বনিম্ন ব্যালেন্স সীমা (৳)' : 'Trigger Below (৳)'}</label>
						<input id="at-min" type="number" min="20" bind:value={minBalanceBdt} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm font-bold" />
					</div>
					<div>
						<label for="at-amt" class="font-bold block mb-1">{isBn ? 'অটো টপ-আপ পরিমাণ (৳)' : 'Top-Up Amount (৳)'}</label>
						<input id="at-amt" type="number" min="50" bind:value={topupAmountBdt} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm font-bold" />
					</div>
				</div>

				<div class="grid grid-cols-2 gap-3">
					<div>
						<label for="at-src" class="font-bold block mb-1">{isBn ? 'পেমেন্ট সোর্স' : 'Funding Source'}</label>
						<select id="at-src" bind:value={sourceMethod} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold">
							<option value="bkash">bKash Tokenized</option>
							<option value="nagad">Nagad</option>
							<option value="card">Saved Visa/Mastercard</option>
						</select>
					</div>
					<div>
						<label for="at-max" class="font-bold block mb-1">{isBn ? 'দৈনিক সর্বোচ্চ বার' : 'Max Times / Day'}</label>
						<input id="at-max" type="number" min="1" max="10" bind:value={maxPerDay} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm font-bold" />
					</div>
				</div>

				<Button type="submit" disabled={savingAuto} class="w-full h-10 rounded-xl bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-black text-xs cursor-pointer">
					{#if savingAuto}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{:else}<CheckCircle2 class="w-3.5 h-3.5 mr-1" />{/if}
					{isBn ? 'অটো টপ-আপ সেটিংস সেভ করুন' : 'Save Auto Top-Up Rule'}
				</Button>
			</form>
		</CardContent>
	</Card>

	<!-- KAZI PayLater (BNPL) Card -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-white/10 dark:bg-slate-900">
		<CardHeader class="pb-3">
			<CardTitle class="text-sm font-black flex items-center justify-between text-slate-900 dark:text-white">
				<span class="flex items-center gap-2"><CreditCard class="w-4 h-4 text-[#00EB79]" /> KAZI PayLater (BNPL)</span>
				<Badge class="bg-emerald-50 dark:bg-emerald-950 text-emerald-700 dark:text-[#00EB79] border-emerald-200 text-[10px]">
					<ShieldCheck class="w-3 h-3 mr-1" /> 0% 3-Split
				</Badge>
			</CardTitle>
		</CardHeader>
		<CardContent class="space-y-4 text-xs">
			{#if bnpl}
				<div class="grid grid-cols-3 gap-2 text-center p-3 rounded-2xl bg-slate-50 dark:bg-slate-800/70">
					<div>
						<p class="text-[10px] text-slate-500">{isBn ? 'মোট লিমিট' : 'Credit Limit'}</p>
						<p class="font-black text-sm text-slate-900 dark:text-white">{formatPrice(bnpl.credit_limit_bdt)}</p>
					</div>
					<div>
						<p class="text-[10px] text-slate-500">{isBn ? 'ব্যবহৃত' : 'Used'}</p>
						<p class="font-black text-sm text-amber-600">{formatPrice(bnpl.used_bdt)}</p>
					</div>
					<div>
						<p class="text-[10px] text-slate-500">{isBn ? 'ব্যবহারযোগ্য' : 'Available'}</p>
						<p class="font-black text-sm text-emerald-600 dark:text-[#00EB79]">{formatPrice(bnpl.available_bdt)}</p>
					</div>
				</div>

				<form onsubmit={drawBNPL} class="space-y-2.5">
					<div class="grid grid-cols-2 gap-2">
						<div>
							<label for="bn-amt" class="font-bold block mb-1">{isBn ? 'ক্রেডিট পরিমাণ (৳)' : 'Amount (৳)'}</label>
							<input id="bn-amt" type="number" min="100" max={bnpl.available_bdt || 5000} bind:value={drawAmount} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm font-bold" />
						</div>
						<div>
							<label for="bn-cnt" class="font-bold block mb-1">{isBn ? 'কিস্তি সংখ্যা' : 'Installments'}</label>
							<select id="bn-cnt" bind:value={drawMonths} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold">
								<option value={2}>2x Monthly</option>
								<option value={3}>3x Monthly</option>
								<option value={6}>6x Monthly</option>
							</select>
						</div>
					</div>
					<input bind:value={drawLabel} placeholder={isBn ? 'কারণ লিখুন (যেমন: গ্রোসারি ও বিল)' : 'Label (e.g. Monthly groceries)'} class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs" />
					<Button type="submit" disabled={drawing || bnpl.available_bdt < 100} class="w-full h-10 rounded-xl bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] font-black text-xs cursor-pointer">
						{#if drawing}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
						{isBn ? 'PayLater ব্যালেন্স ওয়ালেটে নিন' : 'Draw PayLater to Wallet'}
					</Button>
				</form>

				{#if bnpl.installments?.length > 0}
					<div class="space-y-2 pt-2 border-t border-slate-100 dark:border-white/10 max-h-56 overflow-y-auto">
						<p class="font-bold text-slate-500 text-[11px]">{isBn ? 'সক্রিয় কিস্তি প্ল্যান' : 'Installment Plans'}</p>
						{#each bnpl.installments as pl}
							<div class="p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 flex items-center justify-between gap-2">
								<div class="min-w-0">
									<p class="font-bold text-slate-800 dark:text-white truncate">{pl.reference_label}</p>
									<p class="text-[10px] text-slate-500">
										{pl.paid_installments}/{pl.installment_count} paid • {isBn ? 'বাকি' : 'Left'}: ৳{pl.remaining_bdt.toLocaleString()}
									</p>
								</div>
								{#if pl.status === 'paid'}
									<Badge class="bg-emerald-100 text-emerald-700 text-[10px]">Paid</Badge>
								{:else}
									<Button size="sm" disabled={repayingId === pl.id} onclick={() => repayPlan(pl.id)} class="h-7 rounded-lg bg-[#00EB79] text-[#04110D] font-bold text-[10px] cursor-pointer shrink-0">
										{isBn ? 'কিস্তি দিন' : 'Repay'}
									</Button>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			{/if}
		</CardContent>
	</Card>
</div>
