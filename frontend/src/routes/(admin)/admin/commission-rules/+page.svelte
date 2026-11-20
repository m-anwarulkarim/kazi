<script lang="ts">
	import type { CommissionRule, RuleTargets, SimulationResult } from './types';
	import { toDateTimeLocal } from './helpers';
	import RulesKpiCards from './_components/RulesKpiCards.svelte';
	import RuleFormCard from './_components/RuleFormCard.svelte';
	import CommissionSimulator from './_components/CommissionSimulator.svelte';
	import RulesTable from './_components/RulesTable.svelte';
	import DeleteRuleDialog from './_components/DeleteRuleDialog.svelte';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import { Card } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { Plus, BadgeDollarSign, RefreshCw } from 'lucide-svelte';


	let rules = $state<CommissionRule[]>([]);
	let targets = $state<RuleTargets>({ zones: [], merchants: [], categories: [] });
	let loading = $state(true);
	let saving = $state(false);
	let togglingId = $state<string | null>(null);

	// Form state (BDT values in UI, converted to paisa on submit)
	let showForm = $state(false);
	let editingId = $state<string | null>(null);
	let hadScheduleOnEdit = $state(false);
	let form = $state({
		name: '',
		rule_type: 'global' as 'global' | 'zone' | 'merchant' | 'category',
		zone_id: '',
		merchant_id: '',
		category_id: '',
		commission_pct: 15,
		service_fee_bdt: 0,
		min_order_bdt: 0,
		priority: 10,
		starts_at: '',
		ends_at: ''
	});

	// Filter & search state
	let typeFilter = $state<'all' | 'global' | 'zone' | 'merchant' | 'category'>('all');
	let searchQuery = $state('');

	// Simulator state
	let simulatorOpen = $state(true);
	let simAmountBDT = $state<number>(500);
	let simMerchantId = $state('');
	let simZoneId = $state('');
	let simCategoryId = $state('');
	let simulating = $state(false);
	let simResult = $state<SimulationResult | null>(null);

	// Delete modal state
	let deleteModalOpen = $state(false);
	let deleteTarget = $state<CommissionRule | null>(null);
	let deleting = $state(false);

	function resetForm() {
		form = {
			name: '',
			rule_type: 'global',
			zone_id: '',
			merchant_id: '',
			category_id: '',
			commission_pct: 15,
			service_fee_bdt: 0,
			min_order_bdt: 0,
			priority: 10,
			starts_at: '',
			ends_at: ''
		};
		editingId = null;
		hadScheduleOnEdit = false;
		showForm = false;
	}

	async function loadAll() {
		loading = true;
		try {
			const [rulesRes, targetsRes] = await Promise.all([
				api.get<CommissionRule[]>('/admin/commission-rules'),
				api.get<RuleTargets>('/admin/commission-rules/targets').catch(() => ({
					success: false,
					message: '',
					data: undefined
				}))
			]);

			if (rulesRes.success && Array.isArray(rulesRes.data)) {
				rules = rulesRes.data;
			} else if (!rulesRes.success) {
				toast.error(
					rulesRes.error ||
						rulesRes.message ||
						(i18n.isBangla
							? 'কমিশন রুলস লোড করতে ব্যর্থ হয়েছে'
							: 'Failed to load commission rules')
				);
			}

			if (targetsRes.success && targetsRes.data) {
				targets = {
					zones: targetsRes.data.zones ?? [],
					merchants: targetsRes.data.merchants ?? [],
					categories: targetsRes.data.categories ?? []
				};
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'কমিশন রুলস লোড করতে ব্যর্থ হয়েছে'
						: 'Failed to load commission rules';
			toast.error(msg);
		} finally {
			loading = false;
		}
	}

	function resolveTargetLabel(rule: CommissionRule): string {
		if (rule.rule_type === 'zone') {
			if (rule.zone_name) return rule.zone_name;
			const z = targets.zones.find((item) => item.id === rule.zone_id);
			return z?.name || rule.zone_id?.slice(0, 8) || '—';
		}
		if (rule.rule_type === 'merchant') {
			if (rule.merchant_name) return rule.merchant_name;
			const m = targets.merchants.find((item) => item.id === rule.merchant_id);
			return m?.name || rule.merchant_id?.slice(0, 8) || '—';
		}
		if (rule.rule_type === 'category') {
			const c = targets.categories.find((item) => item.id === rule.category_id);
			if (c) return i18n.isBangla ? c.name_bn || c.name : c.name;
			return rule.category_name || rule.category_id?.slice(0, 8) || '—';
		}
		return i18n.isBangla ? 'সকল অর্ডার' : 'All Orders';
	}


	function openCreateForm() {
		resetForm();
		showForm = true;
	}

	function editRule(rule: CommissionRule) {
		const rt = (['global', 'zone', 'merchant', 'category'].includes(rule.rule_type)
			? rule.rule_type
			: 'global') as 'global' | 'zone' | 'merchant' | 'category';
		form = {
			name: rule.name,
			rule_type: rt,
			zone_id: rule.zone_id ?? '',
			merchant_id: rule.merchant_id ?? '',
			category_id: rule.category_id ?? '',
			commission_pct: Number(rule.commission_pct ?? 0),
			service_fee_bdt: Number(((rule.service_fee ?? 0) / 100).toFixed(2)),
			min_order_bdt: Number(((rule.min_order ?? 0) / 100).toFixed(2)),
			priority: Number(rule.priority ?? 0),
			starts_at: toDateTimeLocal(rule.starts_at),
			ends_at: toDateTimeLocal(rule.ends_at)
		};
		editingId = rule.id;
		hadScheduleOnEdit = Boolean(rule.starts_at || rule.ends_at);
		showForm = true;
	}

	async function saveRule() {
		const trimmedName = form.name.trim();
		if (!trimmedName) {
			toast.error(i18n.isBangla ? 'রুলের নাম আবশ্যক' : 'Rule name is required');
			return;
		}
		if (form.rule_type === 'zone' && !form.zone_id) {
			toast.error(i18n.isBangla ? 'একটি জোন নির্বাচন করুন' : 'Please select a zone');
			return;
		}
		if (form.rule_type === 'merchant' && !form.merchant_id) {
			toast.error(i18n.isBangla ? 'একটি মার্চেন্ট নির্বাচন করুন' : 'Please select a merchant');
			return;
		}
		if (form.rule_type === 'category' && !form.category_id) {
			toast.error(i18n.isBangla ? 'একটি ক্যাটাগরি নির্বাচন করুন' : 'Please select a category');
			return;
		}

		const pct = Number(form.commission_pct);
		if (!Number.isFinite(pct) || pct < 0 || pct > 100) {
			toast.error(
				i18n.isBangla
					? 'কমিশন হার ০% থেকে ১০০% এর মধ্যে হতে হবে'
					: 'Commission rate must be between 0% and 100%'
			);
			return;
		}

		const feeBdt = Number(form.service_fee_bdt);
		const minBdt = Number(form.min_order_bdt);
		if (!Number.isFinite(feeBdt) || feeBdt < 0 || !Number.isFinite(minBdt) || minBdt < 0) {
			toast.error(
				i18n.isBangla
					? 'সার্ভিস ফি এবং মিনিমাম অর্ডার ঋণাত্মক হতে পারবে না'
					: 'Service fee and minimum order cannot be negative'
			);
			return;
		}

		if (form.starts_at && form.ends_at) {
			if (new Date(form.ends_at).getTime() <= new Date(form.starts_at).getTime()) {
				toast.error(
					i18n.isBangla
						? 'শেষের তারিখ অবশ্যই শুরুর তারিখের পরে হতে হবে'
						: 'End date must be after start date'
				);
				return;
			}
		}

		const payload: Record<string, unknown> = {
			name: trimmedName,
			rule_type: form.rule_type,
			commission_pct: pct,
			service_fee: Math.round(feeBdt * 100),
			min_order: Math.round(minBdt * 100),
			priority: Math.round(Number(form.priority) || 0)
		};

		if (form.rule_type === 'zone') payload.zone_id = form.zone_id;
		if (form.rule_type === 'merchant') payload.merchant_id = form.merchant_id;
		if (form.rule_type === 'category') payload.category_id = form.category_id;

		if (form.starts_at) payload.starts_at = new Date(form.starts_at).toISOString();
		if (form.ends_at) payload.ends_at = new Date(form.ends_at).toISOString();
		if (editingId && hadScheduleOnEdit && !form.starts_at && !form.ends_at) {
			payload.clear_schedule = true;
		}

		saving = true;
		try {
			const res = editingId
				? await api.put(`/admin/commission-rules/${editingId}`, payload)
				: await api.post('/admin/commission-rules', payload);

			if (res.success) {
				toast.success(
					editingId
						? i18n.isBangla
							? 'কমিশন রুল আপডেট হয়েছে'
							: 'Commission rule updated successfully'
						: i18n.isBangla
							? 'নতুন কমিশন রুল তৈরি হয়েছে'
							: 'Commission rule created successfully'
				);
				resetForm();
				await loadAll();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'রুল সংরক্ষণ ব্যর্থ হয়েছে' : 'Failed to save rule')
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'রুল সংরক্ষণ ব্যর্থ হয়েছে'
						: 'Failed to save rule';
			toast.error(msg);
		} finally {
			saving = false;
		}
	}

	async function toggleActive(rule: CommissionRule) {
		togglingId = rule.id;
		try {
			const res = await api.put(`/admin/commission-rules/${rule.id}`, {
				is_active: !rule.is_active
			});
			if (res.success) {
				toast.success(
					rule.is_active
						? i18n.isBangla
							? 'রুল নিষ্ক্রিয় করা হয়েছে'
							: 'Rule deactivated'
						: i18n.isBangla
							? 'রুল সক্রিয় করা হয়েছে'
							: 'Rule activated'
				);
				await loadAll();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Failed to toggle status')
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'স্ট্যাটাস পরিবর্তন ব্যর্থ'
						: 'Failed to toggle status';
			toast.error(msg);
		} finally {
			togglingId = null;
		}
	}

	function confirmDelete(rule: CommissionRule) {
		deleteTarget = rule;
		deleteModalOpen = true;
	}

	async function executeDelete() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const res = await api.delete(`/admin/commission-rules/${deleteTarget.id}`);
			if (res.success) {
				toast.success(
					i18n.isBangla ? 'কমিশন রুল মুছে ফেলা হয়েছে' : 'Commission rule deleted'
				);
				deleteModalOpen = false;
				deleteTarget = null;
				await loadAll();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'রুল মুছতে ব্যর্থ হয়েছে' : 'Failed to delete rule')
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'রুল মুছতে ব্যর্থ হয়েছে'
						: 'Failed to delete rule';
			toast.error(msg);
		} finally {
			deleting = false;
		}
	}

	async function runSimulation() {
		const amt = Number(simAmountBDT);
		if (!Number.isFinite(amt) || amt <= 0) {
			toast.error(
				i18n.isBangla ? 'সঠিক অর্ডার মূল্য লিখুন' : 'Enter a valid order amount'
			);
			return;
		}
		simulating = true;
		try {
			const payload: Record<string, unknown> = {
				order_amount_paisa: Math.round(amt * 100)
			};
			if (simMerchantId) payload.merchant_id = simMerchantId;
			if (simZoneId) payload.zone_id = simZoneId;
			if (simCategoryId) payload.category_id = simCategoryId;

			const res = await api.post<SimulationResult>('/admin/commission-rules/simulate', payload);
			if (res.success && res.data) {
				simResult = res.data;
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'সিমুলেশন ব্যর্থ হয়েছে' : 'Simulation failed')
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'সিমুলেশন ব্যর্থ হয়েছে'
						: 'Simulation failed';
			toast.error(msg);
		} finally {
			simulating = false;
		}
	}

	// Derived KPIs & filtering
	let activeCount = $derived(rules.filter((r) => r.is_active).length);
	let scopedCount = $derived(rules.filter((r) => r.rule_type !== 'global').length);
	let avgCommissionPct = $derived.by(() => {
		const active = rules.filter((r) => r.is_active);
		const pool = active.length > 0 ? active : rules;
		if (pool.length === 0) return 0;
		return pool.reduce((sum, r) => sum + Number(r.commission_pct || 0), 0) / pool.length;
	});

	let typeTabs = $derived([
		{ key: 'all' as const, label: t('comm_type_all'), count: rules.length },
		{
			key: 'global' as const,
			label: t('comm_type_global'),
			count: rules.filter((r) => r.rule_type === 'global').length
		},
		{
			key: 'zone' as const,
			label: t('comm_type_zone'),
			count: rules.filter((r) => r.rule_type === 'zone').length
		},
		{
			key: 'merchant' as const,
			label: t('comm_type_merchant'),
			count: rules.filter((r) => r.rule_type === 'merchant').length
		},
		{
			key: 'category' as const,
			label: t('comm_type_category'),
			count: rules.filter((r) => r.rule_type === 'category').length
		}
	]);

	let filteredRules = $derived.by(() => {
		let list = [...rules];
		if (typeFilter !== 'all') {
			list = list.filter((r) => r.rule_type === typeFilter);
		}
		if (searchQuery.trim()) {
			const q = searchQuery.trim().toLowerCase();
			list = list.filter(
				(r) =>
					r.name.toLowerCase().includes(q) ||
					r.rule_type.toLowerCase().includes(q) ||
					resolveTargetLabel(r).toLowerCase().includes(q)
			);
		}
		return list;
	});

	onMount(loadAll);
