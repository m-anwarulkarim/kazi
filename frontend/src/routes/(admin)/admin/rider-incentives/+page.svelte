<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Trophy,
		Plus,
		RefreshCw,
		Target,
		Users,
		CheckCircle2,
		Sparkles,
		Flame,
		Clock,
		TrendingUp,
		Gift,
		MapPin,
		Calendar,
		Search,
		Eye,
		Edit3,
		Trash2,
		X,
		Check,
		AlertTriangle,
		Bike,
		SlidersHorizontal
	} from 'lucide-svelte';

	interface IncentiveRule {
		id: string;
		name: string;
		description?: string;
		city_id?: string;
		city_name?: string;
		incentive_type: string;
		target_value: number;
		bonus_amount: number; // in paisa
		currency: string;
		period: 'daily' | 'weekly' | 'monthly';
		peak_start_hour?: number;
		peak_end_hour?: number;
		min_rating?: number;
		zone_id?: string;
		is_active: boolean;
		starts_at?: string;
		ends_at?: string;
		created_at: string;
		updated_at: string;
		participants_count: number;
		completed_count: number;
		claimed_count: number;
		total_bonus_paid: number;
	}

	interface IncentiveKPIs {
		active_campaigns: number;
		total_riders_participating: number;
		total_quests_completed: number;
		total_bonus_paid: number;
	}

	interface OverviewResponse {
		rules: IncentiveRule[];
		kpis: IncentiveKPIs;
	}

	interface Participant {
		id: string;
		driver_id: string;
		driver_name: string;
		driver_phone: string;
		vehicle_type: string;
		period_date: string;
		current_value: number;
		target_value: number;
		progress_pct: number;
		is_completed: boolean;
		bonus_paid: boolean;
		completed_at?: string;
		created_at: string;
	}

	// State
	let rules = $state<IncentiveRule[]>([]);
	let kpis = $state<IncentiveKPIs>({
		active_campaigns: 0,
		total_riders_participating: 0,
		total_quests_completed: 0,
		total_bonus_paid: 0
	});
	let loading = $state(true);
	let refreshing = $state(false);
	let saving = $state(false);
	let deleting = $state(false);
	let togglingId = $state<string | null>(null);

	// Filters & Search
	type FilterTab = 'all' | 'daily' | 'weekly' | 'monthly' | 'active' | 'paused';
	let selectedTab = $state<FilterTab>('all');
	let searchQuery = $state('');

	// Create / Edit Modal State
	let formModalOpen = $state(false);
	let editingRule = $state<IncentiveRule | null>(null);
	let form = $state({
		name: '',
		description: '',
		incentive_type: 'delivery_count',
		target_value: 10,
		bonus_taka: 250,
		period: 'daily',
		peak_start_hour: 18,
		peak_end_hour: 22,
		min_rating: 4.8,
		is_active: true,
		starts_at: '',
		ends_at: ''
	});

	// Participants Modal State
	let participantsModalOpen = $state(false);
	let selectedRuleForParticipants = $state<IncentiveRule | null>(null);
	let participants = $state<Participant[]>([]);
	let loadingParticipants = $state(false);

	// Delete Modal State
	let deleteModalOpen = $state(false);
	let ruleToDelete = $state<IncentiveRule | null>(null);

	const INCENTIVE_TYPES = [
		{ value: 'delivery_count', labelBn: 'ডেলিভারি টার্গেট', labelEn: 'Delivery Target', icon: Target },
		{ value: 'peak_hour', labelBn: 'পিক আওয়ার বুস্ট', labelEn: 'Peak Hour Boost', icon: Clock },
		{ value: 'earnings_target', labelBn: 'আর্নিংস টার্গেট', labelEn: 'Earnings Goal', icon: TrendingUp },
		{ value: 'streak', labelBn: 'স্ট্রিক বোনাস', labelEn: 'Streak Bonus', icon: Flame },
		{ value: 'rating_bonus', labelBn: 'হাই রেটিং বোনাস', labelEn: 'Rating Streak', icon: Trophy }
	];

	function getTypeConfig(type: string) {
		const found = INCENTIVE_TYPES.find((t) => t.value === type);
		return found || { value: type, labelBn: type, labelEn: type, icon: Sparkles };
	}

	function formatMoney(paisa: number): string {
		const taka = Math.round(paisa / 100);
		return `৳${taka.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}`;
	}

	function formatHour(h?: number): string {
		if (h == null) return '';
		const normalized = ((h % 24) + 24) % 24;
		const suffix = normalized >= 12 ? 'PM' : 'AM';
		const h12 = normalized % 12 === 0 ? 12 : normalized % 12;
		const str = `${h12}:00`;
		return `${i18n.isBangla ? formatNumber(str) : str} ${suffix}`;
	}

	function formatShortDate(iso?: string): string {
		if (!iso) return '';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '';
		return d.toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			day: 'numeric',
			month: 'short',
			year: 'numeric'
		});
	}

	// Filtered rules
	let filteredRules = $derived(
		rules.filter((r) => {
			if (selectedTab === 'active' && !r.is_active) return false;
			if (selectedTab === 'paused' && r.is_active) return false;
			if (selectedTab === 'daily' && r.period !== 'daily') return false;
			if (selectedTab === 'weekly' && r.period !== 'weekly') return false;
			if (selectedTab === 'monthly' && r.period !== 'monthly') return false;

			if (searchQuery.trim()) {
				const q = searchQuery.toLowerCase().trim();
				const matchName = r.name.toLowerCase().includes(q);
				const matchDesc = (r.description || '').toLowerCase().includes(q);
				if (!matchName && !matchDesc) return false;
			}
			return true;
		})
	);

	async function loadData(silent = false) {
		if (!silent) refreshing = true;
		try {
			const res = await api.get<OverviewResponse>('/admin/rider-incentives');
			if (res.success && res.data) {
				rules = res.data.rules || [];
				kpis = res.data.kpis || kpis;
			}
		} catch (err: any) {
			toast.error(
				t('failed_to_load_incentive_data')
			);
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	async function toggleActive(rule: IncentiveRule) {
		togglingId = rule.id;
		try {
			const res = await api.patch<{ id: string; is_active: boolean }>(
				`/admin/rider-incentives/${rule.id}/toggle`,
				{}
			);
			if (res.success) {
				rule.is_active = res.data?.is_active ?? !rule.is_active;
				if (rule.is_active) {
					kpis.active_campaigns++;
				} else {
					kpis.active_campaigns = Math.max(0, kpis.active_campaigns - 1);
				}
				toast.success(
					res.message ||
						(i18n.isBangla
							? rule.is_active ? 'ইনসেন্টিভ সক্রিয় করা হয়েছে' : 'ইনসেন্টিভ স্থগিত করা হয়েছে'
							: rule.is_active ? 'Incentive activated' : 'Incentive paused')
				);
			} else {
				toast.error(res.message || 'Action failed');
			}
		} catch {
			toast.error(t('status_toggle_failed'));
		} finally {
			togglingId = null;
		}
	}

	function openCreateModal() {
		editingRule = null;
		form = {
			name: '',
			description: '',
			incentive_type: 'delivery_count',
			target_value: 10,
			bonus_taka: 250,
			period: 'daily',
			peak_start_hour: 18,
			peak_end_hour: 22,
			min_rating: 4.8,
			is_active: true,
			starts_at: '',
			ends_at: ''
		};
		formModalOpen = true;
	}

	function openEditModal(rule: IncentiveRule) {
		editingRule = rule;
		form = {
			name: rule.name,
			description: rule.description || '',
			incentive_type: rule.incentive_type,
			target_value: rule.target_value,
			bonus_taka: Math.round(rule.bonus_amount / 100),
			period: rule.period,
			peak_start_hour: rule.peak_start_hour ?? 18,
			peak_end_hour: rule.peak_end_hour ?? 22,
			min_rating: rule.min_rating ?? 4.8,
			is_active: rule.is_active,
			starts_at: rule.starts_at ? rule.starts_at.slice(0, 10) : '',
			ends_at: rule.ends_at ? rule.ends_at.slice(0, 10) : ''
		};
		formModalOpen = true;
	}

	async function saveRule() {
		if (!form.name.trim()) {
			toast.error(t('please_enter_challenge_name'));
			return;
		}
		if (form.target_value <= 0) {
			toast.error(t('target_must_be_0'));
			return;
		}
		if (form.bonus_taka <= 0) {
			toast.error(t('bonus_amount_must_be_0'));
			return;
		}

		saving = true;
		try {
			const payload: any = {
				name: form.name.trim(),
				description: form.description.trim() ? form.description.trim() : null,
				incentive_type: form.incentive_type,
				target_value: Number(form.target_value),
				bonus_amount: Number(form.bonus_taka) * 100, // convert to paisa
				period: form.period,
				is_active: form.is_active
			};

			if (form.incentive_type === 'peak_hour') {
				payload.peak_start_hour = Number(form.peak_start_hour);
				payload.peak_end_hour = Number(form.peak_end_hour);
			}
			if (form.incentive_type === 'rating_bonus') {
				payload.min_rating = Number(form.min_rating);
			}
			if (form.starts_at) {
				payload.starts_at = new Date(form.starts_at).toISOString();
			}
			if (form.ends_at) {
				payload.ends_at = new Date(form.ends_at).toISOString();
			}

			if (editingRule) {
				// Update
				const res = await api.put<IncentiveRule>(
					`/admin/rider-incentives/${editingRule.id}`,
					payload
				);
				if (res.success) {
					toast.success(
						t('incentive_updated_successfully')
					);
					formModalOpen = false;
					await loadData(true);
				} else {
					toast.error(res.message || 'Update failed');
				}
			} else {
				// Create
				const res = await api.post<IncentiveRule>(
					'/admin/rider-incentives',
					payload
				);
				if (res.success) {
					toast.success(
						t('new_incentive_created_successfully')
					);
					formModalOpen = false;
					await loadData(true);
				} else {
					toast.error(res.message || 'Creation failed');
				}
			}
		} catch (err: any) {
			toast.error(err.message || 'Server error');
		} finally {
			saving = false;
		}
	}

	async function openParticipantsModal(rule: IncentiveRule) {
		selectedRuleForParticipants = rule;
		participants = [];
		participantsModalOpen = true;
		loadingParticipants = true;
		try {
			const res = await api.get<Participant[]>(
				`/admin/rider-incentives/${rule.id}/participants`
			);
			if (res.success && Array.isArray(res.data)) {
				participants = res.data;
			}
		} catch {
			toast.error(
				t('failed_to_load_participants')
			);
		} finally {
			loadingParticipants = false;
		}
	}

	function confirmDelete(rule: IncentiveRule) {
		ruleToDelete = rule;
		deleteModalOpen = true;
	}

	async function deleteRule() {
		if (!ruleToDelete) return;
		deleting = true;
		try {
			const res = await api.delete(`/admin/rider-incentives/${ruleToDelete.id}`);
			if (res.success) {
				toast.success(
					t('incentive_rule_deleted')
				);
				deleteModalOpen = false;
				ruleToDelete = null;
				await loadData(true);
			} else {
				toast.error(res.message || 'Delete failed');
			}
		} catch {
			toast.error(t('failed_to_delete_rule'));
		} finally {
			deleting = false;
		}
	}

	onMount(() => {
		loadData(true);
	});
</script>

<svelte:head>
	<title>{t('rider_incentives_control')} | Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-12">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200">
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-amber-500/10 text-amber-600 flex items-center justify-center">
					<Trophy class="w-5 h-5" />
				</div>
				<span>{t('rider_incentives_quests_control')}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{t('create_monitor_and_control_targetbased_delivery_qu')}
			</p>
		</div>

		<div class="flex items-center gap-2.5">
			<Button
				variant="outline"
				size="sm"
				onclick={() => loadData(false)}
				disabled={refreshing || loading}
				class="h-10 rounded-xl border-slate-200 text-xs font-bold gap-2 text-slate-700 bg-white hover:bg-slate-50 cursor-pointer"
			>
				<RefreshCw class="w-4 h-4 text-slate-500 {refreshing ? 'animate-spin' : ''}" />
				<span>{t('refresh')}</span>
			</Button>

			<Button
				onclick={openCreateModal}
				class="h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold gap-2 px-4 shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
			>
				<Plus class="w-4 h-4" />
				<span>{t('new_incentive')}</span>
			</Button>
		</div>
	</div>

	<!-- 4 KPI Overview Cards -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('mads_stat_active')}
				</span>
				<div class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<Sparkles class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl font-black text-slate-900 font-mono">
				{formatNumber(kpis.active_campaigns)}
			</div>
			<p class="text-[11px] text-slate-400 mt-1">
				{t('live_quests_running')}
			</p>
		</div>

		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('riders_engaged')}
				</span>
				<div class="w-7 h-7 rounded-lg bg-blue-50 text-blue-600 flex items-center justify-center">
					<Users class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl font-black text-slate-900 font-mono">
				{formatNumber(kpis.total_riders_participating)}
			</div>
			<p class="text-[11px] text-slate-400 mt-1">
				{t('pursuing_active_targets')}
			</p>
		</div>

		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('quests_completed')}
				</span>
				<div class="w-7 h-7 rounded-lg bg-amber-50 text-amber-600 flex items-center justify-center">
					<CheckCircle2 class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl font-black text-amber-600 font-mono">
				{formatNumber(kpis.total_quests_completed)}
			</div>
			<p class="text-[11px] text-slate-400 mt-1">
				{t('targets_achieved')}
			</p>
		</div>

		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('total_bonus_paid')}
				</span>
				<div class="w-7 h-7 rounded-lg bg-indigo-50 text-indigo-600 flex items-center justify-center">
					<Trophy class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl font-black text-[#5B4DFF] font-mono">
				{formatMoney(kpis.total_bonus_paid)}
			</div>
			<p class="text-[11px] text-slate-400 mt-1">
				{t('disbursed_to_drivers')}
			</p>
		</div>
	</div>

	<!-- Controls Toolbar (Filters + Search) -->
	<div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3 bg-white p-3 rounded-2xl border border-slate-200/80 shadow-xs">
		<!-- Tabs -->
		<div class="flex items-center gap-1.5 overflow-x-auto pb-1 sm:pb-0 scrollbar-none">
			{#each [
				{ id: 'all', labelBn: 'সব', labelEn: 'All', count: rules.length },
				{ id: 'daily', labelBn: 'দৈনিক', labelEn: 'Daily', count: rules.filter((r) => r.period === 'daily').length },
				{ id: 'weekly', labelBn: 'সাপ্তাহিক', labelEn: 'Weekly', count: rules.filter((r) => r.period === 'weekly').length },
				{ id: 'monthly', labelBn: 'মাসিক', labelEn: 'Monthly', count: rules.filter((r) => r.period === 'monthly').length },
				{ id: 'active', labelBn: 'সক্রিয়', labelEn: 'Active', count: rules.filter((r) => r.is_active).length },
				{ id: 'paused', labelBn: 'স্থগিত', labelEn: 'Paused', count: rules.filter((r) => !r.is_active).length }
			] as tab}
				<button
					type="button"
					onclick={() => (selectedTab = tab.id as FilterTab)}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5 shrink-0 {selectedTab === tab.id
						? 'bg-[#5B4DFF] text-white shadow-xs'
						: 'bg-slate-50 text-slate-600 hover:bg-slate-100'}"
				>
					<span>{i18n.isBangla ? tab.labelBn : tab.labelEn}</span>
					<span class="px-1.5 py-0.2 rounded-md text-[10px] font-mono {selectedTab === tab.id ? 'bg-white/20 text-white' : 'bg-slate-200/70 text-slate-600'}">
						{formatNumber(tab.count)}
					</span>
				</button>
			{/each}
		</div>

		<!-- Search -->
		<div class="relative w-full sm:w-64">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder={t('search_challenges')}
				class="w-full pl-9 pr-3 py-1.5 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20"
			/>
		</div>
	</div>

	<!-- Incentive Rules List -->
	{#if loading}
		<div class="flex items-center justify-center py-24">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if filteredRules.length === 0}
		<div class="bg-white rounded-2xl border border-slate-200/80 p-16 text-center shadow-xs">
			<Trophy class="w-12 h-12 text-slate-300 mx-auto mb-3" />
			<p class="text-base font-bold text-slate-700">
				{t('no_incentive_rules_found')}
			</p>
			<p class="text-xs text-slate-400 mt-1 max-w-sm mx-auto">
				{t('click_the_new_incentive_button_above_to_launch_you')}
			</p>
			<div class="pt-4">
				<Button onclick={openCreateModal} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold rounded-xl">
					<Plus class="w-4 h-4 mr-1.5" />
					<span>{t('create_first_incentive')}</span>
				</Button>
			</div>
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
			{#each filteredRules as rule (rule.id)}
				{@const typeInfo = getTypeConfig(rule.incentive_type)}
				{@const TypeIcon = typeInfo.icon}
				<div class="bg-white rounded-2xl border border-slate-200/80 p-5 shadow-xs flex flex-col justify-between gap-4 transition-all hover:border-slate-300">
					<!-- Top Row: Badge, Title & Status Toggle -->
					<div class="space-y-3">
						<div class="flex items-start justify-between gap-3">
							<div class="flex items-start gap-3">
								<div class="w-10 h-10 rounded-xl {rule.is_active ? 'bg-[#5B4DFF]/10 text-[#5B4DFF]' : 'bg-slate-100 text-slate-400'} flex items-center justify-center shrink-0">
									<TypeIcon class="w-5 h-5" />
								</div>
								<div>
									<div class="flex items-center gap-2 flex-wrap">
										<h3 class="text-base font-bold text-slate-900 leading-snug">
											{rule.name}
										</h3>
										<Badge class="{rule.is_active ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-500'} text-[10px] font-bold">
											{rule.is_active ? (t('active')) : (t('mads_status_paused'))}
										</Badge>
										<Badge variant="outline" class="text-[10px] font-medium text-slate-600 bg-slate-50">
											{i18n.isBangla
												? rule.period === 'daily' ? 'দৈনিক' : rule.period === 'weekly' ? 'সাপ্তাহিক' : 'মাসিক'
												: rule.period.toUpperCase()}
										</Badge>
									</div>
									{#if rule.description}
										<p class="text-xs text-slate-500 mt-1 line-clamp-2">
											{rule.description}
										</p>
									{/if}
								</div>
							</div>

							<!-- Active Switch -->
							<div class="flex items-center gap-1.5 shrink-0" title={t('toggle_active_status')}>
								<Switch
									checked={rule.is_active}
									onCheckedChange={() => toggleActive(rule)}
									disabled={togglingId === rule.id}
								/>
							</div>
						</div>

						<!-- Target & Bonus Highlights -->
						<div class="grid grid-cols-2 gap-2 bg-slate-50/80 rounded-xl p-3 border border-slate-100">
							<div>
								<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">
									{t('target_goal')}
								</span>
								<span class="text-sm font-black text-slate-800 font-mono mt-0.5 inline-block">
									{formatNumber(rule.target_value)}
									<span class="text-xs font-semibold text-slate-500">
										{rule.incentive_type === 'earnings_target' ? '৳' : (t('jobs'))}
									</span>
								</span>
							</div>

							<div>
								<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">
									{t('reward_bonus')}
								</span>
								<span class="text-sm font-black text-emerald-600 font-mono mt-0.5 inline-block">
									{formatMoney(rule.bonus_amount)}
								</span>
							</div>
						</div>

						<!-- Extra Parameters (Peak window / Validity) -->
						<div class="flex flex-wrap items-center gap-2 pt-1 text-[11px] text-slate-500 font-medium">
							{#if rule.incentive_type === 'peak_hour' && rule.peak_start_hour != null && rule.peak_end_hour != null}
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-amber-50 text-amber-700 border border-amber-200/80 font-semibold">
									<Clock class="w-3 h-3" />
									<span>{formatHour(rule.peak_start_hour)} – {formatHour(rule.peak_end_hour)}</span>
								</span>
							{/if}
							{#if rule.city_name}
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-slate-100 text-slate-600">
									<MapPin class="w-3 h-3" />
									<span>{rule.city_name}</span>
								</span>
							{/if}
							{#if rule.ends_at}
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-slate-100 text-slate-600">
									<Calendar class="w-3 h-3" />
									<span>{t('ends')} {formatShortDate(rule.ends_at)}</span>
								</span>
							{/if}
						</div>
					</div>

					<!-- Bottom Row: Real-time Stats & Actions -->
					<div class="pt-3 border-t border-slate-100 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
						<!-- Mini Stats Pill -->
						<div class="flex items-center gap-3 text-xs text-slate-600">
							<span title={t('riders_engaged_67')} class="flex items-center gap-1">
								<Users class="w-3.5 h-3.5 text-blue-500" />
								<strong class="font-mono">{formatNumber(rule.participants_count)}</strong>
								<span class="text-[11px] text-slate-400">{t('riders_68')}</span>
							</span>
							<span class="text-slate-300">•</span>
							<span title={t('achieved_target')} class="flex items-center gap-1">
								<CheckCircle2 class="w-3.5 h-3.5 text-emerald-500" />
								<strong class="font-mono text-emerald-600">{formatNumber(rule.completed_count)}</strong>
								<span class="text-[11px] text-slate-400">{t('done')}</span>
							</span>
							<span class="text-slate-300">•</span>
							<span title={t('disbursed_bonus')}>
								<strong class="font-mono text-[#5B4DFF]">{formatMoney(rule.total_bonus_paid)}</strong>
							</span>
						</div>

						<!-- Action Buttons -->
						<div class="flex items-center gap-1.5 self-end sm:self-auto">
							<Button
								variant="outline"
								size="sm"
								onclick={() => openParticipantsModal(rule)}
								class="h-8 rounded-lg text-xs font-bold gap-1.5 border-slate-200 text-slate-700 hover:bg-slate-50 cursor-pointer"
								title={t('view_rider_progress')}
							>
								<Eye class="w-3.5 h-3.5 text-slate-500" />
								<span>{t('riders')}</span>
							</Button>

							<Button
								variant="outline"
								size="sm"
								onclick={() => openEditModal(rule)}
								class="h-8 w-8 p-0 rounded-lg border-slate-200 text-slate-600 hover:text-[#5B4DFF] hover:bg-indigo-50 cursor-pointer"
								title={t('edit')}
							>
								<Edit3 class="w-3.5 h-3.5" />
							</Button>

							<Button
								variant="outline"
								size="sm"
								onclick={() => confirmDelete(rule)}
								class="h-8 w-8 p-0 rounded-lg border-rose-200 text-rose-500 hover:bg-rose-50 hover:text-rose-600 cursor-pointer"
								title={t('delete')}
							>
								<Trash2 class="w-3.5 h-3.5" />
							</Button>
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<!-- ========================================================================= -->
<!-- Create / Edit Modal -->
<!-- ========================================================================= -->
{#if formModalOpen}
	<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4 overflow-y-auto">
		<div class="bg-white rounded-3xl max-w-xl w-full shadow-2xl border border-slate-200 overflow-hidden animate-in fade-in zoom-in-95 duration-150 my-8">
			<!-- Header -->
			<div class="px-6 py-4.5 bg-slate-50 border-b border-slate-200/80 flex items-center justify-between">
				<div class="flex items-center gap-2.5">
					<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
						<Trophy class="w-4 h-4" />
					</div>
					<div>
						<h2 class="text-base font-black text-slate-900">
							{editingRule
								? (t('edit_incentive_challenge'))
								: (t('create_new_incentive_challenge'))}
						</h2>
						<p class="text-[11px] text-slate-500">
							{t('set_automated_rules_for_performance_bonuses')}
						</p>
					</div>
				</div>

				<button
					type="button"
					onclick={() => (formModalOpen = false)}
					class="w-8 h-8 rounded-xl text-slate-400 hover:text-slate-600 hover:bg-slate-200/60 flex items-center justify-center cursor-pointer transition-colors"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Form Body -->
			<div class="p-6 space-y-4.5 max-h-[75vh] overflow-y-auto">
				<!-- Name -->
				<div class="space-y-1">
					<label class="text-xs font-bold text-slate-700">
						{t('challenge_name')} <span class="text-rose-500">*</span>
					</label>
					<Input
						type="text"
						bind:value={form.name}
						placeholder={t('eg_friday_evening_mega_quest')}
						class="rounded-xl h-10 text-xs"
					/>
				</div>

				<!-- Description -->
				<div class="space-y-1">
					<label class="text-xs font-bold text-slate-700">
						{t('description_visible_to_riders')}
					</label>
					<textarea
						bind:value={form.description}
						rows="2"
						placeholder={t('short_description_for_drivers')}
						class="w-full rounded-xl border border-slate-200 px-3 py-2 text-xs font-medium focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 resize-none"
					></textarea>
				</div>

				<!-- Incentive Type & Period -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div class="space-y-1">
						<label class="text-xs font-bold text-slate-700">
							{t('incentive_type')} <span class="text-rose-500">*</span>
						</label>
						<select
							bind:value={form.incentive_type}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs font-semibold bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20"
						>
							{#each INCENTIVE_TYPES as it}
								<option value={it.value}>{i18n.isBangla ? it.labelBn : it.labelEn}</option>
							{/each}
						</select>
					</div>

					<div class="space-y-1">
						<label class="text-xs font-bold text-slate-700">
							{t('recurrence_period')} <span class="text-rose-500">*</span>
						</label>
						<select
							bind:value={form.period}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs font-semibold bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20"
						>
							<option value="daily">{t('daily_resets_midnight')}</option>
							<option value="weekly">{t('weekly_resets_sunday')}</option>
							<option value="monthly">{t('monthly')}</option>
						</select>
					</div>
				</div>

				<!-- Target Value & Bonus Amount -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div class="space-y-1">
						<label class="text-xs font-bold text-slate-700">
							{t('target_goal')} <span class="text-rose-500">*</span>
						</label>
						<div class="relative">
							<Input
								type="number"
								min="1"
								bind:value={form.target_value}
								class="rounded-xl h-10 text-xs font-mono font-bold pr-16"
							/>
							<span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs font-medium text-slate-400">
								{form.incentive_type === 'earnings_target' ? 'BDT' : (t('jobs'))}
							</span>
						</div>
					</div>

					<div class="space-y-1">
						<label class="text-xs font-bold text-slate-700">
							{t('bonus_amount_bdt')} <span class="text-rose-500">*</span>
						</label>
						<div class="relative">
							<Input
								type="number"
								min="10"
								step="10"
								bind:value={form.bonus_taka}
								class="rounded-xl h-10 text-xs font-mono font-bold pl-8 text-emerald-600"
							/>
							<span class="absolute left-3 top-1/2 -translate-y-1/2 text-xs font-bold text-emerald-600">৳</span>
						</div>
					</div>
				</div>

				<!-- Peak Hour Window (Conditional) -->
				{#if form.incentive_type === 'peak_hour'}
					<div class="p-3.5 bg-amber-50/60 rounded-2xl border border-amber-200/80 space-y-3">
						<div class="flex items-center gap-1.5 text-xs font-bold text-amber-800">
							<Clock class="w-4 h-4 text-amber-600" />
							<span>{t('peak_hour_window_24h_format')}</span>
						</div>
						<div class="grid grid-cols-2 gap-3">
							<div class="space-y-1">
								<label class="text-[11px] font-bold text-slate-600">
									{t('start_hour')}
								</label>
								<Input
									type="number"
									min="0"
									max="23"
									bind:value={form.peak_start_hour}
									class="rounded-xl h-9 text-xs font-mono bg-white"
								/>
								<span class="text-[10px] text-slate-400 font-mono">
									= {formatHour(form.peak_start_hour)}
								</span>
							</div>
							<div class="space-y-1">
								<label class="text-[11px] font-bold text-slate-600">
									{t('end_hour')}
								</label>
								<Input
									type="number"
									min="0"
									max="23"
									bind:value={form.peak_end_hour}
									class="rounded-xl h-9 text-xs font-mono bg-white"
								/>
								<span class="text-[10px] text-slate-400 font-mono">
									= {formatHour(form.peak_end_hour)}
								</span>
							</div>
						</div>
					</div>
				{/if}

				<!-- Validity Dates -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div class="space-y-1">
						<label class="text-xs font-bold text-slate-700">
							{t('comm_field_starts_at')}
						</label>
						<Input
							type="date"
							bind:value={form.starts_at}
							class="rounded-xl h-10 text-xs"
						/>
					</div>

					<div class="space-y-1">
						<label class="text-xs font-bold text-slate-700">
							{t('comm_field_ends_at')}
						</label>
						<Input
							type="date"
							bind:value={form.ends_at}
							class="rounded-xl h-10 text-xs"
						/>
					</div>
				</div>

				<!-- Active Toggle Switch -->
				<div class="flex items-center justify-between p-3.5 bg-slate-50 rounded-2xl border border-slate-200/80">
					<div>
						<span class="text-xs font-bold text-slate-800 block">
							{t('activate_immediately')}
						</span>
						<span class="text-[11px] text-slate-400">
							{t('live_to_all_eligible_drivers')}
						</span>
					</div>
					<Switch bind:checked={form.is_active} />
				</div>
			</div>

			<!-- Footer -->
			<div class="px-6 py-4 bg-slate-50 border-t border-slate-200/80 flex items-center justify-end gap-2.5">
				<Button
					variant="outline"
					onclick={() => (formModalOpen = false)}
					disabled={saving}
					class="rounded-xl text-xs font-bold h-10 px-4"
				>
					{t('cancel')}
				</Button>

				<Button
					onclick={saveRule}
					disabled={saving}
					class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold h-10 px-5 shadow-xs"
				>
					{#if saving}
						<RefreshCw class="w-4 h-4 mr-2 animate-spin" />
						<span>{t('saving')}</span>
					{:else}
						<Check class="w-4 h-4 mr-1.5" />
						<span>{editingRule ? (t('update_incentive')) : (t('create_incentive'))}</span>
					{/if}
				</Button>
			</div>
		</div>
	</div>
{/if}

<!-- ========================================================================= -->
<!-- Participants Modal -->
<!-- ========================================================================= -->
{#if participantsModalOpen && selectedRuleForParticipants}
	<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4 overflow-y-auto">
		<div class="bg-white rounded-3xl max-w-2xl w-full shadow-2xl border border-slate-200 overflow-hidden animate-in fade-in zoom-in-95 duration-150 my-8">
			<!-- Header -->
			<div class="px-6 py-4.5 bg-slate-50 border-b border-slate-200/80 flex items-center justify-between">
				<div>
					<div class="flex items-center gap-2">
						<h2 class="text-base font-black text-slate-900">
							{selectedRuleForParticipants.name}
						</h2>
						<Badge class="bg-[#5B4DFF]/10 text-[#5B4DFF] text-[10px] font-bold">
							{formatMoney(selectedRuleForParticipants.bonus_amount)}
						</Badge>
					</div>
					<p class="text-xs text-slate-500 mt-0.5">
						{t('target_69')} {formatNumber(selectedRuleForParticipants.target_value)} •
						{t('total_pursuing')} {formatNumber(participants.length)} {t('riders_68')}
					</p>
				</div>

				<button
					type="button"
					onclick={() => (participantsModalOpen = false)}
					class="w-8 h-8 rounded-xl text-slate-400 hover:text-slate-600 hover:bg-slate-200/60 flex items-center justify-center cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Body -->
			<div class="p-6 max-h-[70vh] overflow-y-auto space-y-3">
				{#if loadingParticipants}
					<div class="py-16 text-center">
						<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-2"></div>
						<p class="text-xs text-slate-400">{t('loading_participants')}</p>
					</div>
				{:else if participants.length === 0}
					<div class="py-12 text-center text-slate-400">
						<Users class="w-10 h-10 mx-auto mb-2 text-slate-300" />
						<p class="text-xs font-bold text-slate-500">
							{t('no_drivers_have_made_progress_on_this_quest_yet')}
						</p>
					</div>
				{:else}
					<div class="space-y-2.5">
						{#each participants as p}
							<div class="p-3.5 rounded-2xl border border-slate-200/80 bg-slate-50/50 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
								<div class="flex items-center gap-3">
									<div class="w-9 h-9 rounded-xl bg-indigo-100 text-indigo-700 font-bold text-xs flex items-center justify-center shrink-0">
										{(p.driver_name || 'R').slice(0, 2).toUpperCase()}
									</div>
									<div>
										<div class="flex items-center gap-2">
											<span class="text-xs font-bold text-slate-900">{p.driver_name}</span>
											<span class="text-[11px] text-slate-400 font-mono">{p.driver_phone}</span>
										</div>
										<span class="text-[10px] text-slate-400 capitalize">
											{p.vehicle_type} • {t('date')} {p.period_date}
										</span>
									</div>
								</div>

								<div class="flex items-center gap-4 self-end sm:self-auto shrink-0">
									<!-- Progress Bar -->
									<div class="w-32 space-y-1">
										<div class="flex items-center justify-between text-[11px] font-mono">
											<span class="text-slate-500 font-semibold">{formatNumber(p.current_value)}/{formatNumber(p.target_value)}</span>
											<span class="font-bold {p.is_completed ? 'text-emerald-600' : 'text-[#5B4DFF]'}">{formatNumber(p.progress_pct)}%</span>
										</div>
										<div class="w-full h-1.5 bg-slate-200 rounded-full overflow-hidden">
											<div
												class="h-full rounded-full transition-all {p.is_completed ? 'bg-emerald-500' : 'bg-[#5B4DFF]'}"
												style="width: {p.progress_pct}%"
											></div>
										</div>
									</div>

									<!-- Status Badge -->
									<div>
										{#if p.bonus_paid}
											<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
												{t('claimed')}
											</Badge>
										{:else if p.is_completed}
											<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] font-bold">
												{t('ready')}
											</Badge>
										{:else}
											<Badge class="bg-slate-100 text-slate-600 border-slate-200 text-[10px] font-medium">
												{t('in_progress')}
											</Badge>
										{/if}
									</div>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Footer -->
			<div class="px-6 py-3.5 bg-slate-50 border-t border-slate-200/80 flex items-center justify-end">
				<Button
					variant="outline"
					size="sm"
					onclick={() => (participantsModalOpen = false)}
					class="rounded-xl text-xs font-bold"
				>
					{t('close')}
				</Button>
			</div>
		</div>
	</div>
{/if}

<!-- ========================================================================= -->
<!-- Delete Confirmation Modal -->
<!-- ========================================================================= -->
{#if deleteModalOpen && ruleToDelete}
	<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4">
		<div class="bg-white rounded-3xl max-w-sm w-full p-6 shadow-2xl border border-slate-200 text-center space-y-4 animate-in fade-in zoom-in-95 duration-150">
			<div class="w-12 h-12 rounded-2xl bg-rose-50 text-rose-500 flex items-center justify-center mx-auto">
				<AlertTriangle class="w-6 h-6" />
			</div>

			<div>
				<h3 class="text-base font-bold text-slate-900">
					{t('delete_incentive_rule')}
				</h3>
				<p class="text-xs text-slate-500 mt-1">
					"{ruleToDelete.name}" {t('will_be_removed_permanently')}
				</p>
			</div>

			<div class="flex items-center justify-center gap-2.5 pt-2">
				<Button
					variant="outline"
					onclick={() => (deleteModalOpen = false)}
					disabled={deleting}
					class="rounded-xl text-xs font-bold h-10 flex-1"
				>
					{t('cancel')}
				</Button>

				<Button
					onclick={deleteRule}
					disabled={deleting}
					class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold h-10 flex-1 shadow-xs"
				>
					{deleting
						? (t('deleting'))
						: (t('yes_delete'))}
				</Button>
			</div>
		</div>
	</div>
{/if}
