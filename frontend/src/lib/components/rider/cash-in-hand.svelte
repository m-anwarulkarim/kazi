<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Banknote, AlertTriangle, Ban, CheckCircle2, Clock, Loader2, X, ArrowUpFromLine } from 'lucide-svelte';

	interface CashStatus {
		cash_held: number;
		cash_limit: number;
		cash_remaining: number;
		cash_used_pct: number;
		cash_level: 'ok' | 'warning' | 'blocked' | string;
	}

	interface DepositRequest {
		id: string;
		amount: number;
		received_amount?: number;
		method: string;
		reference: string;
		status: 'pending' | 'confirmed' | 'rejected' | 'cancelled' | string;
		admin_note?: string;
		created_at: string;
	}

	let { onchange }: { onchange?: () => void } = $props();

	let status = $state<CashStatus | null>(null);
	let deposits = $state<DepositRequest[]>([]);
	let loading = $state(true);
	let showModal = $state(false);
	let showHistory = $state(false);
	let submitting = $state(false);
	let cancellingId = $state<string | null>(null);

	let method = $state<'bkash' | 'nagad' | 'rocket' | 'bank' | 'agent_hub'>('bkash');
	let amountInput = $state('');
	let reference = $state('');

	const METHODS: { value: typeof method; bn: string; en: string }[] = [
		{ value: 'bkash', bn: 'বিকাশ', en: 'bKash' },
		{ value: 'nagad', bn: 'নগদ', en: 'Nagad' },
		{ value: 'rocket', bn: 'রকেট', en: 'Rocket' },
		{ value: 'bank', bn: 'ব্যাংক', en: 'Bank' },
		{ value: 'agent_hub', bn: 'হাবে সরাসরি', en: 'At hub' }
	];

	const held = $derived(status?.cash_held ?? 0);
	const level = $derived(status?.cash_level ?? 'ok');
	const pendingTotal = $derived(
		deposits.filter((d) => d.status === 'pending').reduce((sum, d) => sum + d.amount, 0)
	);
	const pendingCount = $derived(deposits.filter((d) => d.status === 'pending').length);
	const parsedPaisa = $derived.by(() => {
		const cleaned = amountInput
			.replace(/[০-৯]/g, (c) => String('০১২৩৪৫৬৭৮৯'.indexOf(c)))
			.replace(/,/g, '')
			.trim();
		const n = Number(cleaned);
		return Number.isFinite(n) && n > 0 ? Math.round(n * 100) : 0;
	});
	const amountError = $derived.by(() => {
		if (!amountInput.trim()) return '';
		if (parsedPaisa < 100)
			return i18n.isBangla ? 'সর্বনিম্ন ৳১ জমা দিন' : 'Minimum deposit is ৳1';
		if (parsedPaisa > held)
			return i18n.isBangla
				? 'হাতের নগদ টাকার বেশি জমা দেওয়া যাবে না'
				: 'Cannot deposit more than your cash in hand';
		return '';
	});
	const refRequired = $derived(method !== 'agent_hub');
	const canSubmit = $derived(parsedPaisa >= 100 && parsedPaisa <= held && (!refRequired || reference.trim().length >= 3) && !submitting);

	const tone = $derived(
		level === 'blocked'
			? {
					card: 'border-rose-200 dark:border-rose-500/30 bg-rose-50/60 dark:bg-rose-500/10',
					text: 'text-rose-700 dark:text-rose-300',
					bar: 'bg-rose-500',
					track: 'bg-rose-200/70 dark:bg-rose-950/60'
				}
			: level === 'warning'
				? {
						card: 'border-amber-200 dark:border-amber-500/30 bg-amber-50/60 dark:bg-amber-500/10',
						text: 'text-amber-700 dark:text-amber-300',
						bar: 'bg-amber-500',
						track: 'bg-amber-200/70 dark:bg-amber-950/60'
					}
				: {
						card: 'border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/60 dark:bg-emerald-500/10',
						text: 'text-emerald-700 dark:text-emerald-300',
						bar: 'bg-emerald-500',
						track: 'bg-emerald-200/70 dark:bg-emerald-950/60'
					}
	);

	function formatMoney(paisa: number | null | undefined): string {
		const taka = (Number(paisa) || 0) / 100;
		return (
			'৳' +
			taka.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
				minimumFractionDigits: Math.abs(taka % 1) > 0.001 ? 2 : 0,
				maximumFractionDigits: 2
			})
		);
	}

	function formatDate(s: string): string {
		const d = new Date(s);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			day: '2-digit',
			month: 'short',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function statusBadge(s: string): { label: string; cls: string } {
		switch (s) {
			case 'pending':
				return {
					label: i18n.isBangla ? 'অ্যাডমিন যাচাইয়ের অপেক্ষায়' : 'Awaiting admin confirmation',
					cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
				};
			case 'confirmed':
				return {
					label: i18n.isBangla ? 'নিশ্চিত হয়েছে' : 'Confirmed',
					cls: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30'
				};
			case 'rejected':
				return {
					label: i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected',
					cls: 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30'
				};
			default:
				return {
					label: i18n.isBangla ? 'বাতিল' : 'Cancelled',
					cls: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
				};
		}
	}

	function methodLabel(v: string): string {
		const m = METHODS.find((x) => x.value === v);
		return m ? (i18n.isBangla ? m.bn : m.en) : v;
	}

	function errMessage(err: unknown, fallbackBn: string, fallbackEn: string): string {
		if (err instanceof ApiError && err.message) return err.message;
		return i18n.isBangla ? fallbackBn : fallbackEn;
	}

	async function load() {
		try {
			const [s, d] = await Promise.all([
				api.get<CashStatus>('/logistics/drivers/cash/status'),
				api.get<DepositRequest[]>('/logistics/drivers/cash/deposits?limit=10')
			]);
			if (s.success && s.data) status = s.data;
			if (d.success && Array.isArray(d.data)) deposits = d.data;
		} catch {
			// card simply stays hidden until the next successful load
		} finally {
			loading = false;
		}
	}

	function openModal() {
		const remaining = Math.max(0, held - pendingTotal);
		amountInput = remaining > 0 ? String(Math.floor(remaining / 100)) : '';
		reference = '';
		method = 'bkash';
		showModal = true;
	}

	async function submit(e?: SubmitEvent) {
		e?.preventDefault();
		if (!canSubmit) return;
		submitting = true;
		try {
			const res = await api.post('/logistics/drivers/cash/deposits', {
				amount: parsedPaisa,
				method,
				reference: reference.trim()
			});
			if (res.success) {
				showModal = false;
				toast.success(
					i18n.isBangla
						? 'জমার অনুরোধ জমা হয়েছে — অ্যাডমিন যাচাই করলে আপনার হিসাব থেকে কমবে'
						: 'Deposit request submitted — your cash balance drops once an admin confirms it'
				);
				showHistory = true;
				await load();
				onchange?.();
			}
		} catch (err) {
			toast.error(errMessage(err, 'জমার অনুরোধ পাঠানো যায়নি', 'Could not submit deposit request'));
		} finally {
			submitting = false;
		}
	}

	async function cancelRequest(id: string) {
		cancellingId = id;
		try {
			await api.post(`/logistics/drivers/cash/deposits/${id}/cancel`, {});
			toast.success(i18n.isBangla ? 'অনুরোধ বাতিল হয়েছে' : 'Request cancelled');
			await load();
		} catch (err) {
			toast.error(errMessage(err, 'বাতিল করা যায়নি', 'Could not cancel request'));
		} finally {
			cancellingId = null;
		}
	}

	onMount(load);

	export function refresh() {
		return load();
	}
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && showModal && (showModal = false)} />

