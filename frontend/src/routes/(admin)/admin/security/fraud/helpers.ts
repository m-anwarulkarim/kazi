import { i18n, t} from '$lib/i18n/index.svelte.js';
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
	const readable = (type || (t('unknown_alert')))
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
			badges.push({ key: k, label: t('rule'), value: String(v), mono: true });
		} else if (lk === 'attempts' || lk === 'coupon_attempts_24h') {
			badges.push({ key: k, label: t('attempts'), value: i18n.isBangla ? `${v} বার` : `${v} times` });
		} else if (lk === 'amount_bdt' || lk === 'amount' || lk === 'order_amount') {
			const num = Number(v);
			badges.push({
				key: k,
				label: t('order_value'),
				value: Number.isFinite(num) ? `৳${num.toLocaleString('en-BD')}` : `৳${v}`
			});
		} else if (lk === 'orders_last_10m' || lk === 'orders_count') {
			badges.push({ key: k, label: t('10m_orders'), value: i18n.isBangla ? `${v}টি` : `${v}` });
		} else if (lk === 'geo_distance_km' || lk === 'distance_km') {
			badges.push({ key: k, label: t('geo_distance'), value: i18n.isBangla ? `${v} কিমি` : `${v} km` });
		} else if (lk === 'payment_method') {
			badges.push({ key: k, label: t('admin_col_payment'), value: String(v).toUpperCase() });
		} else if (lk === 'new_device') {
			badges.push({ key: k, label: t('new_device'), value: v ? (t('yes')) : (t('no')) });
		} else if (lk === 'verdict') {
			badges.push({ key: k, label: t('verdict'), value: String(v).toUpperCase() });
		} else if (lk === 'note' || lk === 'reason' || lk === 'message') {
			badges.push({ key: k, label: t('notes_70'), value: String(v) });
		} else if (lk === 'reasons' && Array.isArray(v) && v.length > 0) {
			badges.push({ key: k, label: t('reasons'), value: v.map(String).join(' · ') });
		} else if (Array.isArray(v)) {
			if (v.length > 0) {
				badges.push({
					key: k,
					label: k.replace(/_/g, ' '),
					value: v.map((item) => (typeof item === 'object' ? JSON.stringify(item) : String(item))).join(', ')
				});
			}
		} else if (typeof v === 'boolean') {
			badges.push({ key: k, label: k.replace(/_/g, ' '), value: v ? (t('yes')) : (t('no')) });
		} else if (typeof v !== 'object') {
			badges.push({ key: k, label: k.replace(/_/g, ' '), value: String(v) });
		}
	}

	return badges;
}

export function formatRelativeTime(iso?: string): string {
	if (!iso) return t('unknown_time');
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return iso;
	const diffSec = Math.floor((Date.now() - date.getTime()) / 1000);
	if (diffSec < 60) return t('admin_courier_just_now');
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
			label: t('high_velocity_orders_3_in_10m'),
			points: 35,
			triggered: sim.orders_last_10m >= 3
		},
		{
			rule: 'new_device',
			label: t('unknown_new_device'),
			points: 15,
			triggered: sim.new_device
		},
		{
			rule: 'geo_mismatch',
			label: t('geomismatch_25_km'),
			points: 25,
			triggered: sim.geo_distance_km > 25
		},
		{
			rule: 'coupon_abuse',
			label: t('coupon_abuse_in_24h_4_attempts'),
			points: 20,
			triggered: sim.coupon_attempts_24h >= 4
		}
	];
}
