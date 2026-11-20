import { Wallet, Smartphone, Building2 } from 'lucide-svelte';
import type { MethodConfig } from './types';

export const METHODS: MethodConfig[] = [
	{
		value: 'bkash',
		labelBn: 'বিকাশ',
		labelEn: 'bKash',
		badgeBn: '০% ফি • ১-৬ ঘণ্টা',
		badgeEn: '0% Fee • 1-6 hrs',
		etaBn: '১–৬ ঘণ্টার মধ্যে',
		etaEn: 'Within 1–6 hours',
		icon: Smartphone,
		iconBg: 'bg-pink-500',
		activeRing:
			'border-pink-500 bg-pink-50/70 dark:bg-pink-500/10 ring-2 ring-pink-500/20',
		pillCls:
			'bg-pink-100 text-pink-700 border-pink-200 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/30'
	},
	{
		value: 'nagad',
		labelBn: 'নগদ',
		labelEn: 'Nagad',
		badgeBn: '০% ফি • ১-৬ ঘণ্টা',
		badgeEn: '0% Fee • 1-6 hrs',
		etaBn: '১–৬ ঘণ্টার মধ্যে',
		etaEn: 'Within 1–6 hours',
		icon: Smartphone,
		iconBg: 'bg-orange-500',
		activeRing:
			'border-orange-500 bg-orange-50/70 dark:bg-orange-500/10 ring-2 ring-orange-500/20',
		pillCls:
			'bg-orange-100 text-orange-700 border-orange-200 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/30'
	},
	{
		value: 'rocket',
		labelBn: 'রকেট',
		labelEn: 'Rocket',
		badgeBn: '০% ফি • ১-৬ ঘণ্টা',
		badgeEn: '0% Fee • 1-6 hrs',
		etaBn: '১–৬ ঘণ্টার মধ্যে',
		etaEn: 'Within 1–6 hours',
		icon: Smartphone,
		iconBg: 'bg-purple-600',
		activeRing:
			'border-purple-500 bg-purple-50/70 dark:bg-purple-500/10 ring-2 ring-purple-500/20',
		pillCls:
			'bg-purple-100 text-purple-700 border-purple-200 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/30'
	},
	{
		value: 'bank',
		labelBn: 'ব্যাংক',
		labelEn: 'Bank',
		badgeBn: '০% ফি • ২৪ ঘণ্টা',
		badgeEn: '0% Fee • 24 hrs',
		etaBn: '২৪ ঘণ্টার মধ্যে',
		etaEn: 'Within 24 hours',
		icon: Building2,
		iconBg: 'bg-blue-600',
		activeRing:
			'border-blue-500 bg-blue-50/70 dark:bg-blue-500/10 ring-2 ring-blue-500/20',
		pillCls:
			'bg-blue-100 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/30'
	},
	{
		value: 'wallet',
		labelBn: 'কাজী ওয়ালেট',
		labelEn: 'KAZI Wallet',
		badgeBn: 'তাৎক্ষণিক ⚡',
		badgeEn: 'Instant ⚡',
		etaBn: 'তাৎক্ষণিক ক্রেডিট',
		etaEn: 'Instant credit',
		icon: Wallet,
		iconBg: 'bg-[#5B4DFF]',
		activeRing:
			'border-[#5B4DFF] bg-[#5B4DFF]/5 dark:bg-[#5B4DFF]/15 ring-2 ring-[#5B4DFF]/25',
		pillCls:
			'bg-violet-100 text-[#5B4DFF] border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/30'
	}
];

export const PRESET_AMOUNTS = [100, 500, 1000, 2000];
export const BANK_SUGGESTIONS = ['BRAC Bank', 'Dutch-Bangla Bank', 'Islami Bank', 'City Bank', 'EBL'];

export const bnToEnMap: Record<string, string> = {
	'০': '0',
	'১': '1',
	'২': '2',
	'৩': '3',
	'৪': '4',
	'৫': '5',
	'৬': '6',
	'৭': '7',
	'৮': '8',
	'৯': '9'
};
