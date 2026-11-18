<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Plus,
		Pencil,
		Trash2,
		X,
		Save,
		BadgeDollarSign,
		RefreshCw,
		Search,
		Calculator,
		ChevronDown,
		ChevronUp,
		Layers,
		CheckCircle2,
		Percent,
		Target,
		Calendar,
		Globe,
		MapPin,
		Store,
		Tag,
		AlertTriangle
	} from 'lucide-svelte';

	interface CommissionRule {
		id: string;
		name: string;
		rule_type: 'global' | 'zone' | 'merchant' | 'category' | string;
		zone_id?: string | null;
		zone_name?: string | null;
		merchant_id?: string | null;
		merchant_name?: string | null;
		category_id?: string | null;
		category_name?: string | null;
		commission_pct: number;
		service_fee: number; // paisa
		min_order: number; // paisa
		is_active: boolean;
		priority: number;
		starts_at?: string | null;
		ends_at?: string | null;
		created_at: string;
	}

	interface TargetZone {
		id: string;
		name: string;
	}
	interface TargetMerchant {
		id: string;
		name: string;
	}
	interface TargetCategory {
		id: string;
		name: string;
		name_bn?: string;
	}
	interface RuleTargets {
		zones: TargetZone[];
		merchants: TargetMerchant[];
		categories: TargetCategory[];
	}

	interface SimulationResult {
		matched_rule?: CommissionRule | null;
		fallback_used: boolean;
		order_amount_paisa: number;
		commission_pct: number;
		commission_amount_paisa: number;
		service_fee_paisa: number;
		net_to_merchant_paisa: number;
		evaluated_count?: number;
	}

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

	function toDateTimeLocal(iso?: string | null): string {
		if (!iso) return '';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '';
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
	}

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

	function ruleTypeLabel(rt: string): string {
		const map: Record<string, string> = {
			global: t('comm_type_global'),
			zone: t('comm_type_zone'),
			merchant: t('comm_type_merchant'),
			category: t('comm_type_category')
		};
		return map[rt] ?? rt;
	}

	function ruleTypeBadgeClass(rt: string): string {
		const map: Record<string, string> = {
			global: 'bg-slate-100 text-slate-700 border-slate-200',
			zone: 'bg-sky-50 text-sky-700 border-sky-200',
			merchant: 'bg-violet-50 text-[#5B4DFF] border-violet-200',
			category: 'bg-amber-50 text-amber-700 border-amber-200'
		};
		return map[rt] ?? 'bg-slate-100 text-slate-700 border-slate-200';
	}

	function categoryDisplayName(c: TargetCategory): string {
		return i18n.isBangla ? c.name_bn || c.name : c.name;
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

	function formatShortDate(iso?: string | null): string {
		if (!iso) return '';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '';
		const loc = i18n.locale === 'bn' ? 'bn-BD' : 'en-US';
		return d.toLocaleDateString(loc, { day: '2-digit', month: 'short' });
	}

	function formatPaisa(paisa?: number | null): string {
		const bdt = (paisa || 0) / 100;
		const formatted = Number.isInteger(bdt) ? String(bdt) : bdt.toFixed(2);
		return formatPrice(formatted);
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
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2.5">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('comm_stat_total')}
				</span>
				<div
					class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center"
				>
					<Layers class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl sm:text-3xl font-black text-slate-900 font-mono">
				{formatNumber(rules.length)}
			</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2.5">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('comm_stat_active')}
				</span>
				<div
					class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center"
				>
					<CheckCircle2 class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl sm:text-3xl font-black text-emerald-600 font-mono">
				{formatNumber(activeCount)}
			</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2.5">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('comm_stat_avg_pct')}
				</span>
				<div
					class="w-8 h-8 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center"
				>
					<Percent class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl sm:text-3xl font-black text-[#5B4DFF] font-mono">
				{formatNumber(avgCommissionPct.toFixed(1))}%
			</div>
		</div>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2.5">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('comm_stat_scoped')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-sky-50 text-sky-600 flex items-center justify-center">
					<Target class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl sm:text-3xl font-black text-sky-600 font-mono">
				{formatNumber(scopedCount)}
			</div>
		</div>
	</div>

	<!-- Create / Edit Rule Form Card -->
	{#if showForm}
		<Card class="rounded-2xl border-[#5B4DFF]/30 shadow-sm bg-white">
			<CardHeader class="border-b border-slate-100 pb-4 flex flex-row items-center justify-between">
				<CardTitle class="text-base font-extrabold text-slate-900 flex items-center gap-2">
					<BadgeDollarSign class="w-5 h-5 text-[#5B4DFF]" />
					{editingId ? t('comm_edit_rule') : t('comm_create_rule')}
				</CardTitle>
				<button
					type="button"
					aria-label={t('cancel')}
					onclick={resetForm}
					class="p-1.5 rounded-lg text-slate-400 hover:text-slate-700 hover:bg-slate-100 transition-colors cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</CardHeader>
			<CardContent class="pt-5">
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					<!-- Rule Name -->
					<div class="lg:col-span-2">
						<label for="comm-name" class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_name')} <span class="text-rose-500">*</span>
						</label>
						<input
							id="comm-name"
							type="text"
							bind:value={form.name}
							placeholder={t('comm_field_name_ph')}
							class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						/>
					</div>

					<!-- Rule Type -->
					<div>
						<label for="comm-type" class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_type')}
						</label>
						<select
							id="comm-type"
							bind:value={form.rule_type}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs text-slate-800 font-medium focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						>
							<option value="global">{t('comm_type_global')}</option>
							<option value="zone">{t('comm_type_zone')}</option>
							<option value="merchant">{t('comm_type_merchant')}</option>
							<option value="category">{t('comm_type_category')}</option>
						</select>
					</div>

					<!-- Conditional Target Select -->
					{#if form.rule_type === 'zone'}
						<div class="md:col-span-2 lg:col-span-3">
							<label for="comm-zone" class="block text-xs font-bold text-slate-700 mb-1.5">
								{t('comm_field_zone')} <span class="text-rose-500">*</span>
							</label>
							<select
								id="comm-zone"
								bind:value={form.zone_id}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
							>
								<option value="">— {t('comm_field_zone')} —</option>
								{#each targets.zones as z (z.id)}
									<option value={z.id}>{z.name}</option>
								{/each}
							</select>
						</div>
					{:else if form.rule_type === 'merchant'}
						<div class="md:col-span-2 lg:col-span-3">
							<label for="comm-merchant" class="block text-xs font-bold text-slate-700 mb-1.5">
								{t('comm_field_merchant')} <span class="text-rose-500">*</span>
							</label>
							<select
								id="comm-merchant"
								bind:value={form.merchant_id}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
							>
								<option value="">— {t('comm_field_merchant')} —</option>
								{#each targets.merchants as m (m.id)}
									<option value={m.id}>{m.name}</option>
								{/each}
							</select>
						</div>
					{:else if form.rule_type === 'category'}
						<div class="md:col-span-2 lg:col-span-3">
							<label for="comm-category" class="block text-xs font-bold text-slate-700 mb-1.5">
								{t('comm_field_category')} <span class="text-rose-500">*</span>
							</label>
							<select
								id="comm-category"
								bind:value={form.category_id}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
							>
								<option value="">— {t('comm_field_category')} —</option>
								{#each targets.categories as c (c.id)}
									<option value={c.id}>{categoryDisplayName(c)}</option>
								{/each}
							</select>
						</div>
					{/if}

					<!-- Commission % -->
					<div>
						<label for="comm-pct" class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_pct')}
						</label>
						<input
							id="comm-pct"
							type="number"
							min={0}
							max={100}
							step={0.1}
							bind:value={form.commission_pct}
							class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						/>
					</div>

					<!-- Service Fee (BDT) -->
					<div>
						<label for="comm-fee" class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_service_fee')}
						</label>
						<input
							id="comm-fee"
							type="number"
							min={0}
							step={0.5}
							bind:value={form.service_fee_bdt}
							class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						/>
					</div>

					<!-- Min Order (BDT) -->
					<div>
						<label for="comm-min-order" class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_min_order')}
						</label>
						<input
							id="comm-min-order"
							type="number"
							min={0}
							step={1}
							bind:value={form.min_order_bdt}
							class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						/>
					</div>

					<!-- Priority -->
					<div>
						<label for="comm-priority" class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_priority')}
						</label>
						<input
							id="comm-priority"
							type="number"
							step={1}
							bind:value={form.priority}
							class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						/>
					</div>

					<!-- Starts At -->
					<div>
						<label for="comm-starts" class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_starts_at')}
						</label>
						<input
							id="comm-starts"
							type="datetime-local"
							bind:value={form.starts_at}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						/>
					</div>

					<!-- Ends At -->
					<div>
						<label for="comm-ends" class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('comm_field_ends_at')}
						</label>
						<input
							id="comm-ends"
							type="datetime-local"
							bind:value={form.ends_at}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						/>
					</div>
				</div>

				<div class="flex items-center justify-end gap-2 mt-5 pt-4 border-t border-slate-100">
					<Button
						variant="outline"
						class="rounded-xl text-xs cursor-pointer"
						onclick={resetForm}
						disabled={saving}
					>
						<X class="w-3.5 h-3.5 mr-1" />
						{t('cancel')}
					</Button>
					<Button
						class="rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#493CE6] text-white cursor-pointer"
						onclick={saveRule}
						disabled={saving}
					>
						{#if saving}
							<RefreshCw class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<Save class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						{t('save')}
					</Button>
				</div>
			</CardContent>
		</Card>
	{/if}

	<!-- Live Commission Rate Simulator Card -->
	<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
		<button
			type="button"
			onclick={() => (simulatorOpen = !simulatorOpen)}
			class="w-full px-5 py-4 flex items-center justify-between text-left hover:bg-slate-50/70 transition-colors cursor-pointer"
		>
			<div class="flex items-center gap-3">
				<div
					class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0"
				>
					<Calculator class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-extrabold text-slate-900">{t('comm_sim_title')}</h2>
					<p class="text-xs text-slate-500">{t('comm_sim_sub')}</p>
				</div>
			</div>
			{#if simulatorOpen}
				<ChevronUp class="w-4 h-4 text-slate-400" />
			{:else}
				<ChevronDown class="w-4 h-4 text-slate-400" />
			{/if}
		</button>

		{#if simulatorOpen}
			<div class="px-5 pb-5 pt-2 border-t border-slate-100 space-y-4">
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3 items-end">
					<div>
						<label for="sim-amount" class="block text-[11px] font-bold text-slate-600 mb-1">
							{t('comm_sim_amount')}
						</label>
						<input
							id="sim-amount"
							type="number"
							min={1}
							step={10}
							bind:value={simAmountBDT}
							class="w-full h-9 px-3 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						/>
					</div>

					<div>
						<label for="sim-merchant" class="block text-[11px] font-bold text-slate-600 mb-1">
							{t('comm_type_merchant')}
						</label>
						<select
							id="sim-merchant"
							bind:value={simMerchantId}
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-700 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						>
							<option value="">— {t('comm_type_all')} —</option>
							{#each targets.merchants as m (m.id)}
								<option value={m.id}>{m.name}</option>
							{/each}
						</select>
					</div>

					<div>
						<label for="sim-zone" class="block text-[11px] font-bold text-slate-600 mb-1">
							{t('comm_type_zone')}
						</label>
						<select
							id="sim-zone"
							bind:value={simZoneId}
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-700 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						>
							<option value="">— {t('comm_type_all')} —</option>
							{#each targets.zones as z (z.id)}
								<option value={z.id}>{z.name}</option>
							{/each}
						</select>
					</div>

					<div>
						<label for="sim-category" class="block text-[11px] font-bold text-slate-600 mb-1">
							{t('comm_type_category')}
						</label>
						<select
							id="sim-category"
							bind:value={simCategoryId}
							class="w-full h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-700 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						>
							<option value="">— {t('comm_type_all')} —</option>
							{#each targets.categories as c (c.id)}
								<option value={c.id}>{categoryDisplayName(c)}</option>
							{/each}
						</select>
					</div>

					<div>
						<Button
							class="w-full h-9 rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#493CE6] text-white cursor-pointer"
							onclick={runSimulation}
							disabled={simulating}
						>
							{#if simulating}
								<RefreshCw class="w-3.5 h-3.5 mr-1.5 animate-spin" />
							{:else}
								<Calculator class="w-3.5 h-3.5 mr-1.5" />
							{/if}
							{t('comm_sim_btn')}
						</Button>
					</div>
				</div>

				{#if simResult}
					<div
						class="p-4 rounded-xl bg-gradient-to-r from-[#5B4DFF]/5 via-violet-50/50 to-emerald-50/40 border border-[#5B4DFF]/20 grid grid-cols-2 lg:grid-cols-5 gap-3"
					>
						<div class="col-span-2 lg:col-span-1">
							<div class="text-[10px] font-bold text-slate-400 uppercase">
								{t('comm_sim_matched')}
							</div>
							{#if simResult.matched_rule && !simResult.fallback_used}
								<div class="text-xs font-extrabold text-[#5B4DFF] mt-1 truncate">
									{simResult.matched_rule.name}
								</div>
								<Badge
									class="{ruleTypeBadgeClass(simResult.matched_rule.rule_type)} border text-[10px] mt-1"
								>
									{ruleTypeLabel(simResult.matched_rule.rule_type)}
								</Badge>
							{:else}
								<Badge class="bg-amber-50 text-amber-700 border border-amber-200 text-[10px] mt-1">
									{t('comm_sim_fallback')}
								</Badge>
							{/if}
						</div>

						<div>
							<div class="text-[10px] font-bold text-slate-400 uppercase">
								{t('comm_col_pct')}
							</div>
							<div class="text-lg font-black font-mono text-[#5B4DFF] mt-0.5">
								{formatNumber(simResult.commission_pct)}%
							</div>
						</div>

						<div>
							<div class="text-[10px] font-bold text-slate-400 uppercase">
								{t('comm_sim_commission')}
							</div>
							<div class="text-lg font-black font-mono text-slate-900 mt-0.5">
								{formatPaisa(simResult.commission_amount_paisa)}
							</div>
						</div>

						<div>
							<div class="text-[10px] font-bold text-slate-400 uppercase">
								{t('comm_col_fee')}
							</div>
							<div class="text-lg font-black font-mono text-slate-700 mt-0.5">
								{formatPaisa(simResult.service_fee_paisa)}
							</div>
						</div>

						<div>
							<div class="text-[10px] font-bold text-slate-400 uppercase">
								{t('comm_sim_net_merchant')}
							</div>
							<div class="text-lg font-black font-mono text-emerald-600 mt-0.5">
								{formatPaisa(simResult.net_to_merchant_paisa)}
							</div>
						</div>
					</div>
				{/if}
			</div>
		{/if}
	</div>

	<!-- Filter Bar + Rules Table -->
	<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
		<div
			class="p-4 border-b border-slate-100 flex flex-col lg:flex-row lg:items-center justify-between gap-3"
		>
			<div class="flex items-center gap-1.5 flex-wrap">
				{#each typeTabs as tab (tab.key)}
					<button
						type="button"
						onclick={() => (typeFilter = tab.key)}
						class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer inline-flex items-center gap-1.5 {typeFilter === tab.key
							? 'bg-[#5B4DFF] text-white shadow-xs'
							: 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
					>
						<span>{tab.label}</span>
						<span
							class="px-1.5 py-0.5 rounded-md text-[10px] font-mono {typeFilter === tab.key
								? 'bg-white/20 text-white'
								: 'bg-white text-slate-500'}"
						>
							{formatNumber(tab.count)}
						</span>
					</button>
				{/each}
			</div>

			<div class="flex items-center gap-2">
				<div class="relative flex-1 sm:flex-initial">
					<Search
						class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
					/>
					<label for="comm-search" class="sr-only">{t('search')}</label>
					<input
						id="comm-search"
						type="text"
						bind:value={searchQuery}
						placeholder={t('comm_search_ph')}
						class="pl-9 pr-3 py-2 rounded-xl border border-slate-200 text-xs text-slate-700 bg-slate-50 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF] focus:bg-white w-full sm:w-64 transition-all"
					/>
				</div>
				{#if typeFilter !== 'all' || searchQuery.trim()}
					<Button
						variant="ghost"
						size="sm"
						class="h-8 px-2.5 text-xs text-slate-500 rounded-xl cursor-pointer"
						onclick={() => {
							typeFilter = 'all';
							searchQuery = '';
						}}
					>
						{t('ord_clear_filters')}
					</Button>
				{/if}
			</div>
		</div>

		{#if loading}
			<div class="py-20 text-center">
				<div
					class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
				></div>
				<p class="text-xs text-slate-500">{t('loading')}</p>
			</div>
		{:else if filteredRules.length === 0}
			<div class="py-16 text-center space-y-2 px-4">
				<BadgeDollarSign class="w-11 h-11 text-slate-300 mx-auto" />
				<p class="text-sm font-bold text-slate-600">{t('comm_empty')}</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root class="w-full">
					<Table.Header class="bg-slate-50/80 border-b border-slate-100">
						<Table.Row>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3">
								{t('comm_col_name')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('comm_col_scope')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('comm_col_pct')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('comm_col_fee')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('comm_col_min_order')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('comm_col_schedule')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('comm_col_priority')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('comm_col_status')}
							</Table.Head>
							<Table.Head
								class="text-[11px] font-bold text-slate-600 px-3 py-3 text-right whitespace-nowrap"
							>
								{t('comm_col_action')}
							</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each filteredRules as rule (rule.id)}
							<Table.Row class="hover:bg-slate-50/60 transition-colors border-b border-slate-100/80">
								<!-- Rule Name -->
								<Table.Cell class="px-3 py-3 font-bold text-xs text-slate-900">
									{rule.name}
								</Table.Cell>

								<!-- Scope & Target -->
								<Table.Cell class="px-3 py-3 whitespace-nowrap">
									<div class="flex items-center gap-1.5">
										<Badge
											class="{ruleTypeBadgeClass(rule.rule_type)} border text-[10px] font-bold gap-1"
										>
											{#if rule.rule_type === 'zone'}
												<MapPin class="w-3 h-3" />
											{:else if rule.rule_type === 'merchant'}
												<Store class="w-3 h-3" />
											{:else if rule.rule_type === 'category'}
												<Tag class="w-3 h-3" />
											{:else}
												<Globe class="w-3 h-3" />
											{/if}
											{ruleTypeLabel(rule.rule_type)}
										</Badge>
										<span class="text-xs text-slate-600 font-medium max-w-[150px] truncate">
											{resolveTargetLabel(rule)}
										</span>
									</div>
								</Table.Cell>

								<!-- Commission % -->
								<Table.Cell class="px-3 py-3 whitespace-nowrap">
									<span class="font-mono font-black text-xs text-[#5B4DFF]">
										{formatNumber(rule.commission_pct)}%
									</span>
								</Table.Cell>

								<!-- Service Fee -->
								<Table.Cell class="px-3 py-3 whitespace-nowrap font-mono text-xs text-slate-700">
									{formatPaisa(rule.service_fee)}
								</Table.Cell>

								<!-- Min Order -->
								<Table.Cell class="px-3 py-3 whitespace-nowrap font-mono text-xs text-slate-700">
									{formatPaisa(rule.min_order)}
								</Table.Cell>

								<!-- Schedule -->
								<Table.Cell class="px-3 py-3 whitespace-nowrap">
									{#if rule.starts_at || rule.ends_at}
										<span class="inline-flex items-center gap-1 text-[11px] text-slate-600 font-mono">
											<Calendar class="w-3 h-3 text-slate-400" />
											{formatShortDate(rule.starts_at) || '∞'} – {formatShortDate(rule.ends_at) || '∞'}
										</span>
									{:else}
										<span class="text-[11px] text-slate-400">{t('comm_always_active')}</span>
									{/if}
								</Table.Cell>

								<!-- Priority -->
								<Table.Cell class="px-3 py-3 whitespace-nowrap">
									<span
										class="inline-flex items-center justify-center px-2 py-0.5 rounded-md bg-slate-100 text-slate-700 font-mono text-xs font-bold"
									>
										{formatNumber(rule.priority)}
									</span>
								</Table.Cell>

								<!-- Status Toggle -->
								<Table.Cell class="px-3 py-3 whitespace-nowrap">
									<button
										type="button"
										disabled={togglingId === rule.id}
										onclick={() => toggleActive(rule)}
										class="cursor-pointer disabled:opacity-50"
									>
										{#if rule.is_active}
											<Badge
												class="bg-emerald-50 text-emerald-700 border border-emerald-200 hover:bg-emerald-100 text-[10px] font-bold"
											>
												{t('active')}
											</Badge>
										{:else}
											<Badge
												class="bg-slate-100 text-slate-500 border border-slate-200 hover:bg-slate-200 text-[10px] font-bold"
											>
												{t('inactive')}
											</Badge>
										{/if}
									</button>
								</Table.Cell>

								<!-- Actions -->
								<Table.Cell class="px-3 py-3 text-right whitespace-nowrap">
									<div class="inline-flex items-center justify-end gap-1">
										<Button
											variant="ghost"
											size="icon"
											aria-label={t('edit')}
											class="h-8 w-8 rounded-lg text-slate-600 hover:text-[#5B4DFF] hover:bg-[#5B4DFF]/10 cursor-pointer"
											onclick={() => editRule(rule)}
										>
											<Pencil class="w-3.5 h-3.5" />
										</Button>
										<Button
											variant="ghost"
											size="icon"
											aria-label={t('delete')}
											class="h-8 w-8 rounded-lg text-rose-500 hover:text-rose-700 hover:bg-rose-50 cursor-pointer"
											onclick={() => confirmDelete(rule)}
										>
											<Trash2 class="w-3.5 h-3.5" />
										</Button>
									</div>
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			</div>
		{/if}
	</div>
</div>

<!-- Styled Delete Confirmation Modal -->
<Dialog.Root bind:open={deleteModalOpen}>
	<Dialog.Content class="sm:max-w-md rounded-2xl p-6 bg-white">
		<Dialog.Header>
			<Dialog.Title class="text-base font-extrabold text-slate-900 flex items-center gap-2">
				<div class="w-8 h-8 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center">
					<AlertTriangle class="w-4 h-4" />
				</div>
				{t('comm_delete_title')}
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 mt-1.5">
				{t('comm_delete_confirm')}
			</Dialog.Description>
		</Dialog.Header>

		{#if deleteTarget}
			<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80 text-xs mt-2">
				<div class="font-bold text-slate-800">{deleteTarget.name}</div>
				<div class="text-slate-500 mt-0.5 font-mono">
					{ruleTypeLabel(deleteTarget.rule_type)} · {formatNumber(deleteTarget.commission_pct)}%
				</div>
			</div>
		{/if}

		<Dialog.Footer class="mt-4 flex items-center justify-end gap-2">
			<Button
				variant="outline"
				class="rounded-xl text-xs cursor-pointer"
				onclick={() => (deleteModalOpen = false)}
				disabled={deleting}
			>
				{t('cancel')}
			</Button>
			<Button
				class="rounded-xl text-xs font-bold bg-rose-600 hover:bg-rose-700 text-white cursor-pointer"
				onclick={executeDelete}
				disabled={deleting}
			>
				{#if deleting}
					<RefreshCw class="w-3.5 h-3.5 mr-1.5 animate-spin" />
				{:else}
					<Trash2 class="w-3.5 h-3.5 mr-1.5" />
				{/if}
				{t('delete')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
