<script lang="ts">
	import type { AlertStatus, FraudAlert, FraudScoreResult, SimulatorInput, SimulatorPreset } from './types';
	import { STATUS_META } from './constants';
	import { getAlertTypeMeta, getEffectiveRuleBreakdown } from './helpers';
	import FraudHeaderBanner from './_components/FraudHeaderBanner.svelte';
	import FraudKpiCards from './_components/FraudKpiCards.svelte';
	import FraudScoreSimulator from './_components/FraudScoreSimulator.svelte';
	import FraudFilterBar from './_components/FraudFilterBar.svelte';
	import FraudAlertsQueue from './_components/FraudAlertsQueue.svelte';
	import ManualAlertModal from './_components/ManualAlertModal.svelte';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card } from '$lib/components/ui/card/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Search } from 'lucide-svelte';


	let isBn = $derived(i18n.isBangla);



	// Alerts state
	let alerts = $state<FraudAlert[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let updatingAlertId = $state<string | null>(null);
	let blockingIPForAlert = $state<string | null>(null);
	let blockedIPs = $state<Record<string, boolean>>({});

	// Filters state
	let statusFilter = $state<'all' | AlertStatus>('all');
	let highRiskOnly = $state(false);
	let searchQuery = $state('');

	// 5-Rule Simulator state
	let sim = $state<SimulatorInput>({
		amount_bdt: 6500,
		payment_method: 'cod',
		orders_last_10m: 3,
		new_device: true,
		geo_distance_km: 12,
		coupon_attempts_24h: 1
	});
	let activePreset = $state<string | null>(null);
	let scoring = $state(false);
	let savingScoreAlert = $state(false);
	let scoreResult = $state<FraudScoreResult | null>(null);

	// Manual Alert Modal state
	let showManualModal = $state(false);
	let creatingManual = $state(false);
	let manualForm = $state({
		alert_type: 'manual_flag',
		risk_score: 75,
		ip: '',
		rule: '',
		note: ''
	});

	// Helpers

	// Derived KPI metrics
	let totalCount = $derived(alerts.length);
	let openCount = $derived(alerts.filter((a) => a.status === 'open').length);
	let investigatingCount = $derived(alerts.filter((a) => a.status === 'investigating').length);
	let resolvedCount = $derived(alerts.filter((a) => a.status === 'resolved').length);
	let dismissedCount = $derived(alerts.filter((a) => a.status === 'dismissed').length);
	let highRiskCount = $derived(alerts.filter((a) => a.risk_score >= 70).length);

	// Derived filtered alerts
	let filteredAlerts = $derived(
		alerts.filter((al) => {
			if (statusFilter !== 'all' && al.status !== statusFilter) return false;
			if (highRiskOnly && al.risk_score < 70) return false;

			const q = searchQuery.trim().toLowerCase();
			if (!q) return true;

			const meta = getAlertTypeMeta(al.alert_type);
			const typeLabel = (meta.label || '').toLowerCase();
			const typeLabelBn = (meta.labelBn || '').toLowerCase();
			const typeLabelEn = (meta.labelEn || '').toLowerCase();
			const detailsStr =
				typeof al.details === 'string'
					? al.details.toLowerCase()
					: JSON.stringify(al.details || {}).toLowerCase();

			return (
				(al.alert_type || '').toLowerCase().includes(q) ||
				typeLabel.includes(q) ||
				typeLabelBn.includes(q) ||
				typeLabelEn.includes(q) ||
				(al.user_name || '').toLowerCase().includes(q) ||
				(al.user_phone || '').toLowerCase().includes(q) ||
				(al.order_number || '').toLowerCase().includes(q) ||
				(al.resolved_by_name || '').toLowerCase().includes(q) ||
				detailsStr.includes(q)
			);
		})
	);

	let hasActiveFilters = $derived(
		statusFilter !== 'all' || highRiskOnly || searchQuery.trim().length > 0
	);

	let breakdownItems = $derived(getEffectiveRuleBreakdown(scoreResult, sim));
	let blockThreshold = $derived(scoreResult?.block_threshold ?? 75);

	// API Actions
	async function loadAlerts(showToast = false) {
		try {
			if (showToast) {
				refreshing = true;
			} else {
				loading = true;
			}
			const res = await api.get<FraudAlert[]>('/admin/fraud/alerts');
			if (res.success && Array.isArray(res.data)) {
				alerts = res.data;
				if (showToast) toast.success(isBn ? 'ফ্রড অ্যালার্ট তালিকা রিফ্রেশ হয়েছে' : 'Fraud alerts refreshed');
			} else if (res.success && !res.data) {
				alerts = [];
			} else {
				toast.error(res.error || (isBn ? 'অ্যালার্ট তালিকা লোড করতে ব্যর্থ হয়েছে' : 'Failed to load alerts'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Failed to communicate with server');
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	async function updateAlertStatus(id: string, status: AlertStatus) {
		try {
			updatingAlertId = id;
			const res = await api.put(`/admin/fraud/alerts/${id}`, { status });
			if (res.success) {
				const sMeta = STATUS_META[status];
				const label = sMeta ? (isBn ? sMeta.labelBn : sMeta.labelEn) : status;
				toast.success(isBn ? `অ্যালার্ট স্ট্যাটাস "${label}" হিসেবে আপডেট হয়েছে` : `Alert status updated to "${label}"`);
				await loadAlerts(false);
			} else {
				toast.error(res.error || (isBn ? 'অ্যালার্ট আপডেট করতে ব্যর্থ হয়েছে' : 'Failed to update alert'));
			}
		} catch {
			toast.error(isBn ? 'অ্যালার্ট আপডেট করার সময় সার্ভারে সমস্যা হয়েছে' : 'Server error while updating alert');
		} finally {
			updatingAlertId = null;
		}
	}

	async function blockAlertIP(al: FraudAlert, ip: string) {
		try {
			blockingIPForAlert = al.id;
			const typeLabel = getAlertTypeMeta(al.alert_type).label;
			const res = await api.post('/admin/security/blocked-ips', {
				ip_address: ip,
				block_type: 'Permanent',
				reason: isBn ? `ফ্রড অ্যালার্ট (${typeLabel}, রিস্ক ${al.risk_score}/100) থেকে ১-ক্লিক ব্লক` : `1-click block from fraud alert (${typeLabel}, risk ${al.risk_score}/100)`
			});
			if (res.success) {
				blockedIPs = { ...blockedIPs, [ip]: true };
				toast.success(isBn ? `IP ${ip} স্থায়ীভাবে ব্লকলিস্টে যুক্ত হয়েছে` : `IP ${ip} added to permanent blocklist`);
			} else {
				toast.error(res.error || (isBn ? `IP ${ip} ব্লক করতে ব্যর্থ হয়েছে` : `Failed to block IP ${ip}`));
			}
		} catch {
			toast.error(isBn ? 'IP ব্লক করার সময় সার্ভারে যোগাযোগ করা যায়নি' : 'Failed to reach server while blocking IP');
		} finally {
			blockingIPForAlert = null;
		}
	}

	async function runScorer(saveAlert = false) {
		try {
			if (saveAlert) {
				savingScoreAlert = true;
			} else {
				scoring = true;
			}
			const payload = {
				amount_bdt: Number(sim.amount_bdt) || 0,
				payment_method: sim.payment_method,
				orders_last_10m: Number(sim.orders_last_10m) || 0,
				new_device: Boolean(sim.new_device),
				geo_distance_km: Number(sim.geo_distance_km) || 0,
				coupon_attempts_24h: Number(sim.coupon_attempts_24h) || 0,
				save_alert: saveAlert
			};
			const res = await api.post<FraudScoreResult>('/admin/fraud/score', payload);
			if (res.success && res.data) {
				scoreResult = res.data;
				if (saveAlert) {
					toast.success(isBn ? 'সিমুলেশন ফলাফল ফ্রড অ্যালার্ট হিসেবে সংরক্ষিত হয়েছে' : 'Simulation result saved as fraud alert');
					await loadAlerts(false);
				}
			} else {
				toast.error(res.error || (isBn ? 'রিস্ক স্কোর হিসাব করতে ব্যর্থ হয়েছে' : 'Failed to calculate risk score'));
			}
		} catch {
			toast.error(isBn ? 'স্কোর ইঞ্জিনের সাথে যোগাযোগ করতে সমস্যা হয়েছে' : 'Failed to connect to risk engine');
		} finally {
			scoring = false;
			savingScoreAlert = false;
		}
	}

	async function applyPreset(preset: SimulatorPreset) {
		activePreset = preset.id;
		sim = { ...preset.values };
		await runScorer(false);
	}

	function openManualModal() {
		manualForm = {
			alert_type: 'manual_flag',
			risk_score: 75,
			ip: '',
			rule: '',
			note: ''
		};
		showManualModal = true;
	}

	function closeManualModal() {
		if (!creatingManual) {
			showManualModal = false;
		}
	}

	async function submitManualAlert(e: Event) {
		e.preventDefault();
		const clampedScore = Math.max(0, Math.min(100, Math.round(Number(manualForm.risk_score) || 0)));
		const details: Record<string, string> = {};
		if (manualForm.ip.trim()) details.ip = manualForm.ip.trim();
		if (manualForm.rule.trim()) details.rule = manualForm.rule.trim();
		if (manualForm.note.trim()) details.note = manualForm.note.trim();

		try {
			creatingManual = true;
			const res = await api.post('/admin/fraud/alerts', {
				alert_type: manualForm.alert_type,
				risk_score: clampedScore,
				details
			});
			if (res.success) {
				toast.success(isBn ? 'নতুন ম্যানুয়াল ফ্রড অ্যালার্ট যুক্ত হয়েছে' : 'New manual fraud alert added');
				showManualModal = false;
				await loadAlerts(false);
			} else {
				toast.error(res.error || (isBn ? 'ম্যানুয়াল অ্যালার্ট তৈরি করতে ব্যর্থ হয়েছে' : 'Failed to create manual alert'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Failed to communicate with server');
		} finally {
			creatingManual = false;
		}
	}

	function resetFilters() {
		statusFilter = 'all';
		highRiskOnly = false;
		searchQuery = '';
	}

	function handleWindowKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && showManualModal) {
			closeManualModal();
		}
	}

	onMount(() => {
		loadAlerts(false);
	});
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<svelte:head>
	<title>{isBn ? 'ফ্রড ডিটেকশন ও ৫-রুল রিস্ক ইঞ্জিন | KAZI Admin' : 'Fraud Detection & 5-Rule Risk Engine | KAZI Admin'}</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6 pb-10">
	<!-- 1. Header Banner -->
	<FraudHeaderBanner
		{isBn}
		{loading}
		{refreshing}
		{scoring}
		{openCount}
		{loadAlerts}
		{openManualModal}
	/>

	<!-- 2. 4 Clickable KPI Summary Cards -->
	<FraudKpiCards
		{isBn}
		bind:statusFilter
		bind:highRiskOnly
		{totalCount}
		{openCount}
		{investigatingCount}
		{resolvedCount}
		{highRiskCount}
		{resetFilters}
	/>

	<!-- 3. True 5-Rule Live Fraud Score Simulator Card -->
	<FraudScoreSimulator
		{isBn}
		bind:sim
		bind:activePreset
		{scoring}
		{savingScoreAlert}
		{scoreResult}
		{breakdownItems}
		{blockThreshold}
		{runScorer}
		{applyPreset}
	/>

	<!-- 4. Search & Status Filter Bar -->
	<FraudFilterBar
		{isBn}
		{alerts}
		bind:statusFilter
		bind:highRiskOnly
		bind:searchQuery
		{totalCount}
		{openCount}
		{investigatingCount}
		{resolvedCount}
		{dismissedCount}
	/>

	<!-- 5. Formatted Alerts Queue -->
	<FraudAlertsQueue
		{isBn}
		{alerts}
		{loading}
		{updatingAlertId}
		{blockingIPForAlert}
		{blockedIPs}
		{filteredAlerts}
		{hasActiveFilters}
		{updateAlertStatus}
		{blockAlertIP}
		{resetFilters}
	/>
</div>

<!-- 6. Manual Flag / Create Alert Modal -->
<ManualAlertModal
	{isBn}
	{showManualModal}
	{creatingManual}
	bind:manualForm
	{closeManualModal}
	{submitManualAlert}
/>
