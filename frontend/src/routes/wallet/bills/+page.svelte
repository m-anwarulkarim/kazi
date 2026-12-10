<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Zap, Flame, Droplets, Wifi, Smartphone, ArrowLeft, ShieldCheck } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	const BILLER_ICONS = [Zap, Flame, Droplets, Wifi, Smartphone];

	let balance = $state(0);

	async function loadBalance() {
		const res = await api.get<{ balance_bdt?: number }>('/wallet/balance');
		if (res.success && res.data) balance = res.data.balance_bdt ?? 0;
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

	<div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5 opacity-50 pointer-events-none select-none">
		{#each BILLER_ICONS as Icon}
			<div class="p-3.5 rounded-2xl border flex flex-col items-center gap-1.5 text-xs font-bold bg-white border-slate-200 text-slate-700">
				<Icon class="w-5 h-5" />
			</div>
		{/each}
	</div>

	<Card class="rounded-3xl border-slate-200/80">
		<CardContent class="p-6 space-y-3 text-xs">
			<div class="flex items-start gap-3">
				<div class="w-10 h-10 rounded-2xl bg-[#00EB79]/10 flex items-center justify-center shrink-0">
					<ShieldCheck class="w-5 h-5 text-[#00EB79]" />
				</div>
				<div class="space-y-1.5">
					<h2 class="text-sm font-black text-slate-900 dark:text-white">{t('wallet_closed_loop_notice_title')}</h2>
					<p class="text-slate-600 leading-relaxed">
						{t('wallet_closed_loop_notice_body')}
					</p>
				</div>
			</div>
		</CardContent>
	</Card>
</div>
