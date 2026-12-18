<script lang="ts">
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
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
				toast.success(t('ui_your_ai_meal_plan_has_been_generated'));
			} else {
				toast.error(res.error || (t('ui_please_log_in_to_generate_a_meal_plan')));
			}
		} finally {
			loading = false;
		}
	}

	function addSuggested(p: any) {
		const ok = cart.addItem(
			p.merchant_id,
			p.merchant_name || 'Kazi Kitchen',
			{ id: p.id, name: p.name, price: p.price_bdt },
			1,
			[],
			[],
			undefined,
			undefined,
			undefined,
			true
		);
		if (ok) toast.success(t('ui_added_to_cart_2', { p0: p.name }));
	}
</script>

<svelte:head>
	<title>{t('ui_ai_meal_planner_recipe_to_cart_kazi')}</title>
</svelte:head>

<div class="max-w-5xl mx-auto px-4 py-8 space-y-6">
	<div>
		<h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white flex items-center gap-2">
			<UtensilsCrossed class="w-7 h-7 text-[#00EB79]" />
			<span>{t('ui_ai_meal_planner_recipe_to_cart')}</span>
		</h1>
		<p class="text-xs text-slate-500 mt-1">
			{t('ui_set_your_budget_dietary_goals_ai_plans_you')}
		</p>
	</div>

	{#if !auth.isLoggedIn}
		<Card class="rounded-3xl border-slate-200/80 dark:border-slate-800">
			<CardContent class="p-12 text-center space-y-4">
				<LogIn class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
				<h3 class="font-bold text-slate-700 dark:text-slate-300">
					{t('ui_log_in_to_generate_meal_plan')}
				</h3>
				<p class="text-xs text-slate-400">
					{t('ui_please_sign_in_to_access_personalized_meal')}
				</p>
				<a href="/auth/login">
					<Button class="bg-[#00EB79] text-[#04110D] rounded-xl px-6 text-sm font-bold mt-2 cursor-pointer hover:bg-[#00d56c]">
						{t('ui_sign_in_2')}
					</Button>
				</a>
			</CardContent>
		</Card>
	{:else}
	<Card class="rounded-3xl border-violet-200 dark:border-violet-900 bg-violet-50/30 dark:bg-violet-950/20">
		<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3 items-end text-xs">
			<div>
				<label for="mp-goal" class="font-bold block mb-1">{t('ui_goal')}</label>
				<select id="mp-goal" bind:value={goal} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100">
					<option value="balanced">{t('ui_balanced_nutrition')}</option>
					<option value="weight_loss">{t('ui_weight_loss')}</option>
					<option value="high_protein">{t('ui_high_protein_fitness')}</option>
					<option value="family_feast">{t('ui_family_feast')}</option>
					<option value="budget_friendly">{t('ui_budget_friendly')}</option>
				</select>
			</div>
			<div>
				<label for="mp-diet" class="font-bold block mb-1">{t('ui_dietary_preference')}</label>
				<select id="mp-diet" bind:value={dietary} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100">
					<option value="halal">{t('ui_halal_regular')}</option>
					<option value="low_carb">{t('ui_low_carb')}</option>
					<option value="veg">{t('ui_vegetarian')}</option>
					<option value="spicy">{t('ui_spicy_bengali')}</option>
				</select>
			</div>
			<div>
				<label for="mp-days" class="font-bold block mb-1">{t('ui_days_1_7')}</label>
				<input id="mp-days" type="number" min="1" max="7" bind:value={days} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100" />
			</div>
			<div>
				<label for="mp-budget" class="font-bold block mb-1">{t('ui_total_budget_2')}</label>
				<input id="mp-budget" type="number" min="300" bind:value={budgetBdt} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100" />
			</div>
			<Button onclick={generatePlan} disabled={loading} class="h-10 rounded-xl bg-[#00EB79] text-[#04110D] font-bold cursor-pointer hover:bg-[#00d56c]">
				{#if loading}<Loader2 class="w-4 h-4 animate-spin mr-1" />{:else}<Sparkles class="w-4 h-4 mr-1" />{/if}
				{t('ui_generate_plan')}
			</Button>
		</CardContent>
	</Card>

	{#if plan}
		<Card class="rounded-3xl border-slate-200/80 dark:border-slate-800">
			<CardContent class="p-6 space-y-3">
				<Badge class="bg-violet-100 text-[#00EB79] font-bold"><Sparkles class="w-3 h-3 mr-1" /> {t('ui_day_customized_plan', { p0: plan.days })}</Badge>
				<p class="text-sm text-slate-800 dark:text-slate-200 whitespace-pre-line leading-relaxed">{plan.summary}</p>
			</CardContent>
		</Card>

		{#if plan.suggested_products?.length > 0}
			<div class="space-y-3">
				<h2 class="text-base font-black text-slate-900 dark:text-white">
					{t('ui_ready_to_cart_suggested_dishes')}
				</h2>
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each plan.suggested_products as p}
						<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800">
							<CardContent class="p-4 flex items-center justify-between gap-3">
								<div>
									<p class="text-sm font-bold text-slate-900 dark:text-white">{p.name}</p>
									<p class="text-[11px] text-slate-500">{p.merchant_name} · <b class="text-[#00EB79]">{i18n.formatPrice(p.price_bdt, 'BDT')}</b></p>
								</div>
								<Button size="sm" onclick={() => addSuggested(p)} class="rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-bold cursor-pointer hover:bg-[#00d56c]">
									<ShoppingBag class="w-3.5 h-3.5 mr-1" /> {t('ui_add_2')}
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
