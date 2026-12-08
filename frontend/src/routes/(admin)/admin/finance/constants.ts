import type { StatusFilter } from './types';

export const settlementRejectPresets = [
	'Invalid account number',
	'Account limit exceeded',
	'Identity verification required',
	'Duplicate request'
];

export const cashoutFailPresets = [
	'Invalid account number',
	'Account limit exceeded',
	'Inactive or unverified account',
	'Cancelled on driver request'
];

export const statusChips: { key: StatusFilter; labelEn: string; labelBn: string }[] = [
	{ key: 'all', labelEn: 'All', labelBn: '' },
	{ key: 'pending', labelEn: 'Pending', labelBn: '' },
	{ key: 'processing', labelEn: 'Processing', labelBn: '' },
	{ key: 'completed', labelEn: 'Completed', labelBn: '' },
	{ key: 'failed_rejected', labelEn: 'Rejected / Failed', labelBn: '' },
	{ key: 'cancelled', labelEn: 'Cancelled', labelBn: '' }
];
