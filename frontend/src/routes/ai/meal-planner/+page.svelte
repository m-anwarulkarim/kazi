<script lang="ts">
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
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
			const res = await api.post('/ai/meal-plan', { goal, days, budget_bdt: budgetBdt, dietary, lang: i18n.isBangla ? 'bn' : 'en' });
			if (res.success) {
				plan = res.data;
				toast.success(i18n.isBangla ? 'আপনার AI মিল প্ল্যান তৈরি হয়েছে!' : 'Your AI meal plan has been generated!');
			} else {
				toast.error(res.error || (i18n.isBangla ? 'মিল প্ল্যান তৈরি করতে লগইন করুন' : 'Please log in to generate a meal plan'));
			}
		} finally {
			loading = false;
		}
	}

	function addSuggested(p: any) {
		cart.addItem(p.merchant_id, p.merchant_name || 'Kazi Kitchen', { id: p.id, name: p.name, price: p.price_bdt }, 1, []);
		toast.success(i18n.isBangla ? `"${p.name}" কার্টে যোগ হয়েছে!` : `"${p.name}" added to cart!`);
	}
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'AI মিল প্ল্যানার ও রেসিপি-টু-কার্ট | KAZI' : 'AI Meal Planner & Recipe-to-Cart | KAZI'}</title>
</svelte:head>