{#if loading}
	<div class="h-36 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 animate-pulse"></div>
{:else if status}
	<section class="rounded-2xl border {tone.card} p-4 shadow-xs space-y-3" aria-label={i18n.isBangla ? 'হাতের নগদ টাকা' : 'Cash in hand'}>
		<div class="flex items-start justify-between gap-3">
			<div class="min-w-0">
				<p class="text-[11px] font-bold uppercase tracking-wide {tone.text} flex items-center gap-1.5">
					<Banknote class="w-3.5 h-3.5" />
					{i18n.isBangla ? 'হাতে থাকা নগদ (ক্যাশ ইন হ্যান্ড)' : 'Cash in hand'}
				</p>
				<p class="text-2xl font-black font-mono tracking-tight mt-1 {tone.text}">{formatMoney(held)}</p>
				<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
					{i18n.isBangla
						? 'ক্যাশ অন ডেলিভারি/নগদ রাইডের টাকা, যা প্ল্যাটফর্মকে জমা দিতে হবে'
						: 'COD / cash-ride money you owe the platform'}
				</p>
			</div>
			<Button
				onclick={openModal}
				disabled={held <= 0 || held - pendingTotal <= 0}
				class="rounded-xl h-9 px-3 text-xs font-bold shrink-0 cursor-pointer"
			>
				<ArrowUpFromLine class="w-3.5 h-3.5 mr-1.5" />
				{i18n.isBangla ? 'টাকা জমা দিন' : 'Deposit cash'}
			</Button>
		</div>

		<div class="space-y-1">
			<div class="flex items-center justify-between text-[10px] font-semibold {tone.text}">
				<span>
					{i18n.isBangla
						? `সীমা ${formatMoney(status.cash_limit)} • বাকি ${formatMoney(status.cash_remaining)}`
						: `Limit ${formatMoney(status.cash_limit)} • ${formatMoney(status.cash_remaining)} left`}
				</span>
				<span>{formatNumber(status.cash_used_pct)}%</span>
			</div>
			<div class="w-full h-2 rounded-full overflow-hidden {tone.track}" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow={status.cash_used_pct}>
				<div class="h-full rounded-full transition-all duration-500 {tone.bar}" style="width: {status.cash_used_pct}%"></div>
			</div>
		</div>

		{#if level === 'blocked'}
			<div class="rounded-xl bg-rose-100/70 dark:bg-rose-500/15 border border-rose-200 dark:border-rose-500/30 p-2.5 text-[12px] text-rose-800 dark:text-rose-200 space-y-1.5">
				<div class="flex items-center gap-1.5 font-bold">
					<Ban class="w-3.5 h-3.5 shrink-0" />
					{i18n.isBangla ? 'নগদ সীমা পূর্ণ — COD অর্ডার ও ক্যাশ রাইড বন্ধ' : 'Cash limit reached — COD orders & cash rides paused'}
				</div>
				<ul class="space-y-0.5 pl-5 list-disc text-[11px]">
					<li>{i18n.isBangla ? 'এখনই নিকটস্থ হাবে গিয়ে নগদ জমা দিন' : 'Go to the nearest hub and deposit cash now'}</li>
					<li>{i18n.isBangla ? 'অথবা নিচের "টাকা জমা দিন" বোতামে bKash/Nagad করুন' : 'Or use the "Deposit cash" button to pay via bKash/Nagad'}</li>
					<li>{i18n.isBangla ? 'অ্যাডমিন নিশ্চিত করলে কাজ আবার শুরু হবে' : 'Once admin confirms, jobs will resume automatically'}</li>
				</ul>
			</div>
		{:else if level === 'warning'}
			<div class="rounded-xl bg-amber-100/70 dark:bg-amber-500/15 border border-amber-200 dark:border-amber-500/30 p-2.5 text-[12px] text-amber-800 dark:text-amber-200 space-y-1">
				<div class="flex items-center gap-1.5 font-bold">
					<AlertTriangle class="w-3.5 h-3.5 shrink-0" />
					{i18n.isBangla ? 'সতর্কতা — সীমার ৮০% পূর্ণ হয়েছে' : 'Warning — 80% of your cash limit used'}
				</div>
				<p class="text-[11px]">
					{i18n.isBangla
						? 'কাজ বন্ধ হওয়ার আগে টাকা জমা দিন। হাবে সরাসরি দিতে পারেন অথবা উপরের বোতামে bKash/Nagad করতে পারেন।'
						: 'Deposit before jobs get paused. Drop off at a hub or use the button above to pay via bKash/Nagad.'}
				</p>
			</div>
		{/if}

		<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700 p-2.5 text-[11px] text-slate-600 dark:text-slate-300">
			<p class="font-bold text-slate-700 dark:text-slate-200 mb-0.5">
				{i18n.isBangla ? '💡 সাধারণত আলাদা জমা দিতে হয় না' : '💡 Usually no manual deposit needed'}
			</p>
			<p>
				{i18n.isBangla
					? 'ক্যাশআউটের সময় এই টাকা স্বয়ংক্রিয়ভাবে আপনার আয় থেকে বাদ যায়। শুধু উপরের সীমা ছাড়িয়ে গেলে তখন জমা দিতে হবে।'
					: 'At cashout, this amount is automatically deducted from your earnings. Only deposit manually when approaching the limit above.'}
			</p>
		</div>

		<div class="flex items-center justify-between gap-2 pt-1">
			{#if deposits.length > 0}
				<button
					type="button"
					class="text-[11px] font-bold underline underline-offset-2 {tone.text} cursor-pointer"
					onclick={() => (showHistory = !showHistory)}
				>
					{#if pendingCount > 0}
						{i18n.isBangla ? `${formatNumber(pendingCount)}টি অপেক্ষায়` : `${pendingCount} pending`} •
					{/if}
					{showHistory ? (i18n.isBangla ? 'লুকান' : 'Hide') : i18n.isBangla ? 'জমার ইতিহাস' : 'Deposit history'}
				</button>
			{/if}
		</div>

		{#if showHistory && deposits.length > 0}
			<ul class="divide-y divide-slate-200/70 dark:divide-slate-800 rounded-xl bg-white/70 dark:bg-slate-900/60 border border-slate-200/70 dark:border-slate-800">
				{#each deposits as d (d.id)}
					{@const b = statusBadge(d.status)}
					<li class="p-2.5 flex items-center justify-between gap-2 text-[12px]">
						<div class="min-w-0">
							<p class="font-bold text-slate-800 dark:text-slate-100 font-mono">
								{formatMoney(d.status === 'confirmed' && d.received_amount ? d.received_amount : d.amount)}
								<span class="font-sans font-medium text-slate-500 dark:text-slate-400">• {methodLabel(d.method)}</span>
							</p>
							<p class="text-[10px] text-slate-500 dark:text-slate-400 truncate">
								{d.reference} • {formatDate(d.created_at)}
							</p>
							{#if d.status === 'rejected' && d.admin_note}
								<p class="text-[10px] text-rose-600 dark:text-rose-300">{d.admin_note}</p>
							{/if}
						</div>
						<div class="flex items-center gap-1.5 shrink-0">
							<Badge variant="outline" class="text-[10px] font-bold {b.cls}">{b.label}</Badge>
							{#if d.status === 'pending'}
								<button
									type="button"
									class="p-1 rounded-md text-slate-500 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-500/10 cursor-pointer"
									aria-label={i18n.isBangla ? 'অনুরোধ বাতিল' : 'Cancel request'}
									disabled={cancellingId === d.id}
									onclick={() => cancelRequest(d.id)}
								>
									{#if cancellingId === d.id}<Loader2 class="w-3.5 h-3.5 animate-spin" />{:else}<X class="w-3.5 h-3.5" />{/if}
								</button>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	{#if showModal}
		<div
			class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-sm flex items-end sm:items-center justify-center p-0 sm:p-4"
			role="dialog"
			aria-modal="true"
			aria-label={i18n.isBangla ? 'নগদ টাকা জমা' : 'Deposit cash'}
		>
			<button type="button" class="absolute inset-0 cursor-default" aria-label="Close" onclick={() => (showModal = false)}></button>
			<form
				onsubmit={submit}
				class="relative w-full sm:max-w-md bg-white dark:bg-slate-900 rounded-t-3xl sm:rounded-2xl border border-slate-200 dark:border-slate-800 p-5 space-y-4 max-h-[92vh] overflow-y-auto"
			>
				<div class="flex items-center justify-between">
					<h3 class="text-base font-black text-slate-900 dark:text-white">
						{i18n.isBangla ? 'নগদ টাকা জমা দিন' : 'Deposit cash'}
					</h3>
					<button type="button" class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer" aria-label="Close" onclick={() => (showModal = false)}>
						<X class="w-4 h-4" />
					</button>
				</div>

				<div class="rounded-xl bg-blue-50 dark:bg-blue-500/10 border border-blue-200 dark:border-blue-500/30 p-2.5 text-[11px] text-blue-800 dark:text-blue-200">
					{i18n.isBangla
						? `আপনার হাতে ${formatMoney(held)} আছে। সাধারণত cashout-এ এটা স্বয়ংক্রিয়ভাবে কেটে নেওয়া হয় — শুধু সীমা পার হলে এখানে জমা দিন।`
						: `You hold ${formatMoney(held)}. This is usually auto-deducted at cashout — only deposit here when nearing the limit.`}
				</div>
				<p class="text-[12px] text-slate-500 dark:text-slate-400">
					{i18n.isBangla
						? 'নিচের মাধ্যমে টাকা পাঠিয়ে লেনদেনের রেফারেন্স দিন। অ্যাডমিন যাচাই করলে আপনার হিসাব কমবে।'
						: 'Send the money via one of the methods below and enter the reference. Balance drops once an admin confirms.'}
				</p>

				<div class="space-y-1.5">
					<label class="text-[11px] font-bold text-slate-700 dark:text-slate-300" for="dep-amount">
						{i18n.isBangla ? 'পরিমাণ (টাকা)' : 'Amount (৳)'}
					</label>
					<input
						id="dep-amount"
						type="text"
						inputmode="decimal"
						bind:value={amountInput}
						class="w-full h-11 px-3 rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm font-mono font-bold"
					/>
					{#if amountError}
						<p class="text-[11px] text-rose-600 dark:text-rose-300">{amountError}</p>
					{/if}
				</div>

				<div class="space-y-1.5">
					<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300">
						{i18n.isBangla ? 'কীভাবে জমা দিয়েছেন' : 'How did you pay'}
					</span>
					<div class="flex flex-wrap gap-2">
						{#each METHODS as m (m.value)}
							<button
								type="button"
								onclick={() => (method = m.value)}
								aria-pressed={method === m.value}
								class="px-3 h-9 rounded-xl text-xs font-bold border cursor-pointer transition-colors {method === m.value
									? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-violet-300'
									: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
							>
								{i18n.isBangla ? m.bn : m.en}
							</button>
						{/each}
					</div>
				</div>

				<div class="space-y-1.5">
					<label class="text-[11px] font-bold text-slate-700 dark:text-slate-300" for="dep-ref">
						{method === 'agent_hub'
							? (i18n.isBangla ? 'হাবের রশিদ নম্বর (ঐচ্ছিক)' : 'Hub receipt number (optional)')
							: (i18n.isBangla ? 'ট্রানজ্যাকশন আইডি (TrxID)' : 'Transaction ID (TrxID)')}
					</label>
					<input
						id="dep-ref"
						type="text"
						bind:value={reference}
						maxlength="120"
						autocomplete="off"
						placeholder={method === 'agent_hub'
							? (i18n.isBangla ? 'হাব থেকে রশিদ পেলে লিখুন' : 'Enter receipt number if given')
							: (i18n.isBangla ? 'যেমন: 8C6NXXXXXX' : 'e.g. 8C6NXXXXXX')}
						class="w-full h-11 px-3 rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm font-mono placeholder:text-slate-400 placeholder:font-sans"
					/>
					{#if method !== 'agent_hub'}
						<p class="text-[10px] text-slate-400 dark:text-slate-500">
							{i18n.isBangla
								? 'bKash/Nagad/Rocket app-এ টাকা পাঠানোর পর TrxID পাবেন'
								: 'Find the TrxID in your bKash/Nagad/Rocket app after sending'}
						</p>
					{/if}
				</div>

				<Button type="submit" disabled={!canSubmit} class="w-full h-11 rounded-xl font-bold cursor-pointer">
					{#if submitting}<Loader2 class="w-4 h-4 mr-2 animate-spin" />{:else}<CheckCircle2 class="w-4 h-4 mr-2" />{/if}
					{i18n.isBangla ? 'জমার অনুরোধ পাঠান' : 'Submit deposit request'}
				</Button>
				<p class="text-[10px] text-center text-slate-500 dark:text-slate-400 flex items-center justify-center gap-1">
					<Clock class="w-3 h-3" />
					{i18n.isBangla ? 'একই রেফারেন্স দুবার ব্যবহার করা যায় না' : 'The same reference cannot be used twice'}
				</p>
			</form>
		</div>
	{/if}
{/if}
