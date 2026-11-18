<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Building2, Users, CreditCard, CheckCircle2 } from 'lucide-svelte';

	let account = $state<any>(null);
	let form = $state({ company_name: '', company_email: '', trade_license: '', monthly_budget_bdt: 100000, employee_count: 25, per_employee_bdt: 500, cost_center_code: 'CC-DHAKA-01' });
	let saving = $state(false);

	async function loadCorp() {
		try {
			const res = await api.get('/verticals/corporate');
			if (res.success && res.data) {
				account = res.data;
				form = {
					company_name: res.data.company_name || '',
					company_email: res.data.company_email || '',
					trade_license: res.data.trade_license || '',
					monthly_budget_bdt: (res.data.monthly_budget || 5000000) / 100,
					employee_count: res.data.employee_count || 10,
					per_employee_bdt: (res.data.per_employee_limit || 50000) / 100,
					cost_center_code: res.data.cost_center_code || ''
				};
			}
		} catch {
			// not logged in
		}
	}

	async function saveCorp() {
		if (!form.company_name.trim() || !form.company_email.trim()) {
			toast.error('কোম্পানির নাম ও অফিসিয়াল ইমেইল দিন');
			return;
		}
		saving = true;
		try {
			const res = await api.post('/verticals/corporate', form);
			if (res.success) {
				toast.success('কর্পোরেট B2B অ্যাকাউন্ট সংরক্ষিত হয়েছে!');
				await loadCorp();
			} else toast.error(res.error || 'সংরক্ষণ ব্যর্থ');
		} finally {
			saving = false;
		}
	}

	onMount(loadCorp);
</script>

<svelte:head><title>কাজী কর্পোরেট (B2B) | KAZI SuperApp</title></svelte:head>

<div class="max-w-5xl mx-auto px-4 py-8 space-y-6">
	<div class="rounded-3xl bg-gradient-to-r from-slate-900 via-indigo-900 to-violet-900 text-white p-8 shadow-lg">
		<Badge class="bg-white/15 text-white border-white/25 mb-2">KAZI FOR BUSINESS</Badge>
		<h1 class="text-3xl font-black">কর্পোরেট মিল অ্যালাউন্স ও বাল্ক ক্যাটারিং পোর্টাল</h1>
		<p class="text-sm text-slate-300 mt-1">কর্মীদের দৈনিক লাঞ্চ অ্যালাউন্স, কস্ট-সেন্টার বিলিং এবং একক মাসিক ভ্যাট ইনভয়েস</p>
	</div>

	{#if account}
		<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
			<Card class="rounded-2xl"><CardContent class="p-4 flex justify-between items-center"><div><p class="text-xs text-slate-500">মাসিক বাজেট</p><p class="text-2xl font-black text-[#00EB79]">৳{((account.monthly_budget || 0) / 100).toLocaleString()}</p></div><CreditCard class="w-7 h-7 text-[#00EB79]" /></CardContent></Card>
			<Card class="rounded-2xl"><CardContent class="p-4 flex justify-between items-center"><div><p class="text-xs text-slate-500">কর্মী সংখ্যা</p><p class="text-2xl font-black">{account.employee_count}</p></div><Users class="w-7 h-7 text-emerald-600" /></CardContent></Card>
			<Card class="rounded-2xl"><CardContent class="p-4 flex justify-between items-center"><div><p class="text-xs text-slate-500">অ্যাকাউন্ট স্ট্যাটাস</p><p class="text-lg font-black text-emerald-600 uppercase">{account.status}</p></div><CheckCircle2 class="w-7 h-7 text-emerald-600" /></CardContent></Card>
		</div>
	{/if}

	<Card class="rounded-3xl border-slate-200/80">
		<CardContent class="p-6 space-y-4 text-xs">
			<h2 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2"><Building2 class="w-5 h-5 text-[#00EB79]" /> {account ? 'কর্পোরেট প্রোফাইল আপডেট করুন' : 'কর্পোরেট অ্যাকাউন্ট রেজিস্ট্রেশন'}</h2>
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div><label for="c-name" class="font-bold block mb-1">কোম্পানির নাম *</label><input id="c-name" bind:value={form.company_name} placeholder="যেমন: Grameen Tech Ltd." class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm" /></div>
				<div><label for="c-email" class="font-bold block mb-1">অফিসিয়াল ইমেইল *</label><input id="c-email" type="email" bind:value={form.company_email} placeholder="hr@company.com" class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm" /></div>
				<div><label for="c-tl" class="font-bold block mb-1">ট্রেড লাইসেন্স নম্বর</label><input id="c-tl" bind:value={form.trade_license} class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm" /></div>
				<div><label for="c-cc" class="font-bold block mb-1">কস্ট সেন্টার কোড</label><input id="c-cc" bind:value={form.cost_center_code} class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm" /></div>
				<div><label for="c-bud" class="font-bold block mb-1">মাসিক বাজেট (৳)</label><input id="c-bud" type="number" bind:value={form.monthly_budget_bdt} class="w-full h-11 px-3 rounded-xl border bg-slate-50 text-sm" /></div>
				<div><label for="c-emp" class="font-bold block mb-1">কর্মী সংখ্যা ও দৈনিক লিমিট (৳)</label><div class="grid grid-cols-2 gap-2"><input id="c-emp" type="number" bind:value={form.employee_count} class="h-11 px-3 rounded-xl border bg-slate-50 text-sm" /><input type="number" bind:value={form.per_employee_bdt} class="h-11 px-3 rounded-xl border bg-slate-50 text-sm" /></div></div>
			</div>
			<Button onclick={saveCorp} disabled={saving} class="h-11 px-6 rounded-2xl bg-[#00EB79] text-[#04110D] font-bold text-sm cursor-pointer">
				{saving ? 'সংরক্ষণ হচ্ছে...' : account ? 'আপডেট সংরক্ষণ করুন' : 'কর্পোরেট অ্যাকাউন্ট চালু করুন'}
			</Button>
		</CardContent>
	</Card>
</div>
