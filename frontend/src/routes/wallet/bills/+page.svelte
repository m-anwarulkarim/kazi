<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Zap, Flame, Droplets, Wifi, Smartphone, ArrowLeft, CheckCircle2, X } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	const BILLERS = $derived([
		{ id: 'electricity', label: t('electricity_bill'), providers: ['DESCO', 'DPDC', 'NESCO', 'Palli Bidyut'], icon: Zap },
		{ id: 'gas', label: t('gas_bill'), providers: ['Titas Gas', 'Karnaphuli Gas', 'Jalalabad Gas'], icon: Flame },
		{ id: 'water', label: t('water_bill'), providers: ['Dhaka WASA', 'Chattogram WASA'], icon: Droplets },
		{ id: 'internet', label: t('internet_wifi'), providers: ['Link3', 'AmberIT', 'Carnival', 'Dot Internet'], icon: Wifi },
		{ id: 'mobile', label: t('mobile_recharge'), providers: ['Grameenphone', 'Robi', 'Banglalink', 'Teletalk'], icon: Smartphone }
	]);

	let selectedType = $state('electricity');
	let provider = $state('DESCO');
	let accountNumber = $state('');
	let amountBdt = $state(500);
	let paying = $state(false);
	let receipt = $state<any>(null);
	let balance = $state(0);
	let showConfirm = $state(false);

	let activeBiller = $derived(BILLERS.find((b) => b.id === selectedType) || BILLERS[0]);

	async function loadBalance() {
		const res = await api.get<{ balance_bdt?: number }>('/wallet/balance');
		if (res.success && res.data) balance = res.data.balance_bdt ?? 0;
	}

	function reviewPayment() {
		if (!accountNumber.trim() || amountBdt < 10) {
			toast.error(t('enter_a_valid_accountmeter_number_and_amount'));
			return;
		}
		if (amountBdt > balance) {
			toast.error(t('insufficient_balance'));
			return;
		}
		showConfirm = true;
	}

	async function confirmPay() {
		paying = true;
		try {
			const res = await api.post('/wallet/bills', {
				biller_type: selectedType,
				provider_name: provider,
				account_number: accountNumber.trim(),
				amount_bdt: amountBdt
			});
			if (res.success) {
				receipt = res.data;
				toast.success(t('bill_payment_completed_successfully'));
				showConfirm = false;
				await loadBalance();
			} else {
				toast.error(res.error || (t('bill_payment_failed')));
			}
		} finally {
			paying = false;
		}
	}

	function cancelConfirm() {
		showConfirm = false;
	}

	onMount(loadBalance);
</script>

<svelte:head><title>{t('utility_bill_payment_kazi_wallet')}</title></svelte:head>

<div class="max-w-3xl mx-auto px-4 py-8 space-y-6">
	<div class="flex items-center justify-between">
		<a href="/wallet" class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00EB79] hover:underline"><ArrowLeft class="w-3.5 h-3.5" /> {t('back_to_wallet')}</a>
		<span class="text-xs font-bold text-slate-600">{t('balance')}: <b class="text-[#00EB79]">{formatCurrency(balance, country.current)}</b></span>
	</div>

	<h1 class="text-2xl font-black text-slate-900 dark:text-white">{t('utility_bill_payment_recharge')}</h1>

	{#if showConfirm}
		<Card class="rounded-3xl border-slate-200/80">
			<CardContent class="p-6 space-y-4 text-xs">
				<div class="flex items-center justify-between">
					<h2 class="text-lg font-black text-slate-900 dark:text-white">{t('confirm_payment')}</h2>
					<button onclick={cancelConfirm} class="text-slate-400 hover:text-slate-600 cursor-pointer" aria-label={t('cancel')}>
						<X class="w-5 h-5" />
					</button>
				</div>
				<div class="space-y-2 bg-slate-50 rounded-xl p-4">
					<div class="flex justify-between"><span class="text-slate-500">{t('admin_col_type')}</span><span class="font-bold text-slate-900">{activeBiller.label}</span></div>
					<div class="flex justify-between"><span class="text-slate-500">{t('provider')}</span><span class="font-bold text-slate-900">{provider}</span></div>
					<div class="flex justify-between"><span class="text-slate-500">{t('account_number')}</span><span class="font-bold text-slate-900">{accountNumber}</span></div>
					<div class="flex justify-between"><span class="text-slate-500">{t('ref_col_amount')}</span><span class="font-bold text-slate-900">{formatCurrency(amountBdt, country.current)}</span></div>
				</div>
				<p class="text-[11px] text-amber-700 bg-amber-50 p-3 rounded-xl">
					{t('please_verify_the_account_number_this_payment_cann')}
				</p>
				<div class="flex gap-2">
					<Button onclick={cancelConfirm} disabled={paying} variant="outline" class="flex-1 h-11 rounded-2xl font-bold text-sm cursor-pointer">
						{t('cancel')}
					</Button>
					<Button onclick={confirmPay} disabled={paying} class="flex-1 h-11 rounded-2xl bg-[#00EB79] text-[#04110D] font-bold text-sm cursor-pointer">
						{paying ? (t('paying')) : (t('confirm_pay'))}
					</Button>
				</div>
			</CardContent>
		</Card>
	{:else}
		<div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
			{#each BILLERS as b}
				<button
					type="button"
					onclick={() => { selectedType = b.id; provider = b.providers[0]; }}
					class="p-3.5 rounded-2xl border flex flex-col items-center gap-1.5 text-xs font-bold cursor-pointer transition-all {selectedType === b.id ? 'bg-violet-50 border-[#00EB79] text-[#00EB79]' : 'bg-white border-slate-200 text-slate-700'}"
				>
					<b.icon class="w-5 h-5" />
					<span>{b.label}</span>
				</button>
			{/each}
		</div>

		<Card class="rounded-3xl border-slate-200/80">
			<CardContent class="p-6 space-y-4 text-xs">
				<div>
					<label for="b-prov" class="font-bold block mb-1">{t('select_provider')}</label>
					<select id="b-prov" bind:value={provider} class="w-full h-11 px-3 rounded-xl border bg-white text-sm">
						{#each activeBiller.providers as p}<option value={p}>{p}</option>{/each}
					</select>
				</div>
				<div>
					<label for="b-acc" class="font-bold block mb-1">{t('account_meter_mobile_number')}</label>
					<input id="b-acc" bind:value={accountNumber} placeholder={t('eg_1409283712')} class="w-full h-11 px-3.5 rounded-xl border bg-slate-50 text-sm" />
				</div>
				<div>
					<label for="b-amt" class="font-bold block mb-1">{t('ui_bill_amount')}</label>
					<input id="b-amt" type="number" min="10" bind:value={amountBdt} class="w-full h-11 px-3.5 rounded-xl border bg-slate-50 text-sm font-bold" />
				</div>
				<Button onclick={reviewPayment} disabled={paying} class="w-full h-11 rounded-2xl bg-[#00EB79] text-[#04110D] font-bold text-sm cursor-pointer">
					{t('ui_pay_bill', { p0: amountBdt })}
				</Button>
				{#if receipt}
					<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 text-emerald-800 flex items-center gap-2 font-bold">
						<CheckCircle2 class="w-5 h-5 text-emerald-600" /> {t('receipt')} #{receipt.receipt_no} — {receipt.provider} ({formatCurrency(receipt.amount_bdt, country.current)}) {t('paid_179')}
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}
</div>