</script>

<svelte:head>
	<title>{t('comm_page_title')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-start gap-3">
			<div
				class="w-11 h-11 rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0"
			>
				<BadgeDollarSign class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-xl font-extrabold text-slate-900 tracking-tight">
					{t('comm_heading')}
				</h1>
				<p class="text-xs sm:text-sm text-slate-500 mt-0.5">{t('comm_subtitle')}</p>
			</div>
		</div>
		<div class="flex items-center gap-2 self-start sm:self-auto">
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 h-9 px-3.5 text-xs font-semibold gap-1.5 cursor-pointer"
				onclick={loadAll}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				{t('refresh')}
			</Button>
			<Button
				class="rounded-xl h-9 px-4 text-xs font-bold gap-1.5 bg-[#5B4DFF] hover:bg-[#493CE6] text-white shadow-xs cursor-pointer"
				onclick={openCreateForm}
			>
				<Plus class="w-4 h-4" />
				{t('comm_new_rule')}
			</Button>
		</div>
	</div>

	<!-- 4 KPI Stat Cards -->
	<RulesKpiCards {rules} {activeCount} {scopedCount} {avgCommissionPct} />

	<!-- Create / Edit Rule Form Card -->
	<RuleFormCard
		{targets}
		{saving}
		{showForm}
		{editingId}
		bind:form
		{resetForm}
		{saveRule}
	/>

	<!-- Live Commission Rate Simulator Card -->
	<CommissionSimulator
		{targets}
		bind:simulatorOpen
		bind:simAmountBDT
		bind:simMerchantId
		bind:simZoneId
		bind:simCategoryId
		{simulating}
		{simResult}
		{runSimulation}
	/>

	<!-- Filter Bar + Rules Table -->
	<RulesTable
		{loading}
		{togglingId}
		bind:typeFilter
		bind:searchQuery
		{resolveTargetLabel}
		{editRule}
		{toggleActive}
		{confirmDelete}
		{typeTabs}
		{filteredRules}
	/>
</div>

<!-- Styled Delete Confirmation Modal -->
<DeleteRuleDialog bind:deleteModalOpen {deleteTarget} {deleting} {executeDelete} />
