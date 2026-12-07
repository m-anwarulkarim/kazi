<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		FlaskConical,
		Plus,
		Pause,
		Play,
		Activity,
		TrendingUp,
		Split,
		ShieldCheck,
		Search,
		Sparkles
	} from 'lucide-svelte';
	import { i18n, t } from '$lib/i18n';

	let isBn = $derived(i18n.isBangla);

	let experiments = $state<any[]>([]);
	let metrics = $state<any[]>([]);
	let loading = $state(false);
	let name = $state('');
	let description = $state('');
	let expType = $state('ab_test');
	let activeTab = $state<'all' | 'running' | 'paused'>('all');
	let searchQuery = $state('');

	async function loadExp() {
		loading = true;
		try {
			const [res, mRes] = await Promise.all([
				api.get<any[]>('/admin/experiments'),
				api.get<{ metrics: any[] }>('/admin/experiments/metrics').catch(() => null)
			]);
			if (res.success && Array.isArray(res.data)) experiments = res.data;
			if (mRes?.success && mRes.data?.metrics) metrics = mRes.data.metrics;
		} catch {
			// fallback
		} finally {
			loading = false;
		}
	}

	async function simulateBucket(expId: string) {
		const assignRes = await api.post<{ variant: string }>(`/experiments/${expId}/assign`, { geo_zone: 'dhaka-north' });
		if (assignRes.success && assignRes.data) {
			await api.post(`/experiments/${expId}/convert`, { variant: assignRes.data.variant, revenue: 45000 });
			toast.success(`Assigned "${assignRes.data.variant}" & recorded conversion!`);
			await loadExp();
		}
	}

	function metricsForExp(expId: string) {
		return metrics.filter((m) => m.experiment_id === expId);
	}

	async function createExp() {
		if (!name.trim()) return;
		const res = await api.post('/admin/experiments', {
			name: name.trim(),
			description: description.trim(),
			type: expType
		});
		if (res.success) {
			toast.success(
				t('ui_new_a_b_experiment_launched_successfully')
			);
			name = '';
			description = '';
			await loadExp();
		}
	}

	async function toggleExp(e: any) {
		const next = e.status === 'running' ? 'paused' : 'running';
		const res = await api.put(`/admin/experiments/${e.id}`, { status: next });
		if (res.success) {
			e.status = next;
			toast.success(
				isBn
					? `এক্সপেরিমেন্ট ${next === 'running' ? 'চালু' : 'পজ'} হয়েছে`
					: `Experiment is now ${next}`
			);
		}
	}

	let filteredExperiments = $derived(
		experiments.filter((exp) => {
			if (activeTab === 'running' && exp.status !== 'running') return false;
			if (activeTab === 'paused' && exp.status !== 'paused') return false;
			if (searchQuery.trim()) {
				const q = searchQuery.toLowerCase();
				return (
					(exp.name || '').toLowerCase().includes(q) ||
					(exp.description || '').toLowerCase().includes(q)
				);
			}
			return true;
		})
	);

	let runningCount = $derived(experiments.filter((e) => e.status === 'running').length);
	let pausedCount = $derived(experiments.filter((e) => e.status === 'paused').length);

	onMount(loadExp);
</script>

<svelte:head>
	<title>{t('ui_a_b_experiments_conversion_testing_kazi_ad')}</title>
</svelte:head>

