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
	{ key: 'all', labelEn: 'All', labelBn: 'সব' },
	{ key: 'pending', labelEn: 'Pending', labelBn: 'পেন্ডিং' },
	{ key: 'processing', labelEn: 'Processing', labelBn: 'প্রসেসিং' },
	{ key: 'completed', labelEn: 'Completed', labelBn: 'সম্পন্ন' },
	{ key: 'failed_rejected', labelEn: 'Rejected / Failed', labelBn: 'রিজেক্ট/ব্যর্থ' },
	{ key: 'cancelled', labelEn: 'Cancelled', labelBn: 'বাতিলকৃত' }
];
