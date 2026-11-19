<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import {
		ShieldAlert,
		ShieldCheck,
		ShieldBan,
		CheckCircle2,
		XCircle,
		Zap,
		RefreshCw,
		Plus,
		SlidersHorizontal,
		Search,
		X,
		AlertTriangle,
		Eye,
		RotateCcw,
		BookmarkPlus,
		Clock,
		User,
		Phone,
		ShoppingBag,
		Globe,
		Sparkles,
		Flame,
		Info,
		Loader2,
		Smartphone,
		MapPin,
		Ticket,
		Activity
	} from 'lucide-svelte';

	type AlertStatus = 'open' | 'investigating' | 'resolved' | 'dismissed';

	interface FraudAlert {
		id: string;
		user_id?: string | null;
		user_name?: string | null;
		user_phone?: string | null;
		order_id?: string | null;
		order_number?: string | null;
		alert_type: string;
		risk_score: number;
		details: Record<string, unknown> | string | null;
		status: AlertStatus;
		resolved_by?: string | null;
		resolved_by_name?: string | null;
		created_at: string;
		updated_at?: string;
	}

	interface RuleBreakdownItem {
		rule: string;
		label: string;
		points: number;
		triggered: boolean;
	}

	interface FraudScoreResult {
		risk_score: number;
		verdict: 'allow' | 'review' | 'block';
		block_threshold?: number;
		reasons?: string[];
		rule_breakdown?: RuleBreakdownItem[];
		alert_id?: string;
	}

	interface SimulatorInput {
		amount_bdt: number;
		payment_method: 'cod' | 'bkash' | 'nagad' | 'card' | 'wallet';
		orders_last_10m: number;
		new_device: boolean;
		geo_distance_km: number;
		coupon_attempts_24h: number;
	}

	let isBn = $derived(i18n.isBangla);

	interface SimulatorPreset {
		id: string;
		labelBn: string;
		labelEn: string;
		badgeBn: string;
		badgeEn: string;
		values: SimulatorInput;
	}

	const SIM_PRESETS: SimulatorPreset[] = [
		{
			id: 'normal',
			labelBn: 'সাধারণ অর্ডার',
			labelEn: 'Normal Order',
			badgeBn: 'নিরাপদ',
			badgeEn: 'Safe',
			values: {
				amount_bdt: 1450,
				payment_method: 'bkash',
				orders_last_10m: 1,
				new_device: false,
				geo_distance_km: 3,
				coupon_attempts_24h: 0
			}
		},
		{
			id: 'high_cod_velocity',
			labelBn: 'হাই-ভ্যালু COD + ভেলোসিটি',
			labelEn: 'High-Value COD + Velocity',
			badgeBn: 'হাই-রিস্ক',
			badgeEn: 'High Risk',
			values: {
				amount_bdt: 8500,
				payment_method: 'cod',
				orders_last_10m: 4,
				new_device: true,
				geo_distance_km: 12,
				coupon_attempts_24h: 1
			}
		},
		{
			id: 'coupon_abuse',
			labelBn: 'কুপন অপব্যবহার',
			labelEn: 'Coupon Abuse',
			badgeBn: 'রিভিউ',
			badgeEn: 'Review',
			values: {
				amount_bdt: 2600,
				payment_method: 'cod',
				orders_last_10m: 2,
				new_device: true,
				geo_distance_km: 6,
				coupon_attempts_24h: 6
			}
		},
		{
			id: 'geo_extreme',
			labelBn: 'জিও-মিসম্যাচ + সব রুল',
			labelEn: 'Geo-Mismatch + All Rules',
			badgeBn: 'ব্লক',
			badgeEn: 'Block',
			values: {
				amount_bdt: 12500,
				payment_method: 'cod',
				orders_last_10m: 5,
				new_device: true,
				geo_distance_km: 65,
				coupon_attempts_24h: 5
			}
		}
	];

	const ALERT_TYPE_META: Record<string, { labelBn: string; labelEn: string; color: string }> = {
		velocity: {
			labelBn: 'ভেলোসিটি অ্যালার্ট',
			labelEn: 'Velocity Alert',
			color:
				'bg-orange-100 text-orange-800 border-orange-200 dark:bg-orange-950/60 dark:text-orange-300 dark:border-orange-800/70'
		},
		promo_abuse: {
			labelBn: 'কুপন অপব্যবহার',
			labelEn: 'Promo Abuse',
			color:
				'bg-purple-100 text-purple-800 border-purple-200 dark:bg-purple-950/60 dark:text-purple-300 dark:border-purple-800/70'
		},
		high_value_cod: {
			labelBn: 'হাই-ভ্যালু COD',
			labelEn: 'High-Value COD',
			color:
				'bg-rose-100 text-rose-800 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800/70'
		},
		geo_mismatch: {
			labelBn: 'জিও-মিসম্যাচ',
			labelEn: 'Geo-Mismatch',
			color:
				'bg-sky-100 text-sky-800 border-sky-200 dark:bg-sky-950/60 dark:text-sky-300 dark:border-sky-800/70'
		},
		manual_flag: {
			labelBn: 'ম্যানুয়াল ফ্ল্যাগ',
			labelEn: 'Manual Flag',
			color:
				'bg-indigo-100 text-indigo-800 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800/70'
		},
		new_device: {
			labelBn: 'অপরিচিত ডিভাইস',
			labelEn: 'Unknown Device',
			color:
				'bg-amber-100 text-amber-800 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800/70'
		},
		risk_engine: {
			labelBn: 'অটো রিস্ক স্কোর',
			labelEn: 'Auto Risk Engine',
			color:
				'bg-rose-100 text-rose-800 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800/70'
		}
	};

	const STATUS_META: Record<AlertStatus, { labelBn: string; labelEn: string; badge: string }> = {
		open: {
			labelBn: 'ওপেন',
			labelEn: 'Open',
			badge:
				'bg-rose-100 text-rose-700 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800/70'
		},
		investigating: {
			labelBn: 'তদন্তাধীন',
			labelEn: 'Investigating',
			badge:
				'bg-amber-100 text-amber-700 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800/70'
		},
		resolved: {
			labelBn: 'সমাধানকৃত',
			labelEn: 'Resolved',
			badge:
				'bg-emerald-100 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800/70'
		},
		dismissed: {
			labelBn: 'বাতিলকৃত',
			labelEn: 'Dismissed',
			badge:
				'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
		}
	};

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
	function parseDetails(raw: FraudAlert['details']): Record<string, unknown> {
		if (!raw) return {};
		if (typeof raw === 'string') {
			try {
				const parsed = JSON.parse(raw);
				return parsed && typeof parsed === 'object' && !Array.isArray(parsed)
					? (parsed as Record<string, unknown>)
					: { note: raw };
			} catch {
				return { note: raw };
			}
		}
		if (typeof raw === 'object' && !Array.isArray(raw)) {
			return raw;
		}
		return {};
	}

	function getAlertIP(al: FraudAlert): string | null {
		const d = parseDetails(al.details);
		const ipVal = d.ip ?? d.ip_address;
		if (typeof ipVal === 'string' && ipVal.trim().length > 0) {
			return ipVal.trim();
		}
		return null;
	}

	function getAlertTypeMeta(type: string) {
		const key = (type || '').toLowerCase();
		if (ALERT_TYPE_META[key]) {
			const meta = ALERT_TYPE_META[key];
			return {
				label: isBn ? meta.labelBn : meta.labelEn,
				labelBn: meta.labelBn,
				labelEn: meta.labelEn,
				color: meta.color
			};
		}
		const readable = (type || (isBn ? 'অজানা অ্যালার্ট' : 'Unknown Alert'))
			.replace(/_/g, ' ')
			.replace(/\b\w/g, (c) => c.toUpperCase());
		return {
			label: readable,
			labelBn: readable,
			labelEn: readable,
			color:
				'bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
		};
	}

	function getRiskPillClass(score: number): string {
		if (score >= 75) {
			return 'bg-rose-100 text-rose-700 border-rose-200 dark:bg-rose-950/70 dark:text-rose-300 dark:border-rose-800/80';
		}
		if (score >= 45) {
			return 'bg-amber-100 text-amber-700 border-amber-200 dark:bg-amber-950/70 dark:text-amber-300 dark:border-amber-800/80';
		}
		return 'bg-emerald-100 text-emerald-700 border-emerald-200 dark:bg-emerald-950/70 dark:text-emerald-300 dark:border-emerald-800/80';
	}

	function getRiskBarColor(score: number, threshold = 75): string {
		if (score >= threshold) return 'bg-gradient-to-r from-rose-500 to-red-600';
		if (score >= 45) return 'bg-gradient-to-r from-amber-400 to-orange-500';
		return 'bg-gradient-to-r from-emerald-400 to-teal-500';
	}

	interface FormattedDetailBadge {
		key: string;
		label: string;
		value: string;
		mono?: boolean;
		highlight?: boolean;
	}

	function formatDetailBadges(al: FraudAlert): FormattedDetailBadge[] {
		const d = parseDetails(al.details);
		const badges: FormattedDetailBadge[] = [];

		for (const [k, v] of Object.entries(d)) {
			if (v === null || v === undefined || v === '') continue;
			const lk = k.toLowerCase();

			if (lk === 'ip' || lk === 'ip_address') {
				badges.push({ key: k, label: 'IP', value: String(v), mono: true, highlight: true });
			} else if (lk === 'rule') {
				badges.push({ key: k, label: isBn ? 'রুল' : 'Rule', value: String(v), mono: true });
			} else if (lk === 'attempts' || lk === 'coupon_attempts_24h') {
				badges.push({ key: k, label: isBn ? 'চেষ্টা' : 'Attempts', value: isBn ? `${v} বার` : `${v} times` });
			} else if (lk === 'amount_bdt' || lk === 'amount' || lk === 'order_amount') {
				const num = Number(v);
				badges.push({
					key: k,
					label: isBn ? 'অর্ডার মূল্য' : 'Order Value',
					value: Number.isFinite(num) ? `৳${num.toLocaleString('en-BD')}` : `৳${v}`
				});
			} else if (lk === 'orders_last_10m' || lk === 'orders_count') {
				badges.push({ key: k, label: isBn ? '১০ মি. অর্ডার' : '10m Orders', value: isBn ? `${v}টি` : `${v}` });
			} else if (lk === 'geo_distance_km' || lk === 'distance_km') {
				badges.push({ key: k, label: isBn ? 'জিও দূরত্ব' : 'Geo Distance', value: isBn ? `${v} কিমি` : `${v} km` });
			} else if (lk === 'payment_method') {
				badges.push({ key: k, label: isBn ? 'পেমেন্ট' : 'Payment', value: String(v).toUpperCase() });
			} else if (lk === 'new_device') {
				badges.push({ key: k, label: isBn ? 'নতুন ডিভাইস' : 'New Device', value: v ? (isBn ? 'হ্যাঁ' : 'Yes') : (isBn ? 'না' : 'No') });
			} else if (lk === 'verdict') {
				badges.push({ key: k, label: isBn ? 'সিদ্ধান্ত' : 'Verdict', value: String(v).toUpperCase() });
			} else if (lk === 'note' || lk === 'reason' || lk === 'message') {
				badges.push({ key: k, label: isBn ? 'নোট' : 'Notes', value: String(v) });
			} else if (lk === 'reasons' && Array.isArray(v) && v.length > 0) {
				badges.push({ key: k, label: isBn ? 'কারণ' : 'Reasons', value: v.map(String).join(' · ') });
			} else if (Array.isArray(v)) {
				if (v.length > 0) {
					badges.push({
						key: k,
						label: k.replace(/_/g, ' '),
						value: v.map((item) => (typeof item === 'object' ? JSON.stringify(item) : String(item))).join(', ')
					});
				}
			} else if (typeof v === 'boolean') {
				badges.push({ key: k, label: k.replace(/_/g, ' '), value: v ? (isBn ? 'হ্যাঁ' : 'Yes') : (isBn ? 'না' : 'No') });
			} else if (typeof v !== 'object') {
				badges.push({ key: k, label: k.replace(/_/g, ' '), value: String(v) });
			}
		}

		return badges;
	}

	function formatRelativeTime(iso?: string): string {
		if (!iso) return isBn ? 'অজানা সময়' : 'Unknown time';
		const date = new Date(iso);
		if (Number.isNaN(date.getTime())) return iso;
		const diffSec = Math.floor((Date.now() - date.getTime()) / 1000);
		if (diffSec < 60) return isBn ? 'এইমাত্র' : 'Just now';
		const diffMin = Math.floor(diffSec / 60);
		if (diffMin < 60) return isBn ? `${diffMin} মিনিট আগে` : `${diffMin}m ago`;
		const diffHr = Math.floor(diffMin / 60);
		if (diffHr < 24) return isBn ? `${diffHr} ঘণ্টা আগে` : `${diffHr}h ago`;
		const diffDay = Math.floor(diffHr / 24);
		if (diffDay < 7) return isBn ? `${diffDay} দিন আগে` : `${diffDay}d ago`;
		return date.toLocaleDateString('bn-BD', {
			day: 'numeric',
			month: 'short',
			year: 'numeric'
		});
	}

	function formatFullDateTime(iso?: string): string {
		if (!iso) return '';
		const date = new Date(iso);
		if (Number.isNaN(date.getTime())) return iso;
		return date.toLocaleString('en-GB', {
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function getEffectiveRuleBreakdown(result: FraudScoreResult | null): RuleBreakdownItem[] {
		if (!result) return [];
		if (Array.isArray(result.rule_breakdown) && result.rule_breakdown.length > 0) {
			return result.rule_breakdown;
		}
		// Graceful fallback if backend returns legacy payload without rule_breakdown
		return [
			{
				rule: 'high_value_cod',
				label: isBn ? 'হাই-ভ্যালু COD (≥৳৫,০০০)' : 'High-Value COD (≥৳5,000)',
				points: 30,
				triggered: sim.amount_bdt >= 5000 && sim.payment_method === 'cod'
			},
			{
				rule: 'velocity',
				label: isBn ? '১০ মিনিটে অতিরিক্ত অর্ডার (≥৩)' : 'High Velocity Orders (≥3 in 10m)',
				points: 35,
				triggered: sim.orders_last_10m >= 3
			},
			{
				rule: 'new_device',
				label: isBn ? 'অপরিচিত নতুন ডিভাইস' : 'Unknown New Device',
				points: 15,
				triggered: sim.new_device
			},
			{
				rule: 'geo_mismatch',
				label: isBn ? 'জিও-মিসম্যাচ (>২৫ কিমি)' : 'Geo-Mismatch (>25 km)',
				points: 25,
				triggered: sim.geo_distance_km > 25
			},
			{
				rule: 'coupon_abuse',
				label: isBn ? '২৪ ঘণ্টায় কুপন অপব্যবহার (≥৪)' : 'Coupon Abuse in 24h (≥4 attempts)',
				points: 20,
				triggered: sim.coupon_attempts_24h >= 4
			}
		];
	}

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

	let breakdownItems = $derived(getEffectiveRuleBreakdown(scoreResult));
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
	<div
		class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs p-5 sm:p-6"
	>
		<div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
			<div class="flex items-start sm:items-center gap-3.5">
				<div
					class="w-12 h-12 rounded-2xl bg-rose-50 dark:bg-rose-950/60 border border-rose-200/70 dark:border-rose-800/70 flex items-center justify-center text-rose-600 dark:text-rose-400 shrink-0 shadow-xs"
				>
					<ShieldAlert class="w-6 h-6" />
				</div>
				<div>
					<div class="flex items-center gap-2.5 flex-wrap">
						<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
							{isBn ? 'ফ্রড ডিটেকশন ও ৫-রুল রিস্ক ইঞ্জিন' : 'Fraud Detection & 5-Rule Risk Engine'}
						</h1>
						<Badge
							class="bg-rose-100 text-rose-700 border border-rose-200 dark:bg-rose-950/70 dark:text-rose-300 dark:border-rose-800/80 text-[11px] font-bold"
						>
							{openCount} {isBn ? 'ওপেন অ্যালার্ট' : 'Open Alerts'}
						</Badge>
					</div>
					<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
						{isBn ? 'হাই-ভ্যালু COD, ভেলোসিটি, নতুন ডিভাইস, জিও-মিসম্যাচ এবং কুপন অপব্যবহার রিয়েলটাইম মনিটরিং ও রিস্ক স্কোরিং' : 'Real-time monitoring and risk scoring for high-value COD, velocity, new devices, geo-mismatches, and coupon abuse'}
					</p>
				</div>
			</div>

			<div class="flex items-center gap-2 flex-wrap">
				<a
					href="/admin/settings/fraud-check"
					class="inline-flex items-center gap-1.5 h-9 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs font-semibold transition-colors"
				>
					<SlidersHorizontal class="w-3.5 h-3.5 text-slate-500 dark:text-slate-400" />
					<span>{isBn ? 'ফ্রড রুল সেটিংস' : 'Fraud Rule Settings'}</span>
				</a>

				<a
					href="/admin/security/ip-block"
					class="inline-flex items-center gap-1.5 h-9 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs font-semibold transition-colors"
				>
					<ShieldBan class="w-3.5 h-3.5 text-rose-500 dark:text-rose-400" />
					<span>{isBn ? 'IP ব্লকলিস্ট' : 'IP Blocklist'}</span>
				</a>

				<Button
					type="button"
					variant="outline"
					onclick={() => loadAlerts(true)}
					disabled={loading || refreshing}
					class="h-9 px-3.5 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 text-xs font-semibold cursor-pointer"
				>
					<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin text-rose-500' : ''}" />
					<span>{isBn ? 'রিফ্রেশ' : 'Refresh'}</span>
				</Button>

				<Button
					type="button"
					onclick={openManualModal}
					class="h-9 px-4 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold shadow-sm shadow-rose-600/20 cursor-pointer"
				>
					<Plus class="w-4 h-4 mr-1" />
					<span>{isBn ? 'ম্যানুয়াল অ্যালার্ট' : 'Manual Alert'}</span>
				</Button>
			</div>
		</div>
	</div>

	<!-- 2. 4 Clickable KPI Summary Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<!-- Total Alerts -->
		<button
			type="button"
			onclick={resetFilters}
			class="text-left rounded-2xl p-4 sm:p-5 bg-white dark:bg-slate-900 border transition-all cursor-pointer hover:shadow-sm {statusFilter ===
				'all' && !highRiskOnly
				? 'border-slate-900 dark:border-slate-300 ring-2 ring-slate-900/10 dark:ring-slate-300/15'
				: 'border-slate-200/80 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700'}"
		>
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500 dark:text-slate-400">{isBn ? "মোট অ্যালার্ট" : "Total Alerts"}</span>
				<span
					class="w-8 h-8 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-600 dark:text-slate-300"
				>
					<Activity class="w-4 h-4" />
				</span>
			</div>
			<div class="mt-3 flex items-baseline justify-between">
				<span class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white">
					{totalCount}
				</span>
				<span class="text-[11px] font-semibold text-slate-400 dark:text-slate-500">{isBn ? "সব ফিল্টার রিসেট" : "Reset all filters"}</span>
			</div>
		</button>

		<!-- Open / Urgent -->
		<button
			type="button"
			onclick={() => {
				statusFilter = 'open';
				highRiskOnly = false;
			}}
			class="text-left rounded-2xl p-4 sm:p-5 bg-white dark:bg-slate-900 border transition-all cursor-pointer hover:shadow-sm {statusFilter ===
				'open' && !highRiskOnly
				? 'border-rose-500 ring-2 ring-rose-500/15 dark:border-rose-400'
				: 'border-slate-200/80 dark:border-slate-800 hover:border-rose-300 dark:hover:border-rose-800'}"
		>
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500 dark:text-slate-400">{isBn ? "ওপেন / জরুরি" : "Open / Urgent"}</span>
				<span
					class="w-8 h-8 rounded-xl bg-rose-50 dark:bg-rose-950/60 flex items-center justify-center text-rose-600 dark:text-rose-400"
				>
					<AlertTriangle class="w-4 h-4" />
				</span>
			</div>
			<div class="mt-3 flex items-baseline justify-between">
				<span class="text-2xl sm:text-3xl font-black text-rose-600 dark:text-rose-400">
					{openCount}
				</span>
				<span class="text-[11px] font-semibold text-rose-500 dark:text-rose-400">{isBn ? "তাৎক্ষণিক নজর" : "Needs attention"}</span>
			</div>
		</button>

		<!-- Investigating -->
		<button
			type="button"
			onclick={() => {
				statusFilter = 'investigating';
				highRiskOnly = false;
			}}
			class="text-left rounded-2xl p-4 sm:p-5 bg-white dark:bg-slate-900 border transition-all cursor-pointer hover:shadow-sm {statusFilter ===
				'investigating' && !highRiskOnly
				? 'border-amber-500 ring-2 ring-amber-500/15 dark:border-amber-400'
				: 'border-slate-200/80 dark:border-slate-800 hover:border-amber-300 dark:hover:border-amber-800'}"
		>
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500 dark:text-slate-400">{isBn ? "তদন্তাধীন" : "Investigating"}</span>
				<span
					class="w-8 h-8 rounded-xl bg-amber-50 dark:bg-amber-950/60 flex items-center justify-center text-amber-600 dark:text-amber-400"
				>
					<Eye class="w-4 h-4" />
				</span>
			</div>
			<div class="mt-3 flex items-baseline justify-between">
				<span class="text-2xl sm:text-3xl font-black text-amber-600 dark:text-amber-400">
					{investigatingCount}
				</span>
				<span class="text-[11px] font-semibold text-amber-600/80 dark:text-amber-400/80">{isBn ? "যাচাই চলছে" : "In review"}</span>
			</div>
		</button>

		<!-- High Risk (70+) / Resolved -->
		<button
			type="button"
			onclick={() => {
				statusFilter = 'all';
				highRiskOnly = !highRiskOnly;
			}}
			class="text-left rounded-2xl p-4 sm:p-5 bg-white dark:bg-slate-900 border transition-all cursor-pointer hover:shadow-sm {highRiskOnly
				? 'border-orange-500 ring-2 ring-orange-500/15 dark:border-orange-400'
				: 'border-slate-200/80 dark:border-slate-800 hover:border-orange-300 dark:hover:border-orange-800'}"
		>
			<div class="flex items-center justify-between">
				<span class="text-xs font-bold text-slate-500 dark:text-slate-400">{isBn ? "হাই-রিস্ক (৭০+)" : "High-Risk (70+)"}</span>
				<span
					class="w-8 h-8 rounded-xl bg-orange-50 dark:bg-orange-950/60 flex items-center justify-center text-orange-600 dark:text-orange-400"
				>
					<Flame class="w-4 h-4" />
				</span>
			</div>
			<div class="mt-3 flex items-baseline justify-between gap-2">
				<span class="text-2xl sm:text-3xl font-black text-orange-600 dark:text-orange-400">
					{highRiskCount}
				</span>
				<span
					class="text-[11px] font-semibold text-emerald-600 dark:text-emerald-400 inline-flex items-center gap-1"
				>
					<ShieldCheck class="w-3.5 h-3.5" />
					{isBn ? `সমাধানকৃত: ${resolvedCount}` : `Resolved: ${resolvedCount}`}
				</span>
			</div>
		</button>
	</div>

	<!-- 3. True 5-Rule Live Fraud Score Simulator Card -->
	<Card
		class="rounded-3xl border-rose-200/80 dark:border-rose-900/60 bg-gradient-to-br from-rose-50/40 via-white to-white dark:from-rose-950/25 dark:via-slate-900 dark:to-slate-900 shadow-xs overflow-hidden"
	>
		<CardHeader class="pb-3 border-b border-rose-100/80 dark:border-slate-800/80">
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
				<div>
					<CardTitle
						class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2"
					>
						<Zap class="w-4 h-4 text-rose-600 dark:text-rose-400" />
						<span>{isBn ? '৫-রুল লাইভ ফ্রড স্কোর সিমুলেটর' : '5-Rule Live Fraud Score Simulator'}</span>
					</CardTitle>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{isBn ? 'যেকোনো অর্ডারের ৫টি রিস্ক সিগন্যাল টেস্ট করুন এবং প্রয়োজনে সরাসরি অ্যালার্ট কিউতে সেভ করুন' : 'Test 5 risk signals for any order and directly save to alert queue if needed'}
					</p>
				</div>

				<!-- Quick-Test Scenario Preset Chips -->
				<div class="flex items-center gap-1.5 flex-wrap">
					<span
						class="text-[11px] font-semibold text-slate-400 dark:text-slate-500 inline-flex items-center gap-1 mr-1"
					>
						<Sparkles class="w-3 h-3" /> {isBn ? "কুইক টেস্ট:" : "Quick Test:"}
					</span>
					{#each SIM_PRESETS as preset (preset.id)}
						<button
							type="button"
							onclick={() => applyPreset(preset)}
							disabled={scoring || savingScoreAlert}
							class="text-[11px] font-semibold px-2.5 py-1 rounded-full border transition-all cursor-pointer disabled:opacity-50 {activePreset ===
							preset.id
								? 'bg-rose-600 text-white border-rose-600 shadow-xs'
								: 'bg-white dark:bg-slate-800/90 text-slate-700 dark:text-slate-200 border-slate-200 dark:border-slate-700 hover:border-rose-300 dark:hover:border-rose-700 hover:text-rose-600 dark:hover:text-rose-300'}"
						>
							{isBn ? preset.labelBn : preset.labelEn}
						</button>
					{/each}
				</div>
			</div>
		</CardHeader>

		<CardContent class="p-5 space-y-5">
			<!-- 5-Rule Interactive Inputs Grid -->
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 text-xs">
				<!-- Rule 1: Order Amount + Payment Method -->
				<div
					class="p-3.5 rounded-2xl bg-white dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800 space-y-2.5"
				>
					<div class="flex items-center justify-between">
						<span class="font-bold text-slate-700 dark:text-slate-200">{isBn ? "১. অর্ডার মূল্য ও পেমেন্ট" : "1. Order Amount & Payment"}</span>
						<span class="text-[10px] font-semibold text-slate-400 dark:text-slate-500">{isBn ? "হাই-ভ্যালু COD" : "High-Value COD"}</span>
					</div>
					<div class="grid grid-cols-2 gap-2">
						<div>
							<label for="sim-amount" class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 block mb-1">
								{isBn ? 'অর্ডার মূল্য (৳)' : 'Order Value (৳)'}
							</label>
							<input
								id="sim-amount"
								type="number"
								min="0"
								step="100"
								bind:value={sim.amount_bdt}
								oninput={() => (activePreset = null)}
								class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
							/>
						</div>
						<div>
							<label for="sim-payment" class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 block mb-1">
								{isBn ? 'পেমেন্ট মাধ্যম' : 'Payment Method'}
							</label>
							<select
								id="sim-payment"
								bind:value={sim.payment_method}
								onchange={() => (activePreset = null)}
								class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
							>
								<option value="cod">{isBn ? "COD (ক্যাশ অন ডেলিভারি)" : "COD (Cash on Delivery)"}</option>
								<option value="bkash">bKash</option>
								<option value="nagad">Nagad</option>
								<option value="card">Card</option>
								<option value="wallet">Wallet</option>
							</select>
						</div>
					</div>
				</div>

				<!-- Rule 2 & Rule 3: Velocity & Geo Distance -->
				<div
					class="p-3.5 rounded-2xl bg-white dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800 space-y-2.5"
				>
					<div class="flex items-center justify-between">
						<span class="font-bold text-slate-700 dark:text-slate-200">{isBn ? "২ ও ৩. ভেলোসিটি ও জিও" : "2 & 3. Velocity & Geo"}</span>
						<span class="text-[10px] font-semibold text-slate-400 dark:text-slate-500">{isBn ? "গতি ও অবস্থান" : "Speed & Location"}</span>
					</div>
					<div class="grid grid-cols-2 gap-2">
						<div>
							<label
								for="sim-velocity"
								class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 mb-1 flex items-center gap-1"
							>
								<Clock class="w-3 h-3" /> {isBn ? "১০ মি. অর্ডার" : "10m Orders"}
							</label>
							<input
								id="sim-velocity"
								type="number"
								min="0"
								max="100"
								bind:value={sim.orders_last_10m}
								oninput={() => (activePreset = null)}
								class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
							/>
						</div>
						<div>
							<label
								for="sim-geo"
								class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 mb-1 flex items-center gap-1"
							>
								<MapPin class="w-3 h-3" /> {isBn ? "জিও দূরত্ব (km)" : "Geo Distance (km)"}
							</label>
							<input
								id="sim-geo"
								type="number"
								min="0"
								step="1"
								bind:value={sim.geo_distance_km}
								oninput={() => (activePreset = null)}
								class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
							/>
						</div>
					</div>
				</div>

				<!-- Rule 4 & Rule 5: Coupon Attempts 24h & New Device Toggle -->
				<div
					class="p-3.5 rounded-2xl bg-white dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800 space-y-2.5"
				>
					<div class="flex items-center justify-between">
						<span class="font-bold text-slate-700 dark:text-slate-200">{isBn ? "৪ ও ৫. কুপন ও নতুন ডিভাইস" : "4 & 5. Coupon & New Device"}</span>
						<span class="text-[10px] font-semibold text-slate-400 dark:text-slate-500">{isBn ? "অপব্যবহার ও ফিঙ্গারপ্রিন্ট" : "Abuse & Fingerprint"}</span>
					</div>
					<div class="grid grid-cols-2 gap-2 items-end">
						<div>
							<label
								for="sim-coupon"
								class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 mb-1 flex items-center gap-1"
							>
								<Ticket class="w-3 h-3" /> {isBn ? "২৪ ঘণ্টায় কুপন চেষ্টা" : "24h Coupon Attempts"}
							</label>
							<input
								id="sim-coupon"
								type="number"
								min="0"
								max="100"
								bind:value={sim.coupon_attempts_24h}
								oninput={() => (activePreset = null)}
								class="w-full h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
							/>
						</div>

						<div
							class="h-9 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 flex items-center justify-between gap-2"
						>
							<label
								for="sim-new-device"
								class="text-[11px] font-semibold text-slate-700 dark:text-slate-200 flex items-center gap-1 cursor-pointer select-none truncate"
							>
								<Smartphone class="w-3.5 h-3.5 shrink-0 {sim.new_device ? 'text-rose-500' : 'text-slate-400'}" />
								<span>{sim.new_device ? (isBn ? 'নতুন ডিভাইস' : 'New Device') : (isBn ? 'পরিচিত' : 'Known')}</span>
							</label>
							<Switch
								id="sim-new-device"
								bind:checked={sim.new_device}
								onCheckedChange={() => (activePreset = null)}
								class="cursor-pointer"
							/>
						</div>
					</div>
				</div>
			</div>

			<!-- Simulator Actions Row -->
			<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
				<div class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1.5">
					<Info class="w-3.5 h-3.5 text-slate-400 shrink-0" />
					<span>{isBn ? 'অপরিচিত নতুন ডিভাইস:' : 'Unknown New Device:'} <strong class="text-slate-700 dark:text-slate-200">{sim.new_device ? (isBn ? 'সক্রিয় (হ্যাঁ)' : 'Active (Yes)') : (isBn ? 'নিষ্ক্রিয় (না)' : 'Inactive (No)')}</strong></span>
				</div>
				<div class="flex items-center gap-2.5 flex-wrap">
					<Button
						type="button"
						onclick={() => runScorer(false)}
						disabled={scoring || savingScoreAlert}
						class="h-9 px-4 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold shadow-xs cursor-pointer"
					>
						{#if scoring}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
							<span>{isBn ? 'যাচাই হচ্ছে...' : 'Checking...'}</span>
						{:else}
							<Zap class="w-3.5 h-3.5 mr-1.5" />
							<span>{isBn ? 'স্কোর যাচাই করুন' : 'Check Score'}</span>
						{/if}
					</Button>

					<Button
						type="button"
						variant="outline"
						onclick={() => runScorer(true)}
						disabled={scoring || savingScoreAlert}
						class="h-9 px-4 rounded-xl border-rose-300 dark:border-rose-800 bg-white dark:bg-slate-900 text-rose-700 dark:text-rose-300 hover:bg-rose-50 dark:hover:bg-rose-950/60 text-xs font-bold cursor-pointer"
					>
						{#if savingScoreAlert}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
							<span>{isBn ? 'সেভ হচ্ছে...' : 'Saving...'}</span>
						{:else}
							<BookmarkPlus class="w-3.5 h-3.5 mr-1.5" />
							<span>{isBn ? 'অ্যালার্ট হিসেবে সেভ করুন' : 'Save as Alert'}</span>
						{/if}
					</Button>
				</div>
			</div>

			<!-- Live Score Output & Visual Gauge + 5-Rule Breakdown Pills -->
			{#if scoreResult}
				<div
					class="p-4 sm:p-5 rounded-2xl bg-white dark:bg-slate-950/80 border border-rose-200/90 dark:border-slate-800 space-y-4 shadow-xs"
				>
					<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
						<div class="flex items-center gap-3 flex-wrap">
							<div>
								<div class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500">
									{isBn ? 'কম্পিউটেড রিস্ক স্কোর' : 'Computed Risk Score'}
								</div>
								<div class="flex items-baseline gap-2 mt-0.5">
									<span
										class="text-3xl font-black font-mono {scoreResult.risk_score >= blockThreshold
											? 'text-rose-600 dark:text-rose-400'
											: scoreResult.risk_score >= 45
												? 'text-amber-600 dark:text-amber-400'
												: 'text-emerald-600 dark:text-emerald-400'}"
									>
										{scoreResult.risk_score}
									</span>
									<span class="text-sm font-bold text-slate-400 dark:text-slate-500">/ 100</span>
								</div>
							</div>

							<!-- Verdict Badge -->
							{#if scoreResult.verdict === 'block'}
								<Badge
									class="px-3 py-1 rounded-xl text-xs font-black bg-rose-600 text-white border-rose-600"
								>
									{isBn ? 'BLOCK · অটো-ব্লক সুপারিশ' : 'BLOCK · Auto-block Recommended'}
								</Badge>
							{:else if scoreResult.verdict === 'review'}
								<Badge
									class="px-3 py-1 rounded-xl text-xs font-black bg-amber-500 text-white border-amber-500"
								>
									{isBn ? 'REVIEW · ম্যানুয়াল যাচাই' : 'REVIEW · Manual Review'}
								</Badge>
							{:else}
								<Badge
									class="px-3 py-1 rounded-xl text-xs font-black bg-emerald-600 text-white border-emerald-600"
								>
									{isBn ? 'ALLOW · নিরাপদ অর্ডার' : 'ALLOW · Safe Order'}
								</Badge>
							{/if}

							{#if scoreResult.alert_id}
								<Badge
									variant="outline"
									class="rounded-xl text-[11px] font-semibold border-emerald-300 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-950/50"
								>
									<CheckCircle2 class="w-3 h-3 mr-1" /> {isBn ? "অ্যালার্ট কিউতে সেভ হয়েছে" : "Saved to alert queue"}
								</Badge>
							{/if}
						</div>

						<div class="text-xs text-slate-500 dark:text-slate-400 font-semibold">
							{isBn ? 'ব্লক থ্রেশহোল্ড:' : 'Block Threshold:'}
							<span class="font-mono font-black text-slate-800 dark:text-slate-200">
								{blockThreshold}/100
							</span>
						</div>
					</div>

					<!-- Visual Risk Gauge Bar (0-100) with Threshold Marker -->
					<div class="space-y-1.5">
						<div class="relative h-3 w-full rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
							<div
								class="h-full rounded-full transition-all duration-500 {getRiskBarColor(
									scoreResult.risk_score,
									blockThreshold
								)}"
								style="width: {Math.min(100, Math.max(2, scoreResult.risk_score))}%"
							></div>
							<!-- Threshold indicator line -->
							<div
								class="absolute top-0 bottom-0 w-0.5 bg-slate-900/70 dark:bg-white/80"
								style="left: {Math.min(100, Math.max(0, blockThreshold))}%"
								title="{isBn ? 'ব্লক থ্রেশহোল্ড:' : 'Block Threshold:'} {blockThreshold}"
							></div>
						</div>
						<div class="flex items-center justify-between text-[10px] font-semibold text-slate-400 dark:text-slate-500 font-mono">
							<span>0 ({isBn ? 'নিরাপদ' : 'Safe'})</span>
							<span>45 ({isBn ? 'রিভিউ' : 'Review'})</span>
							<span>{blockThreshold} ({isBn ? 'ব্লক থ্রেশহোল্ড' : 'Block Threshold'})</span>
							<span>100</span>
						</div>
					</div>

					<!-- 5-Rule Breakdown Pills -->
					<div class="space-y-2">
						<div class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
							{isBn ? '৫-রুল বিশ্লেষণ (Rule Breakdown):' : '5-Rule Breakdown:'}
						</div>
						<div class="flex flex-wrap gap-2">
							{#each breakdownItems as item (item.rule)}
								<div
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border text-xs font-semibold transition-colors {item.triggered
										? 'bg-rose-50 dark:bg-rose-950/60 border-rose-200 dark:border-rose-800/80 text-rose-700 dark:text-rose-300'
										: 'bg-emerald-50 dark:bg-emerald-950/40 border-emerald-200 dark:border-emerald-800/70 text-emerald-700 dark:text-emerald-300'}"
								>
									{#if item.triggered}
										<AlertTriangle class="w-3.5 h-3.5 shrink-0" />
									{:else}
										<CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
									{/if}
									<span>{item.label}</span>
									<span
										class="font-mono text-[11px] font-black px-1.5 py-0.5 rounded-md {item.triggered
											? 'bg-rose-200/70 dark:bg-rose-900/80 text-rose-800 dark:text-rose-200'
											: 'bg-emerald-200/60 dark:bg-emerald-900/70 text-emerald-800 dark:text-emerald-200'}"
									>
										{item.triggered ? `+${item.points}` : '0'}
									</span>
								</div>
							{/each}
						</div>
					</div>

					{#if scoreResult.reasons && scoreResult.reasons.length > 0}
						<div
							class="text-xs text-slate-600 dark:text-slate-300 bg-slate-50 dark:bg-slate-900/80 border border-slate-200/70 dark:border-slate-800 rounded-xl px-3.5 py-2.5"
						>
							<span class="font-bold text-slate-700 dark:text-slate-200">{isBn ? "চিহ্নিত কারণসমূহ:" : "Triggered Reasons:"}</span>
							<span class="ml-1.5">{scoreResult.reasons.join(' · ')}</span>
						</div>
					{/if}
				</div>
			{/if}
		</CardContent>
	</Card>

	<!-- 4. Search & Status Filter Bar -->
	<div
		class="rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs p-3 sm:p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-3"
	>
		<!-- Status Filter Chips -->
		<div class="flex items-center gap-1.5 flex-wrap">
			<button
				type="button"
				onclick={() => (statusFilter = 'all')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter ===
				'all'
					? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900 shadow-xs'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
			>
				{isBn ? `সব (${totalCount})` : `All (${totalCount})`}
			</button>

			<button
				type="button"
				onclick={() => (statusFilter = 'open')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter ===
				'open'
					? 'bg-rose-600 text-white shadow-xs'
					: 'bg-rose-50 dark:bg-rose-950/50 text-rose-700 dark:text-rose-300 hover:bg-rose-100 dark:hover:bg-rose-950'}"
			>
				{isBn ? `ওপেন (${openCount})` : `Open (${openCount})`}
			</button>

			<button
				type="button"
				onclick={() => (statusFilter = 'investigating')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter ===
				'investigating'
					? 'bg-amber-500 text-white shadow-xs'
					: 'bg-amber-50 dark:bg-amber-950/50 text-amber-700 dark:text-amber-300 hover:bg-amber-100 dark:hover:bg-amber-950'}"
			>
				{isBn ? `তদন্তাধীন (${investigatingCount})` : `Investigating (${investigatingCount})`}
			</button>

			<button
				type="button"
				onclick={() => (statusFilter = 'resolved')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter ===
				'resolved'
					? 'bg-emerald-600 text-white shadow-xs'
					: 'bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-100 dark:hover:bg-emerald-950'}"
			>
				{isBn ? `সমাধান (${resolvedCount})` : `Resolved (${resolvedCount})`}
			</button>

			<button
				type="button"
				onclick={() => (statusFilter = 'dismissed')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter ===
				'dismissed'
					? 'bg-slate-700 text-white dark:bg-slate-300 dark:text-slate-900 shadow-xs'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200 dark:hover:bg-slate-700'}"
			>
				{isBn ? `বাতিল (${dismissedCount})` : `Dismissed (${dismissedCount})`}
			</button>

			<button
				type="button"
				onclick={() => (highRiskOnly = !highRiskOnly)}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer inline-flex items-center gap-1 border {highRiskOnly
					? 'bg-orange-600 text-white border-orange-600 shadow-xs'
					: 'bg-white dark:bg-slate-900 text-orange-600 dark:text-orange-400 border-orange-200 dark:border-orange-900/70 hover:bg-orange-50 dark:hover:bg-orange-950/40'}"
			>
				<Flame class="w-3.5 h-3.5" />
				<span>{isBn ? 'হাই-রিস্ক ৭০+' : 'High-Risk 70+'}</span>
			</button>
		</div>

		<!-- Search Box -->
		<div class="relative w-full lg:w-80">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder={isBn ? "IP, কাস্টমার, ফোন, অর্ডার বা রুল খুঁজুন..." : "Search by IP, customer, phone, order or rule..."}
				aria-label={isBn ? "অ্যালার্ট খুঁজুন" : "Search alerts"}
				class="w-full h-9 pl-9 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 placeholder:text-slate-400 dark:placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-rose-500/40"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					aria-label={isBn ? "সার্চ মুছুন" : "Clear search"}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>
	</div>

	<!-- 5. Formatted Alerts Queue -->
	<div class="space-y-3">
		<div class="flex items-center justify-between px-1">
			<h2 class="text-sm font-black text-slate-800 dark:text-slate-200">
				{isBn ? 'ফ্রড অ্যালার্ট কিউ' : 'Fraud Alert Queue'}
				<span class="text-xs font-semibold text-slate-400 dark:text-slate-500 ml-1">
					({filteredAlerts.length} {isBn ? 'টি দেখানো হচ্ছে' : 'shown'})
				</span>
			</h2>
			{#if hasActiveFilters}
				<button
					type="button"
					onclick={resetFilters}
					class="text-xs font-semibold text-rose-600 dark:text-rose-400 hover:underline cursor-pointer"
				>
					{isBn ? 'সব ফিল্টার মুছুন' : 'Clear all filters'}
				</button>
			{/if}
		</div>

		{#if loading}
			<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900">
				<CardContent class="py-16 flex flex-col items-center justify-center text-slate-500 dark:text-slate-400 gap-3">
					<Loader2 class="w-7 h-7 animate-spin text-rose-500" />
					<p class="text-xs font-semibold">{isBn ? "ফ্রড অ্যালার্ট তালিকা লোড হচ্ছে..." : "Loading fraud alerts..."}</p>
				</CardContent>
			</Card>
		{:else if filteredAlerts.length === 0}
			<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900">
				<CardContent class="py-16 flex flex-col items-center justify-center text-center gap-3">
					<div
						class="w-12 h-12 rounded-2xl bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200/70 dark:border-emerald-800/70 flex items-center justify-center text-emerald-600 dark:text-emerald-400"
					>
						<ShieldCheck class="w-6 h-6" />
					</div>
					<div>
						<p class="text-sm font-bold text-slate-800 dark:text-slate-100">
							{hasActiveFilters
								? (isBn ? 'আপনার সার্চ বা ফিল্টারের সাথে কোনো অ্যালার্ট মেলেনি' : 'No alerts matched your search or filters')
								: (isBn ? 'কোনো ফ্রড অ্যালার্ট পাওয়া যায়নি' : 'No fraud alerts found')}
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
							{hasActiveFilters
								? (isBn ? 'অন্য স্ট্যাটাস নির্বাচন করুন অথবা ফিল্টার রিসেট করুন।' : 'Try selecting another status or reset filters.')
								: (isBn ? 'বর্তমানে আপনার সিস্টেমে কোনো সন্দেহজনক অ্যালার্ট নেই।' : 'No suspicious alerts currently detected.')}
						</p>
					</div>
					{#if hasActiveFilters}
						<Button
							type="button"
							variant="outline"
							size="sm"
							onclick={resetFilters}
							class="rounded-xl text-xs border-slate-200 dark:border-slate-700 cursor-pointer"
						>
							ফিল্টার রিসেট করুন
						</Button>
					{/if}
				</CardContent>
			</Card>
		{:else}
			{#each filteredAlerts as al (al.id)}
				{@const typeMeta = getAlertTypeMeta(al.alert_type)}
				{@const statusMeta = STATUS_META[al.status] ?? STATUS_META.open}
				{@const alertIP = getAlertIP(al)}
				{@const detailBadges = formatDetailBadges(al)}
				{@const isBusy = updatingAlertId === al.id}
				{@const isBlocking = blockingIPForAlert === al.id}
				{@const isIPBlocked = alertIP ? Boolean(blockedIPs[alertIP]) : false}

				<Card
					class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-slate-300 dark:hover:border-slate-700 transition-colors shadow-2xs"
				>
					<CardContent class="p-4 sm:p-5 space-y-3.5">
						<!-- Top Row: Badges + Time + Actions -->
						<div class="flex flex-col lg:flex-row lg:items-start justify-between gap-3">
							<div class="space-y-2.5 flex-1 min-w-0">
								<!-- Badges Line -->
								<div class="flex items-center gap-2 flex-wrap">
									<span
										class="inline-flex items-center px-2.5 py-0.5 rounded-lg border text-xs font-black font-mono {getRiskPillClass(
											al.risk_score
										)}"
									>
										{isBn ? 'রিস্ক' : 'Risk'} {al.risk_score}/100
									</span>

									<span
										class="inline-flex items-center px-2.5 py-0.5 rounded-lg border text-xs font-bold {typeMeta.color}"
									>
										{typeMeta.label}
									</span>

									<span
										class="inline-flex items-center px-2.5 py-0.5 rounded-lg border text-[11px] font-bold {statusMeta.badge}"
									>
										{isBn ? statusMeta.labelBn : statusMeta.labelEn}
									</span>

									<span
										class="inline-flex items-center gap-1 text-[11px] font-medium text-slate-400 dark:text-slate-500 ml-0.5"
										title={formatFullDateTime(al.created_at)}
									>
										<Clock class="w-3 h-3" />
										{formatRelativeTime(al.created_at)}
									</span>
								</div>

								<!-- Structured Human-Readable Details Badges -->
								{#if detailBadges.length > 0}
									<div class="flex flex-wrap gap-1.5">
										{#each detailBadges as item (item.key)}
											<span
												class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] border {item.highlight
													? 'bg-rose-50/70 dark:bg-rose-950/40 border-rose-200/80 dark:border-rose-800/70 text-rose-800 dark:text-rose-200'
													: 'bg-slate-50 dark:bg-slate-800/70 border-slate-200/80 dark:border-slate-700/80 text-slate-700 dark:text-slate-200'}"
											>
												{#if item.highlight}
													<Globe class="w-3 h-3 text-rose-500 shrink-0" />
												{/if}
												<span class="font-semibold text-slate-500 dark:text-slate-400">
													{item.label}:
												</span>
												<span class="{item.mono ? 'font-mono font-bold' : 'font-bold'} break-all">
													{item.value}
												</span>
											</span>
										{/each}
									</div>
								{:else}
									<p class="text-xs text-slate-400 dark:text-slate-500 italic">
										{isBn ? 'অতিরিক্ত বিবরণ সংযুক্ত নেই' : 'No additional details attached'}
									</p>
								{/if}

								<!-- Linked Customer, Order & Resolver Row -->
								{#if al.user_name || al.user_phone || al.order_id || al.order_number || al.resolved_by_name}
									<div
										class="flex items-center gap-x-4 gap-y-1.5 flex-wrap text-xs text-slate-600 dark:text-slate-400 pt-0.5"
									>
										{#if al.user_name}
											<span class="inline-flex items-center gap-1.5 font-medium">
												<User class="w-3.5 h-3.5 text-slate-400" />
												<span class="text-slate-800 dark:text-slate-200 font-semibold">
													{al.user_name}
												</span>
											</span>
										{/if}

										{#if al.user_phone}
											<span class="inline-flex items-center gap-1 font-mono text-[11px]">
												<Phone class="w-3 h-3 text-slate-400" />
												{al.user_phone}
											</span>
										{/if}

										{#if al.order_id}
											<a
												href="/admin/orders/{al.order_id}"
												class="inline-flex items-center gap-1 text-indigo-600 dark:text-indigo-400 hover:underline font-mono font-bold text-xs"
											>
												<ShoppingBag class="w-3.5 h-3.5" />
												<span>#{al.order_number || al.order_id.slice(0, 8)}</span>
											</a>
										{:else if al.order_number}
											<span class="inline-flex items-center gap-1 font-mono font-bold text-slate-700 dark:text-slate-300">
												<ShoppingBag class="w-3.5 h-3.5 text-slate-400" />
												<span>#{al.order_number}</span>
											</span>
										{/if}

										{#if al.resolved_by_name}
											<span class="inline-flex items-center gap-1 text-[11px] text-emerald-700 dark:text-emerald-400">
												<ShieldCheck class="w-3.5 h-3.5" />
												<span>{isBn ? 'পর্যালোচনা' : 'Reviewed by'}: {al.resolved_by_name}</span>
											</span>
										{/if}
									</div>
								{/if}
							</div>

							<!-- Action Buttons -->
							<div class="flex items-center gap-2 flex-wrap lg:justify-end shrink-0">
								{#if alertIP}
									<Button
										type="button"
										size="sm"
										variant="outline"
										disabled={isBlocking || isIPBlocked}
										onclick={() => blockAlertIP(al, alertIP)}
										title={isBn ? "এই IP স্থায়ীভাবে WAF ব্লকলিস্টে যুক্ত করুন" : "Add this IP permanently to WAF blocklist"}
										class="h-8 rounded-xl text-xs font-bold cursor-pointer {isIPBlocked
											? 'border-emerald-300 dark:border-emerald-800 bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300'
											: 'border-rose-300 dark:border-rose-800/80 bg-rose-50/70 dark:bg-rose-950/40 text-rose-700 dark:text-rose-300 hover:bg-rose-100 dark:hover:bg-rose-950'}"
									>
										{#if isBlocking}
											<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />
											<span>{isBn ? 'ব্লক হচ্ছে...' : 'Blocking...'}</span>
										{:else if isIPBlocked}
											<ShieldCheck class="w-3.5 h-3.5 mr-1" />
											<span>{isBn ? 'ব্লকড' : 'Blocked'} ({alertIP})</span>
										{:else}
											<ShieldBan class="w-3.5 h-3.5 mr-1" />
											<span>{isBn ? 'IP ব্লক করুন' : 'Block IP'} ({alertIP})</span>
										{/if}
									</Button>
								{/if}

								{#if al.status === 'open'}
									<Button
										type="button"
										size="sm"
										variant="outline"
										disabled={isBusy}
										onclick={() => updateAlertStatus(al.id, 'investigating')}
										class="h-8 rounded-xl text-xs font-bold border-amber-300 dark:border-amber-800 text-amber-700 dark:text-amber-300 hover:bg-amber-50 dark:hover:bg-amber-950/50 cursor-pointer"
									>
										<Eye class="w-3.5 h-3.5 mr-1" />
										<span>{isBn ? 'তদন্ত শুরু' : 'Investigate'}</span>
									</Button>
								{/if}

								{#if al.status === 'open' || al.status === 'investigating'}
									<Button
										type="button"
										size="sm"
										variant="outline"
										disabled={isBusy}
										onclick={() => updateAlertStatus(al.id, 'resolved')}
										class="h-8 rounded-xl text-xs font-bold border-emerald-300 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-50 dark:hover:bg-emerald-950/50 cursor-pointer"
									>
										<CheckCircle2 class="w-3.5 h-3.5 mr-1" />
										<span>{isBn ? 'সমাধান' : 'Resolve'}</span>
									</Button>

									<Button
										type="button"
										size="sm"
										variant="outline"
										disabled={isBusy}
										onclick={() => updateAlertStatus(al.id, 'dismissed')}
										class="h-8 rounded-xl text-xs font-bold border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
									>
										<XCircle class="w-3.5 h-3.5 mr-1" />
										<span>{isBn ? 'বাতিল' : 'Dismiss'}</span>
									</Button>
								{/if}

								{#if al.status === 'resolved' || al.status === 'dismissed'}
									<Button
										type="button"
										size="sm"
										variant="outline"
										disabled={isBusy}
										onclick={() => updateAlertStatus(al.id, 'open')}
										class="h-8 rounded-xl text-xs font-bold border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
									>
										<RotateCcw class="w-3.5 h-3.5 mr-1" />
										<span>{isBn ? 'পুনরায় খুলুন' : 'Reopen'}</span>
									</Button>
								{/if}
							</div>
						</div>
					</CardContent>
				</Card>
			{/each}
		{/if}
	</div>
</div>

<!-- 6. Manual Flag / Create Alert Modal -->
{#if showManualModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<!-- Backdrop -->
		<button
			type="button"
			aria-label={isBn ? "মোডাল বন্ধ করুন" : "Close modal"}
			onclick={closeManualModal}
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
		></button>

		<!-- Modal Dialog -->
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="manual-alert-modal-title"
			class="relative z-10 w-full max-w-lg rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 flex items-center justify-between gap-3"
			>
				<div class="flex items-center gap-2.5">
					<div
						class="w-9 h-9 rounded-xl bg-rose-100 dark:bg-rose-950/70 text-rose-600 dark:text-rose-400 flex items-center justify-center"
					>
						<ShieldAlert class="w-4 h-4" />
					</div>
					<div>
						<h3
							id="manual-alert-modal-title"
							class="text-sm font-black text-slate-900 dark:text-white"
						>
							{isBn ? 'নতুন ম্যানুয়াল ফ্রড অ্যালার্ট তৈরি করুন' : 'Create New Manual Fraud Alert'}
						</h3>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{isBn ? 'সন্দেহজনক অর্ডার, IP বা আচরণ ম্যানুয়ালি ফ্ল্যাগ করুন' : 'Manually flag suspicious orders, IPs or behaviors'}
						</p>
					</div>
				</div>

				<button
					type="button"
					onclick={closeManualModal}
					aria-label={isBn ? "বন্ধ করুন" : "Close"}
					class="w-8 h-8 rounded-xl flex items-center justify-center text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/60 dark:hover:bg-slate-800 transition-colors cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<form onsubmit={submitManualAlert} class="p-5 space-y-4 text-xs">
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
					<div>
						<label
							for="manual-alert-type"
							class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5"
						>
							{isBn ? 'অ্যালার্টের ধরন *' : 'Alert Type *'}
						</label>
						<select
							id="manual-alert-type"
							bind:value={manualForm.alert_type}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-semibold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						>
							<option value="manual_flag">{isBn ? "ম্যানুয়াল ফ্ল্যাগ (manual_flag)" : "Manual Flag (manual_flag)"}</option>
							<option value="velocity">{isBn ? "ভেলোসিটি অ্যালার্ট (velocity)" : "Velocity Alert (velocity)"}</option>
							<option value="promo_abuse">{isBn ? "কুপন অপব্যবহার (promo_abuse)" : "Promo Abuse (promo_abuse)"}</option>
							<option value="high_value_cod">{isBn ? "হাই-ভ্যালু COD (high_value_cod)" : "High-Value COD (high_value_cod)"}</option>
							<option value="geo_mismatch">{isBn ? "জিও-মিসম্যাচ (geo_mismatch)" : "Geo-Mismatch (geo_mismatch)"}</option>
						</select>
					</div>

					<div>
						<div class="flex items-center justify-between mb-1.5">
							<label for="manual-risk-score" class="font-bold text-slate-700 dark:text-slate-200">
								{isBn ? 'রিস্ক স্কোর (০–১০০) *' : 'Risk Score (0–100) *'}
							</label>
							<span
								class="px-2 py-0.5 rounded-md text-[11px] font-mono font-black border {getRiskPillClass(
									manualForm.risk_score
								)}"
							>
								{manualForm.risk_score}/100
							</span>
						</div>
						<div class="flex items-center gap-2">
							<input
								id="manual-risk-score"
								type="number"
								min="0"
								max="100"
								required
								bind:value={manualForm.risk_score}
								class="w-20 h-10 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-mono font-bold focus:outline-none focus:ring-2 focus:ring-rose-500/40"
							/>
							<input
								type="range"
								min="0"
								max="100"
								aria-label={isBn ? "রিস্ক স্কোর স্লাইডার" : "Risk score slider"}
								bind:value={manualForm.risk_score}
								class="flex-1 accent-rose-600 cursor-pointer"
							/>
						</div>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
					<div>
						<label for="manual-ip" class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5">
							{isBn ? 'IP অ্যাড্রেস (ঐচ্ছিক)' : 'IP Address (Optional)'}
						</label>
						<input
							id="manual-ip"
							type="text"
							bind:value={manualForm.ip}
							placeholder={isBn ? "যেমন: 103.42.19.88" : "e.g. 103.42.19.88"}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-mono focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						/>
					</div>

					<div>
						<label for="manual-rule" class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5">
							{isBn ? 'রুল কোড (ঐচ্ছিক)' : 'Rule Code (Optional)'}
						</label>
						<input
							id="manual-rule"
							type="text"
							bind:value={manualForm.rule}
							placeholder={isBn ? "যেমন: multiple_coupons_same_ip" : "e.g. multiple_coupons_same_ip"}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 font-mono focus:outline-none focus:ring-2 focus:ring-rose-500/40"
						/>
					</div>
				</div>

				<div>
					<label for="manual-note" class="block font-bold text-slate-700 dark:text-slate-200 mb-1.5">
						{isBn ? 'নোট / পর্যবেক্ষণ (ঐচ্ছিক)' : 'Notes / Observations (Optional)'}
					</label>
					<textarea
						id="manual-note"
						rows="3"
						bind:value={manualForm.note}
						placeholder={isBn ? "সন্দেহজনক কার্যকলাপের বিস্তারিত লিখুন..." : "Enter details of suspicious activity..."}
						class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-rose-500/40 resize-none"
					></textarea>
				</div>

				<div
					class="flex items-center justify-end gap-2.5 pt-3 border-t border-slate-100 dark:border-slate-800"
				>
					<Button
						type="button"
						variant="outline"
						onclick={closeManualModal}
						disabled={creatingManual}
						class="h-9 px-4 rounded-xl border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 text-xs font-semibold cursor-pointer"
					>
						বাতিল
					</Button>
					<Button
						type="submit"
						disabled={creatingManual}
						class="h-9 px-5 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold shadow-xs cursor-pointer"
					>
						{#if creatingManual}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
							<span>{isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...'}</span>
						{:else}
							<Plus class="w-4 h-4 mr-1" />
							<span>{isBn ? 'অ্যালার্ট তৈরি করুন' : 'Create Alert'}</span>
						{/if}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}
