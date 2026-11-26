<script lang="ts">
	import type { AlertStatus, FraudAlert, FraudScoreResult, SimulatorInput, SimulatorPreset, UserFraudProfile } from './types';
	import { STATUS_META } from './constants';
	import { getAlertTypeMeta, getEffectiveRuleBreakdown } from './helpers';
	import FraudHeaderBanner from './_components/FraudHeaderBanner.svelte';
	import FraudKpiCards from './_components/FraudKpiCards.svelte';
	import FraudScoreSimulator from './_components/FraudScoreSimulator.svelte';
	import FraudFilterBar from './_components/FraudFilterBar.svelte';
	import FraudAlertsQueue from './_components/FraudAlertsQueue.svelte';
	import ManualAlertModal from './_components/ManualAlertModal.svelte';
	import CustomerTrustModal from './_components/CustomerTrustModal.svelte';
	import SuspendUserModal from './_components/SuspendUserModal.svelte';
	import CancelOrderModal from './_components/CancelOrderModal.svelte';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { i18n, t } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	// Alerts state
	let alerts = $state<FraudAlert[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let updatingAlertId = $state<string | null>(null);
	let blockingIPForAlert = $state<string | null>(null);
	let blockedIPs = $state<Record<string, boolean>>({});

	// Multi-select and bulk actions
	let selectedAlertIds = $state<Set<string>>(new Set());

	// Audio alerts state
	let audioEnabled = $state(false);

	// Modal states: Customer Trust History
	let showTrustModal = $state(false);
	let trustLoading = $state(false);
	let trustProfile = $state<UserFraudProfile | null>(null);
	let targetUserId = $state<string | null>(null);
	let targetUserName = $state<string | null>(null);
	let targetUserPhone = $state<string | null>(null);

	// Modal states: Suspend User
	let showSuspendModal = $state(false);
	let suspending = $state(false);
	let suspendingUserId = $state<string | null>(null);

	// Modal states: Cancel Fraud Order
	let showCancelOrderModal = $state(false);
	let cancellingOrder = $state(false);
	let targetOrderId = $state<string | null>(null);
	let targetOrderNumber = $state<string | null>(null);
	let cancellingOrderId = $state<string | null>(null);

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

	// Derived KPI metrics
	let totalCount = $derived(alerts.length);
	let openCount = $derived(alerts.filter((a) => a.status === 'open').length);
	let investigatingCount = $derived(alerts.filter((a) => a.status === 'investigating').length);
	let resolvedCount = $derived(alerts.filter((a) => a.status === 'resolved').length);
	let dismissedCount = $derived(alerts.filter((a) => a.status === 'dismissed').length);
	let highRiskCount = $derived(alerts.filter((a) => a.risk_score >= 70).length);

	// Derived financial loss prevented
	let estimatedSavingsBdt = $derived(
		alerts.reduce((acc, al) => {
			if (al.status === 'resolved') {
				const d = typeof al.details === 'object' && al.details !== null ? (al.details as Record<string, unknown>) : {};
				const amt = Number(d.amount_bdt || d.order_amount || d.amount) || 0;
				return acc + (amt > 0 ? amt : 1500);
			}
			return acc;
		}, 0)
	);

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

	// Web Audio Synthesizer for High-Risk Alerts
	function playAlertBeep() {
		if (!audioEnabled || typeof window === 'undefined') return;
		try {
			const AudioContextClass = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
			if (!AudioContextClass) return;
			const ctx = new AudioContextClass();
			const osc = ctx.createOscillator();
			const gain = ctx.createGain();
			osc.type = 'triangle';
			osc.frequency.setValueAtTime(880, ctx.currentTime);
			osc.frequency.exponentialRampToValueAtTime(440, ctx.currentTime + 0.25);
			gain.gain.setValueAtTime(0.25, ctx.currentTime);
			gain.gain.exponentialRampToValueAtTime(0.01, ctx.currentTime + 0.25);
			osc.connect(gain);
			gain.connect(ctx.destination);
			osc.start();
			osc.stop(ctx.currentTime + 0.25);
		} catch {
			// Autoplay policy or unsupported audio context
		}
	}

	function toggleAudio() {
		audioEnabled = !audioEnabled;
		if (typeof window !== 'undefined') {
			try {
				localStorage.setItem('kazi_fraud_audio_alerts', String(audioEnabled));
			} catch {
				// localStorage unavailable
			}
		}
		if (audioEnabled) {
			playAlertBeep();
			toast.success(isBn ? 'জরুরি অডিও সতর্কতা চালু হয়েছে' : 'High-risk audio alert enabled');
		} else {
			toast.info(isBn ? 'অডিও সতর্কতা নিঃশব্দ করা হয়েছে' : 'Audio alert muted');
		}
	}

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
				const hasHighRiskOpen = alerts.some((a) => a.risk_score >= 70 && a.status === 'open');
				if (hasHighRiskOpen && audioEnabled) {
					playAlertBeep();
				}
				if (showToast) toast.success(t('fraud_alerts_refreshed'));
			} else if (res.success && !res.data) {
				alerts = [];
			} else {
				toast.error(res.error || (t('failed_to_load_alerts')));
			}
		} catch {
			toast.error(t('failed_to_communicate_with_server'));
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
				toast.error(res.error || (t('failed_to_update_alert')));
			}
		} catch {
			toast.error(t('server_error_while_updating_alert'));
		} finally {
			updatingAlertId = null;
		}
	}

	async function bulkUpdateStatus(status: AlertStatus) {
		if (selectedAlertIds.size === 0) return;
		try {
			const res = await api.post('/admin/fraud/alerts/bulk', {
				ids: Array.from(selectedAlertIds),
				status
			});
			if (res.success) {
				const sMeta = STATUS_META[status];
				const label = sMeta ? (isBn ? sMeta.labelBn : sMeta.labelEn) : status;
				toast.success(isBn 
					? `${selectedAlertIds.size}টি অ্যালার্ট "${label}" করা হয়েছে` 
					: `${selectedAlertIds.size} alerts updated to ${label}`);
				selectedAlertIds = new Set();
				await loadAlerts(false);
			} else {
				toast.error(res.error || (isBn ? 'বাল্ক আপডেট ব্যর্থ হয়েছে' : 'Bulk update failed'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভার যোগাযোগে ত্রুটি হয়েছে' : 'Failed to update alerts in bulk');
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
			toast.error(t('failed_to_reach_server_while_blocking_ip'));
		} finally {
			blockingIPForAlert = null;
		}
	}

	// Customer Trust History
	async function openTrustModal(userId: string, userName?: string | null, userPhone?: string | null) {
		if (!userId) return;
		targetUserId = userId;
		targetUserName = userName || null;
		targetUserPhone = userPhone || null;
		trustProfile = null;
		trustLoading = true;
		showTrustModal = true;
		try {
			const res = await api.get<UserFraudProfile>(`/admin/fraud/user-profile/${userId}`);
			if (res.success && res.data) {
				trustProfile = res.data;
			} else {
				toast.error(res.error || (isBn ? 'গ্রাহকের হিস্ট্রি লোড করা সম্ভব হয়নি' : 'Failed to load user fraud profile'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভার যোগাযোগে ত্রুটি হয়েছে' : 'Failed to reach server');
		} finally {
			trustLoading = false;
		}
	}

	function closeTrustModal() {
		showTrustModal = false;
		trustProfile = null;
	}

	// Customer Direct Suspend
	function openSuspendModal(userId: string, userName?: string | null, userPhone?: string | null) {
		if (!userId) return;
		targetUserId = userId;
		targetUserName = userName || null;
		targetUserPhone = userPhone || null;
		showTrustModal = false;
		showSuspendModal = true;
	}

	function closeSuspendModal() {
		if (!suspending) {
			showSuspendModal = false;
		}
	}

	async function handleConfirmSuspend(status: 'suspended' | 'banned', reason: string) {
		if (!targetUserId) return;
		try {
			suspending = true;
			suspendingUserId = targetUserId;
			const res = await api.post(`/admin/fraud/suspend-user/${targetUserId}`, { status, reason });
			if (res.success) {
				toast.success(isBn 
					? `গ্রাহক সফলভাবে "${status === 'banned' ? 'স্থায়ীভাবে নিষিদ্ধ' : 'স্থগিত'}" করা হয়েছে এবং খোলা অ্যালার্টগুলো রেজলভড হয়েছে` 
					: `User ${status} successfully and active alerts resolved`);
				showSuspendModal = false;
				await loadAlerts(false);
			} else {
				toast.error(res.error || (isBn ? 'গ্রাহক স্থগিত করা সম্ভব হয়নি' : 'Failed to suspend user'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভার যোগাযোগে ত্রুটি হয়েছে' : 'Failed to reach server');
		} finally {
			suspending = false;
			suspendingUserId = null;
		}
	}

	// Cancel Fraud Order
	function openCancelOrderModal(orderId: string, orderNumber?: string | null) {
		if (!orderId) return;
		targetOrderId = orderId;
		targetOrderNumber = orderNumber || null;
		showCancelOrderModal = true;
	}

	function closeCancelOrderModal() {
		if (!cancellingOrder) {
			showCancelOrderModal = false;
		}
	}

	async function handleConfirmCancelOrder(reason: string) {
		if (!targetOrderId) return;
		try {
			cancellingOrder = true;
			cancellingOrderId = targetOrderId;
			const res = await api.post(`/admin/fraud/cancel-order/${targetOrderId}`, { reason });
			if (res.success) {
				toast.success(isBn 
					? 'অর্ডারটি সফলভাবে বাতিল করা হয়েছে (রান্না ও ডেলিভারি রোধ হয়েছে)' 
					: 'Fraudulent order cancelled successfully');
				showCancelOrderModal = false;
				await loadAlerts(false);
			} else {
				toast.error(res.error || (isBn ? 'অর্ডার বাতিল করতে সমস্যা হয়েছে' : 'Failed to cancel order'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভার যোগাযোগে ত্রুটি হয়েছে' : 'Failed to reach server');
		} finally {
			cancellingOrder = false;
			cancellingOrderId = null;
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
					toast.success(t('simulation_result_saved_as_fraud_alert'));
					await loadAlerts(false);
				}
			} else {
				toast.error(res.error || (t('failed_to_calculate_risk_score')));
			}
		} catch {
			toast.error(t('failed_to_connect_to_risk_engine'));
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
				toast.success(t('new_manual_fraud_alert_added'));
				showManualModal = false;
				await loadAlerts(false);
			} else {
				toast.error(res.error || (t('failed_to_create_manual_alert')));
			}
		} catch {
			toast.error(t('failed_to_communicate_with_server'));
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
		if (e.key === 'Escape') {
			if (showManualModal) closeManualModal();
			if (showTrustModal) closeTrustModal();
			if (showSuspendModal) closeSuspendModal();
			if (showCancelOrderModal) closeCancelOrderModal();
		}
	}

	onMount(() => {
		try {
			const saved = localStorage.getItem('kazi_fraud_audio_alerts');
			if (saved === 'true') audioEnabled = true;
		} catch {
			// ignore
		}
		loadAlerts(false);
	});
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<svelte:head>
	<title>{t('fraud_detection_5rule_risk_engine_kazi_admin')}</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6 pb-10">
	<!-- 1. Header Banner with Loss Prevented & Audio Toggle -->
	<FraudHeaderBanner
		{isBn}
		{loading}
		{refreshing}
		{scoring}
		{openCount}
		lossPrevented={estimatedSavingsBdt}
		{audioEnabled}
		{toggleAudio}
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
		lossPrevented={estimatedSavingsBdt}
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

	<!-- 5. Formatted Alerts Queue with Multi-Select, Bulk Actions & Direct Interventions -->
	<FraudAlertsQueue
		{isBn}
		{alerts}
		{loading}
		{updatingAlertId}
		{blockingIPForAlert}
		{cancellingOrderId}
		{suspendingUserId}
		{blockedIPs}
		{filteredAlerts}
		{hasActiveFilters}
		bind:selectedAlertIds
		{updateAlertStatus}
		{blockAlertIP}
		{openTrustModal}
		{openSuspendModal}
		{openCancelOrderModal}
		{bulkUpdateStatus}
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

<!-- 7. Customer Trust History Mini-Modal -->
<CustomerTrustModal
	{isBn}
	show={showTrustModal}
	loading={trustLoading}
	profile={trustProfile}
	userName={targetUserName}
	userPhone={targetUserPhone}
	closeModal={closeTrustModal}
	onSuspendUser={() => {
		if (targetUserId) {
			openSuspendModal(targetUserId, targetUserName, targetUserPhone);
		}
	}}
/>

<!-- 8. Suspend / Ban Customer Modal -->
<SuspendUserModal
	{isBn}
	show={showSuspendModal}
	submitting={suspending}
	userName={targetUserName}
	userPhone={targetUserPhone}
	closeModal={closeSuspendModal}
	onConfirm={handleConfirmSuspend}
/>

<!-- 9. Cancel Fraud Order Modal -->
<CancelOrderModal
	{isBn}
	show={showCancelOrderModal}
	submitting={cancellingOrder}
	orderNumber={targetOrderNumber}
	closeModal={closeCancelOrderModal}
	onConfirm={handleConfirmCancelOrder}
/>
