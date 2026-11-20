import { i18n } from '$lib/i18n/index.svelte.js';
import type { FraudAlert, FraudScoreResult, RuleBreakdownItem, SimulatorInput } from './types';
import { ALERT_TYPE_META } from './constants';

export function parseDetails(raw: FraudAlert['details']): Record<string, unknown> {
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

export function getAlertIP(al: FraudAlert): string | null {
	const d = parseDetails(al.details);
	const ipVal = d.ip ?? d.ip_address;
	if (typeof ipVal === 'string' && ipVal.trim().length > 0) {
		return ipVal.trim();
	}
	return null;
}

export function getAlertTypeMeta(type: string) {
	const key = (type || '').toLowerCase();
	if (ALERT_TYPE_META[key]) {
		const meta = ALERT_TYPE_META[key];
		return {
			label: i18n.isBangla ? meta.labelBn : meta.labelEn,
			labelBn: meta.labelBn,
			labelEn: meta.labelEn,
			color: meta.color
		};
	}
	const readable = (type || (i18n.isBangla ? 'অজানা অ্যালার্ট' : 'Unknown Alert'))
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

export function getRiskPillClass(score: number): string {
	if (score >= 75) {
		return 'bg-rose-100 text-rose-700 border-rose-200 dark:bg-rose-950/70 dark:text-rose-300 dark:border-rose-800/80';
	}
	if (score >= 45) {
		return 'bg-amber-100 text-amber-700 border-amber-200 dark:bg-amber-950/70 dark:text-amber-300 dark:border-amber-800/80';
	}
	return 'bg-emerald-100 text-emerald-700 border-emerald-200 dark:bg-emerald-950/70 dark:text-emerald-300 dark:border-emerald-800/80';
}

export function getRiskBarColor(score: number, threshold = 75): string {
	if (score >= threshold) return 'bg-gradient-to-r from-rose-500 to-red-600';
	if (score >= 45) return 'bg-gradient-to-r from-amber-400 to-orange-500';
	return 'bg-gradient-to-r from-emerald-400 to-teal-500';
}

export interface FormattedDetailBadge {
	key: string;
	label: string;
	value: string;
	mono?: boolean;
	highlight?: boolean;
}

export function formatDetailBadges(al: FraudAlert): FormattedDetailBadge[] {
	const d = parseDetails(al.details);
	const badges: FormattedDetailBadge[] = [];

	for (const [k, v] of Object.entries(d)) {
		if (v === null || v === undefined || v === '') continue;
		const lk = k.toLowerCase();

		if (lk === 'ip' || lk === 'ip_address') {
			badges.push({ key: k, label: 'IP', value: String(v), mono: true, highlight: true });
		} else if (lk === 'rule') {
			badges.push({ key: k, label: i18n.isBangla ? 'রুল' : 'Rule', value: String(v), mono: true });
		} else if (lk === 'attempts' || lk === 'coupon_attempts_24h') {
			badges.push({ key: k, label: i18n.isBangla ? 'চেষ্টা' : 'Attempts', value: i18n.isBangla ? `${v} বার` : `${v} times` });
		} else if (lk === 'amount_bdt' || lk === 'amount' || lk === 'order_amount') {
			const num = Number(v);
			badges.push({
				key: k,
				label: i18n.isBangla ? 'অর্ডার মূল্য' : 'Order Value',
				value: Number.isFinite(num) ? `৳${num.toLocaleString('en-BD')}` : `৳${v}`
			});
		} else if (lk === 'orders_last_10m' || lk === 'orders_count') {
			badges.push({ key: k, label: i18n.isBangla ? '১০ মি. অর্ডার' : '10m Orders', value: i18n.isBangla ? `${v}টি` : `${v}` });
		} else if (lk === 'geo_distance_km' || lk === 'distance_km') {
			badges.push({ key: k, label: i18n.isBangla ? 'জিও দূরত্ব' : 'Geo Distance', value: i18n.isBangla ? `${v} কিমি` : `${v} km` });
		} else if (lk === 'payment_method') {
			badges.push({ key: k, label: i18n.isBangla ? 'পেমেন্ট' : 'Payment', value: String(v).toUpperCase() });
		} else if (lk === 'new_device') {
			badges.push({ key: k, label: i18n.isBangla ? 'নতুন ডিভাইস' : 'New Device', value: v ? (i18n.isBangla ? 'হ্যাঁ' : 'Yes') : (i18n.isBangla ? 'না' : 'No') });
		} else if (lk === 'verdict') {
			badges.push({ key: k, label: i18n.isBangla ? 'সিদ্ধান্ত' : 'Verdict', value: String(v).toUpperCase() });
		} else if (lk === 'note' || lk === 'reason' || lk === 'message') {
			badges.push({ key: k, label: i18n.isBangla ? 'নোট' : 'Notes', value: String(v) });
		} else if (lk === 'reasons' && Array.isArray(v) && v.length > 0) {
			badges.push({ key: k, label: i18n.isBangla ? 'কারণ' : 'Reasons', value: v.map(String).join(' · ') });
		} else if (Array.isArray(v)) {
			if (v.length > 0) {
				badges.push({
					key: k,
					label: k.replace(/_/g, ' '),
					value: v.map((item) => (typeof item === 'object' ? JSON.stringify(item) : String(item))).join(', ')
				});
			}
		} else if (typeof v === 'boolean') {
			badges.push({ key: k, label: k.replace(/_/g, ' '), value: v ? (i18n.isBangla ? 'হ্যাঁ' : 'Yes') : (i18n.isBangla ? 'না' : 'No') });
		} else if (typeof v !== 'object') {
			badges.push({ key: k, label: k.replace(/_/g, ' '), value: String(v) });
		}
	}

	return badges;
}

export function formatRelativeTime(iso?: string): string {
	if (!iso) return i18n.isBangla ? 'অজানা সময়' : 'Unknown time';
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return iso;
	const diffSec = Math.floor((Date.now() - date.getTime()) / 1000);
	if (diffSec < 60) return i18n.isBangla ? 'এইমাত্র' : 'Just now';
	const diffMin = Math.floor(diffSec / 60);
	if (diffMin < 60) return i18n.isBangla ? `${diffMin} মিনিট আগে` : `${diffMin}m ago`;
	const diffHr = Math.floor(diffMin / 60);
	if (diffHr < 24) return i18n.isBangla ? `${diffHr} ঘণ্টা আগে` : `${diffHr}h ago`;
	const diffDay = Math.floor(diffHr / 24);
	if (diffDay < 7) return i18n.isBangla ? `${diffDay} দিন আগে` : `${diffDay}d ago`;
	return date.toLocaleDateString('bn-BD', {
		day: 'numeric',
		month: 'short',
		year: 'numeric'
	});
}

export function formatFullDateTime(iso?: string): string {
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

export function getEffectiveRuleBreakdown(result: FraudScoreResult | null, sim: SimulatorInput): RuleBreakdownItem[] {
	if (!result) return [];
	if (Array.isArray(result.rule_breakdown) && result.rule_breakdown.length > 0) {
		return result.rule_breakdown;
	}
	// Graceful fallback if backend returns legacy payload without rule_breakdown
	return [
		{
			rule: 'high_value_cod',
			label: i18n.isBangla ? 'হাই-ভ্যালু COD (≥৳৫,০০০)' : 'High-Value COD (≥৳5,000)',
			points: 30,
			triggered: sim.amount_bdt >= 5000 && sim.payment_method === 'cod'
		},
		{
			rule: 'velocity',
			label: i18n.isBangla ? '১০ মিনিটে অতিরিক্ত অর্ডার (≥৩)' : 'High Velocity Orders (≥3 in 10m)',
			points: 35,
			triggered: sim.orders_last_10m >= 3
		},
		{
			rule: 'new_device',
			label: i18n.isBangla ? 'অপরিচিত নতুন ডিভাইস' : 'Unknown New Device',
			points: 15,
			triggered: sim.new_device
		},
		{
			rule: 'geo_mismatch',
			label: i18n.isBangla ? 'জিও-মিসম্যাচ (>২৫ কিমি)' : 'Geo-Mismatch (>25 km)',
			points: 25,
			triggered: sim.geo_distance_km > 25
		},
		{
			rule: 'coupon_abuse',
			label: i18n.isBangla ? '২৪ ঘণ্টায় কুপন অপব্যবহার (≥৪)' : 'Coupon Abuse in 24h (≥4 attempts)',
			points: 20,
			triggered: sim.coupon_attempts_24h >= 4
		}
	];
}
