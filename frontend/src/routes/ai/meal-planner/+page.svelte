<script lang="ts">
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Sparkles, UtensilsCrossed, ShoppingBag, Loader2, LogIn } from 'lucide-svelte';

	let goal = $state('balanced');
	let days = $state(3);
	let budgetBdt = $state(1800);
	let dietary = $state('halal');
	let loading = $state(false);
	let plan = $state<any>(null);

	async function generatePlan() {
		days = Math.min(7, Math.max(1, Math.round(days)));
		loading = true;
		try {
			const res = await api.post('/ai/meal-plan', { goal, days, budget_bdt: budgetBdt, dietary });
			if (res.success) {
				plan = res.data;
				toast.success('আপনার AI মিল প্ল্যান তৈরি হয়েছে!');
			} else toast.error(res.error || 'মিল প্ল্যান তৈরি করতে লগইন করুন');
		} finally {
			loading = false;
		}
	}

	function addSuggested(p: any) {
		cart.addItem(p.merchant_id, p.merchant_name || 'Kazi Kitchen', { id: p.id, name: p.name, price: p.price_bdt }, 1, []);
		toast.success(`"${p.name}" কার্টে যোগ হয়েছে!`);
	}
</script>

<svelte:head><title>AI মিল প্ল্যানার ও রেসিপি-টু-কার্ট | KAZI</title></svelte:head>

<div class="max-w-5xl mx-auto px-4 py-8 space-y-6">
	<div>
		<h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white flex items-center gap-2"><UtensilsCrossed class="w-7 h-7 text-[#00EB79]" /> AI মিল প্ল্যানার (Recipe-to-Cart)</h1>
		<p class="text-xs text-slate-500 mt-1">আপনার বাজেট ও ডায়েট লক্ষ্য দিন — AI পুরো সপ্তাহের মিল প্ল্যান ও এক-ক্লিক কার্ট সাজিয়ে দেবে</p>
	</div>

	{#if !auth.isLoggedIn}
		<Card class="rounded-3xl border-slate-200/80">
			<CardContent class="p-12 text-center space-y-4">
				<LogIn class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
				<h3 class="font-bold text-slate-700 dark:text-slate-300">মিল প্ল্যান তৈরি করতে লগইন করুন</h3>
				<p class="text-xs text-slate-400">AI মিল প্ল্যানার ও রেসিপি-টু-কার্ট সুবিধা ব্যবহার করতে আগে লগইন করুন</p>
				<a href="/auth/login">
					<Button class="bg-[#00EB79] text-[#04110D] rounded-xl px-6 text-sm font-bold mt-2 cursor-pointer">লগইন করুন</Button>
				</a>
			</CardContent>
		</Card>
	{:else}
	<Card class="rounded-3xl border-violet-200 bg-violet-50/30">
		<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3 items-end text-xs">
			<div>
				<label for="mp-goal" class="font-bold block mb-1">লক্ষ্য</label>
				<select id="mp-goal" bind:value={goal} class="w-full h-10 px-3 rounded-xl border bg-white">
					<option value="balanced">সুষম খাবার</option>
					<option value="weight_loss">ওজন কমানো</option>
					<option value="high_protein">হাই প্রোটিন / ফিটনেস</option>
					<option value="family_feast">ফ্যামিলি ফিস্ট</option>
					<option value="budget_friendly">সাশ্রয়ী স্টুডেন্ট</option>
				</select>
			</div>
			<div>
				<label for="mp-diet" class="font-bold block mb-1">ডায়েট পছন্দ</label>
				<select id="mp-diet" bind:value={dietary} class="w-full h-10 px-3 rounded-xl border bg-white">
					<option value="halal">হালাল নরমাল</option>
					<option value="low_carb">লো-কার্ব</option>
					<option value="veg">ভেজিটেরিয়ান</option>
					<option value="spicy">স্পাইসি বাঙালি</option>
				</select>
			</div>
			<div>
				<label for="mp-days" class="font-bold block mb-1">দিন সংখ্যা (১-৭)</label>
				<input id="mp-days" type="number" min="1" max="7" bind:value={days} class="w-full h-10 px-3 rounded-xl border bg-white" />
			</div>
			<div>
				<label for="mp-budget" class="font-bold block mb-1">মোট বাজেট (৳)</label>
				<input id="mp-budget" type="number" min="300" bind:value={budgetBdt} class="w-full h-10 px-3 rounded-xl border bg-white" />
			</div>
			<Button onclick={generatePlan} disabled={loading} class="h-10 rounded-xl bg-[#00EB79] text-[#04110D] font-bold cursor-pointer">
				{#if loading}<Loader2 class="w-4 h-4 animate-spin mr-1" />{:else}<Sparkles class="w-4 h-4 mr-1" />{/if}
				প্ল্যান তৈরি করুন
			</Button>
		</CardContent>
	</Card>

	{#if plan}
		<Card class="rounded-3xl border-slate-200/80">
			<CardContent class="p-6 space-y-3">
				<Badge class="bg-violet-100 text-[#00EB79]"><Sparkles class="w-3 h-3 mr-1" /> {plan.days} দিনের কাস্টমাইজড প্ল্যান</Badge>
				<p class="text-sm text-slate-800 dark:text-slate-200 whitespace-pre-line leading-relaxed">{plan.summary}</p>
			</CardContent>
		</Card>

		{#if plan.suggested_products?.length > 0}
			<div class="space-y-3">
				<h2 class="text-base font-black text-slate-900 dark:text-white">রেডি-টু-কার্ট সাজেস্টেড ডিশসমূহ</h2>
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each plan.suggested_products as p}
						<Card class="rounded-2xl border-slate-200/80">
							<CardContent class="p-4 flex items-center justify-between gap-3">
								<div>
									<p class="text-sm font-bold text-slate-900 dark:text-white">{p.name}</p>
									<p class="text-[11px] text-slate-500">{p.merchant_name} · <b class="text-[#00EB79]">৳{p.price_bdt}</b></p>
								</div>
								<Button size="sm" onclick={() => addSuggested(p)} class="rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-bold cursor-pointer">
									<ShoppingBag class="w-3.5 h-3.5 mr-1" /> যোগ
								</Button>
							</CardContent>
						</Card>
					{/each}
				</div>
			</div>
		{/if}
	{/if}
	{/if}
</div>