<div class="max-w-5xl mx-auto px-4 py-8 space-y-6">
	<div>
		<h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white flex items-center gap-2">
			<UtensilsCrossed class="w-7 h-7 text-[#00EB79]" />
			<span>{i18n.isBangla ? 'AI মিল প্ল্যানার (Recipe-to-Cart)' : 'AI Meal Planner (Recipe-to-Cart)'}</span>
		</h1>
		<p class="text-xs text-slate-500 mt-1">
			{i18n.isBangla ? 'আপনার বাজেট ও ডায়েট লক্ষ্য দিন — AI পুরো সপ্তাহের মিল প্ল্যান ও এক-ক্লিক কার্ট সাজিয়ে দেবে' : 'Set your budget & dietary goals — AI plans your week and builds your one-click cart'}
		</p>
	</div>

	{#if !auth.isLoggedIn}
		<Card class="rounded-3xl border-slate-200/80 dark:border-slate-800">
			<CardContent class="p-12 text-center space-y-4">
				<LogIn class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
				<h3 class="font-bold text-slate-700 dark:text-slate-300">
					{i18n.isBangla ? 'মিল প্ল্যান তৈরি করতে লগইন করুন' : 'Log in to Generate Meal Plan'}
				</h3>
				<p class="text-xs text-slate-400">
					{i18n.isBangla ? 'AI মিল প্ল্যানার ও রেসিপি-টু-কার্ট সুবিধা ব্যবহার করতে আগে লগইন করুন' : 'Please sign in to access personalized meal plans and automated recipe carts'}
				</p>
				<a href="/auth/login">
					<Button class="bg-[#00EB79] text-[#04110D] rounded-xl px-6 text-sm font-bold mt-2 cursor-pointer hover:bg-[#00d56c]">
						{i18n.isBangla ? 'লগইন করুন' : 'Sign In'}
					</Button>
				</a>
			</CardContent>
		</Card>
	{:else}
	<Card class="rounded-3xl border-violet-200 dark:border-violet-900 bg-violet-50/30 dark:bg-violet-950/20">
		<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3 items-end text-xs">
			<div>
				<label for="mp-goal" class="font-bold block mb-1">{i18n.isBangla ? 'লক্ষ্য' : 'Goal'}</label>
				<select id="mp-goal" bind:value={goal} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100">
					<option value="balanced">{i18n.isBangla ? 'সুষম খাবার' : 'Balanced Nutrition'}</option>
					<option value="weight_loss">{i18n.isBangla ? 'ওজন কমানো' : 'Weight Loss'}</option>
					<option value="high_protein">{i18n.isBangla ? 'হাই প্রোটিন / ফিটনেস' : 'High Protein / Fitness'}</option>
					<option value="family_feast">{i18n.isBangla ? 'ফ্যামিলি ফিস্ট' : 'Family Feast'}</option>
					<option value="budget_friendly">{i18n.isBangla ? 'সাশ্রয়ী স্টুডেন্ট' : 'Budget Friendly'}</option>
				</select>
			</div>
			<div>
				<label for="mp-diet" class="font-bold block mb-1">{i18n.isBangla ? 'ডায়েট পছন্দ' : 'Dietary Preference'}</label>
				<select id="mp-diet" bind:value={dietary} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100">
					<option value="halal">{i18n.isBangla ? 'হালাল নরমাল' : 'Halal Regular'}</option>
					<option value="low_carb">{i18n.isBangla ? 'লো-কার্ব' : 'Low Carb'}</option>
					<option value="veg">{i18n.isBangla ? 'ভেজিটেরিয়ান' : 'Vegetarian'}</option>
					<option value="spicy">{i18n.isBangla ? 'স্পাইসি বাঙালি' : 'Spicy Bengali'}</option>
				</select>
			</div>
			<div>
				<label for="mp-days" class="font-bold block mb-1">{i18n.isBangla ? 'দিন সংখ্যা (১-৭)' : 'Days (1-7)'}</label>
				<input id="mp-days" type="number" min="1" max="7" bind:value={days} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100" />
			</div>
			<div>
				<label for="mp-budget" class="font-bold block mb-1">{i18n.isBangla ? 'মোট বাজেট (৳)' : 'Total Budget (৳)'}</label>
				<input id="mp-budget" type="number" min="300" bind:value={budgetBdt} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100" />
			</div>
			<Button onclick={generatePlan} disabled={loading} class="h-10 rounded-xl bg-[#00EB79] text-[#04110D] font-bold cursor-pointer hover:bg-[#00d56c]">
				{#if loading}<Loader2 class="w-4 h-4 animate-spin mr-1" />{:else}<Sparkles class="w-4 h-4 mr-1" />{/if}
				{i18n.isBangla ? 'প্ল্যান তৈরি করুন' : 'Generate Plan'}
			</Button>
		</CardContent>
	</Card>

	{#if plan}
		<Card class="rounded-3xl border-slate-200/80 dark:border-slate-800">
			<CardContent class="p-6 space-y-3">
				<Badge class="bg-violet-100 text-[#00EB79] font-bold"><Sparkles class="w-3 h-3 mr-1" /> {i18n.isBangla ? `${plan.days} দিনের কাস্টমাইজড প্ল্যান` : `${plan.days}-Day Customized Plan`}</Badge>
				<p class="text-sm text-slate-800 dark:text-slate-200 whitespace-pre-line leading-relaxed">{plan.summary}</p>
			</CardContent>
		</Card>

		{#if plan.suggested_products?.length > 0}
			<div class="space-y-3">
				<h2 class="text-base font-black text-slate-900 dark:text-white">
					{i18n.isBangla ? 'রেডি-টু-কার্ট সাজেস্টেড ডিশসমূহ' : 'Ready-to-Cart Suggested Dishes'}
				</h2>
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each plan.suggested_products as p}
						<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800">
							<CardContent class="p-4 flex items-center justify-between gap-3">
								<div>
									<p class="text-sm font-bold text-slate-900 dark:text-white">{p.name}</p>
									<p class="text-[11px] text-slate-500">{p.merchant_name} · <b class="text-[#00EB79]">৳{p.price_bdt}</b></p>
								</div>
								<Button size="sm" onclick={() => addSuggested(p)} class="rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-bold cursor-pointer hover:bg-[#00d56c]">
									<ShoppingBag class="w-3.5 h-3.5 mr-1" /> {i18n.isBangla ? 'যোগ' : 'Add'}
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
