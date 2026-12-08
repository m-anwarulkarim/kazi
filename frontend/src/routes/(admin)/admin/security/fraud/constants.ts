import type { AlertStatus, SimulatorPreset } from './types';

export const SIM_PRESETS: SimulatorPreset[] = [
	{
		id: 'normal',
		labelBn: '',
		labelEn: 'Normal Order',
		badgeBn: '',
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
		labelBn: '',
		labelEn: 'High-Value COD + Velocity',
		badgeBn: '',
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
		labelBn: '',
		labelEn: 'Coupon Abuse',
		badgeBn: '',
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
		labelBn: '',
		labelEn: 'Geo-Mismatch + All Rules',
		badgeBn: '',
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

export const ALERT_TYPE_META: Record<string, { labelBn: string; labelEn: string; color: string }> = {
	velocity: {
		labelBn: '',
		labelEn: 'Velocity Alert',
		color:
			'bg-orange-100 text-orange-800 border-orange-200 dark:bg-orange-950/60 dark:text-orange-300 dark:border-orange-800/70'
	},
	promo_abuse: {
		labelBn: '',
		labelEn: 'Promo Abuse',
		color:
			'bg-purple-100 text-purple-800 border-purple-200 dark:bg-purple-950/60 dark:text-purple-300 dark:border-purple-800/70'
	},
	high_value_cod: {
		labelBn: '',
		labelEn: 'High-Value COD',
		color:
			'bg-rose-100 text-rose-800 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800/70'
	},
	geo_mismatch: {
		labelBn: '',
		labelEn: 'Geo-Mismatch',
		color:
			'bg-sky-100 text-sky-800 border-sky-200 dark:bg-sky-950/60 dark:text-sky-300 dark:border-sky-800/70'
	},
	manual_flag: {
		labelBn: '',
		labelEn: 'Manual Flag',
		color:
			'bg-indigo-100 text-indigo-800 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800/70'
	},
	new_device: {
		labelBn: '',
		labelEn: 'Unknown Device',
		color:
			'bg-amber-100 text-amber-800 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800/70'
	},
	risk_engine: {
		labelBn: '',
		labelEn: 'Auto Risk Engine',
		color:
			'bg-rose-100 text-rose-800 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800/70'
	}
};

export const STATUS_META: Record<AlertStatus, { labelBn: string; labelEn: string; badge: string }> = {
	open: {
		labelBn: '',
		labelEn: 'Open',
		badge:
			'bg-rose-100 text-rose-700 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800/70'
	},
	investigating: {
		labelBn: '',
		labelEn: 'Investigating',
		badge:
			'bg-amber-100 text-amber-700 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800/70'
	},
	resolved: {
		labelBn: '',
		labelEn: 'Resolved',
		badge:
			'bg-emerald-100 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800/70'
	},
	dismissed: {
		labelBn: '',
		labelEn: 'Dismissed',
		badge:
			'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
	}
};