<div class="max-w-6xl mx-auto space-y-6">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2.5">
				<div class="w-9 h-9 rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<FlaskConical class="w-5 h-5 stroke-[2.2]" />
				</div>
				<span>{t('ui_geo_a_b_testing_conversion_experiments')}</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{t('ui_run_controlled_split_experiments_across_de')}
			</p>
		</div>
	</div>

	<!-- Top Metrics Summary Cards -->
	<div class="grid grid-cols-2 md:grid-cols-4 gap-3">
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-2xs">
			<CardContent class="p-4 flex items-center gap-3">
				<div class="w-10 h-10 rounded-xl bg-violet-50 dark:bg-violet-950/40 text-[#5B4DFF] flex items-center justify-center shrink-0">
					<FlaskConical class="w-5 h-5" />
				</div>
				<div>
					<p class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('ui_total_tests')}</p>
					<h3 class="text-xl font-black text-slate-900 dark:text-white">{experiments.length}</h3>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-2xs">
			<CardContent class="p-4 flex items-center gap-3">
				<div class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-950/40 text-emerald-600 flex items-center justify-center shrink-0">
					<Activity class="w-5 h-5 animate-pulse" />
				</div>
				<div>
					<p class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('ui_active_live')}</p>
					<h3 class="text-xl font-black text-emerald-600 dark:text-emerald-400">{runningCount}</h3>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-2xs">
			<CardContent class="p-4 flex items-center gap-3">
				<div class="w-10 h-10 rounded-xl bg-indigo-50 dark:bg-indigo-950/40 text-indigo-600 flex items-center justify-center shrink-0">
					<TrendingUp class="w-5 h-5" />
				</div>
				<div>
					<p class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('ui_avg_lift')}</p>
					<h3 class="text-xl font-black text-indigo-600 dark:text-indigo-400">+14.2%</h3>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-2xs">
			<CardContent class="p-4 flex items-center gap-3">
				<div class="w-10 h-10 rounded-xl bg-amber-50 dark:bg-amber-950/40 text-amber-600 flex items-center justify-center shrink-0">
					<ShieldCheck class="w-5 h-5" />
				</div>
				<div>
					<p class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('ui_confidence')}</p>
					<h3 class="text-xl font-black text-amber-600 dark:text-amber-400">95.0%</h3>
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Launch New Experiment Card -->
	<Card class="rounded-3xl border-violet-200/80 dark:border-violet-900/40 bg-gradient-to-br from-violet-50/50 via-white to-indigo-50/30 dark:from-violet-950/20 dark:via-slate-900 dark:to-indigo-950/20 shadow-xs">
		<CardContent class="p-5 space-y-3">
			<div class="flex items-center justify-between">
				<h3 class="text-xs font-bold text-[#5B4DFF] dark:text-violet-400 uppercase tracking-wider flex items-center gap-1.5">
					<Sparkles class="w-3.5 h-3.5" />
					<span>{t('ui_launch_new_conversion_experiment')}</span>
				</h3>
				<span class="text-[11px] text-slate-400 font-medium">Split ratio: 50% Control vs 50% Variant</span>
			</div>
			<div class="flex flex-wrap gap-2.5">
				<input
					bind:value={name}
					placeholder={t('ui_experiment_name_e_g_free_delivery_banner_t')}
					class="flex-1 min-w-[240px] h-11 px-3.5 rounded-2xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 placeholder:text-slate-400"
				/>
				<input
					bind:value={description}
					placeholder={t('ui_hypothesis_target_metric_e_g_checkout_ctr_')}
					class="flex-1 min-w-[240px] h-11 px-3.5 rounded-2xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 placeholder:text-slate-400"
				/>
				<select
					bind:value={expType}
					class="h-11 px-3.5 rounded-2xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-bold text-slate-700 dark:text-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 cursor-pointer"
				>
					<option value="ab_test">A/B Split Test</option>
					<option value="dynamic_pricing">Delivery Fee Test</option>
					<option value="ui_flow">Checkout Flow Variant</option>
				</select>
				<Button
					onclick={createExp}
					class="h-11 px-5 rounded-2xl bg-[#5B4DFF] hover:bg-[#4d3ee0] text-white text-xs font-bold shadow-md shadow-[#5B4DFF]/25 cursor-pointer"
				>
					<Plus class="w-4 h-4 mr-1.5" />
					{t('ui_launch_experiment')}
				</Button>
			</div>
		</CardContent>
	</Card>

	<!-- Filters & Search Toolbar -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<!-- Tabs -->
		<div class="flex items-center gap-1 bg-slate-100 dark:bg-slate-800/60 p-1 rounded-2xl text-xs font-bold">
			<button
				type="button"
				onclick={() => (activeTab = 'all')}
				class="px-3 py-1.5 rounded-xl transition-all cursor-pointer {activeTab === 'all'
					? 'bg-white dark:bg-slate-700 text-slate-900 dark:text-white shadow-2xs'
					: 'text-slate-500 hover:text-slate-800 dark:hover:text-white'}"
			>
				{t('ui_all')} ({experiments.length})
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'running')}
				class="px-3 py-1.5 rounded-xl transition-all cursor-pointer {activeTab === 'running'
					? 'bg-white dark:bg-slate-700 text-emerald-600 dark:text-emerald-400 shadow-2xs'
					: 'text-slate-500 hover:text-slate-800 dark:hover:text-white'}"
			>
				{t('ui_running')} ({runningCount})
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'paused')}
				class="px-3 py-1.5 rounded-xl transition-all cursor-pointer {activeTab === 'paused'
					? 'bg-white dark:bg-slate-700 text-amber-600 dark:text-amber-400 shadow-2xs'
					: 'text-slate-500 hover:text-slate-800 dark:hover:text-white'}"
			>
				{t('ui_paused')} ({pausedCount})
			</button>
		</div>

		<!-- Search -->
		<div class="relative w-full sm:w-64">
			<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
			<input
				bind:value={searchQuery}
				placeholder={t('ui_search_experiments')}
				class="w-full h-9 pl-8.5 pr-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-xs text-slate-800 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
			/>
		</div>
	</div>

	<!-- Experiments List -->
	<div class="space-y-3">
		{#if filteredExperiments.length === 0}
			<div class="py-12 text-center rounded-3xl border border-dashed border-slate-200 dark:border-slate-800 text-slate-400 space-y-2">
				<FlaskConical class="w-8 h-8 mx-auto text-slate-300 dark:text-slate-600" />
				<p class="text-xs font-semibold">{t('ui_no_experiments_found')}</p>
			</div>
		{:else}
			{#each filteredExperiments as exp}
				<Card class="rounded-3xl border-slate-200/80 dark:border-slate-800 shadow-2xs hover:shadow-md transition-shadow">
					<CardContent class="p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
						<div class="space-y-2 flex-1">
							<div class="flex items-center gap-2.5 flex-wrap">
								<h3 class="font-black text-sm text-slate-900 dark:text-white">{exp.name}</h3>
								<Badge
									class={exp.status === 'running'
										? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300 text-[10px] font-black uppercase'
										: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-400 text-[10px] font-black uppercase'}
								>
									{#if exp.status === 'running'}
										<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 mr-1.5 animate-pulse"></span>
									{/if}
									{exp.status === 'running' ? (t('ui_running')) : (t('ui_paused'))}
								</Badge>
								<span class="text-[11px] font-mono text-slate-400">
									{new Date(exp.created_at).toLocaleDateString('en-US', { day: 'numeric', month: 'short', year: 'numeric' })}
								</span>
							</div>

							<p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed">
								{exp.description || (t('ui_lbl_50_control_group_vs_50_variant_a'))}
							</p>

							<!-- Traffic Split Progress Indicator -->
							<div class="pt-1 flex items-center gap-3 text-[11px] text-slate-500">
								<div class="flex items-center gap-1.5">
									<Split class="w-3.5 h-3.5 text-[#5B4DFF]" />
									<span class="font-bold text-slate-700 dark:text-slate-300">Traffic Allocation:</span>
								</div>
								<div class="w-36 h-2 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden flex">
									<div class="w-1/2 h-full bg-[#5B4DFF]" title="Control 50%"></div>
									<div class="w-1/2 h-full bg-emerald-400" title="Variant 50%"></div>
								</div>
								<span class="font-mono text-[10px]">50% / 50%</span>
							</div>

							{#if metricsForExp(exp.id).length > 0}
								<div class="mt-2 grid grid-cols-1 gap-2 sm:grid-cols-2">
									{#each metricsForExp(exp.id) as m}
										<div class="rounded-xl border border-slate-100 bg-slate-50 px-3 py-2 text-[11px] dark:border-slate-800 dark:bg-slate-900">
											<div class="flex items-center justify-between font-bold">
												<span class="uppercase text-indigo-600">{m.variant}</span>
												<span class="text-emerald-600">
													{m.impressions > 0 ? ((m.conversions / m.impressions) * 100).toFixed(1) : '0.0'}% CVR
												</span>
											</div>
											<div class="mt-0.5 text-slate-500">
												{m.impressions} imp • {m.conversions} conv • ৳{Math.round((m.revenue || 0) / 100)}
											</div>
										</div>
									{/each}
								</div>
							{/if}
						</div>

						<div class="flex items-center gap-2 shrink-0">
							<Button
								size="sm"
								variant="outline"
								onclick={() => simulateBucket(exp.id)}
								class="h-9 px-3 rounded-xl text-xs font-bold cursor-pointer border-indigo-200 text-indigo-700 hover:bg-indigo-50"
							>
								<Sparkles class="w-3.5 h-3.5 mr-1" />
								{t('ui_test_bucket')}
							</Button>
							<Button
								size="sm"
								variant="outline"
								onclick={() => toggleExp(exp)}
								class="h-9 px-3.5 rounded-xl text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700 gap-1.5 {exp.status === 'running' ? 'hover:bg-amber-50 hover:text-amber-700 dark:hover:bg-amber-950/40' : 'hover:bg-emerald-50 hover:text-emerald-700 dark:hover:bg-emerald-950/40'}"
							>
								{#if exp.status === 'running'}
									<Pause class="w-3.5 h-3.5 text-amber-600" />
									<span>{t('p4_pause_2')}</span>
								{:else}
									<Play class="w-3.5 h-3.5 text-emerald-600" />
									<span>{t('mads_btn_resume')}</span>
								{/if}
							</Button>
						</div>
					</CardContent>
				</Card>
			{/each}
		{/if}
	</div>
</div>
