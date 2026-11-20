import type { StatusFilter } from './types';

export const settlementRejectPresets = [
	'ভুল অ্যাকাউন্ট নম্বর',
	'অ্যাকাউন্ট লিমিট অতিক্রম',
	'ভেরিফিকেশন প্রয়োজন',
	'ডুপ্লিকেট রিকোয়েস্ট'
];

export const cashoutFailPresets = [
	'ভুল অ্যাকাউন্ট নম্বর',
	'অ্যাকাউন্ট সীমা অতিক্রম করেছে',
	'অ্যাকাউন্ট নিষ্ক্রিয় বা যাচাইকৃত নয়',
	'রাইডারের অনুরোধে বাতিল'
];


export const statusChips: { key: StatusFilter; label: string }[] = [
	{ key: 'all', label: 'সব' },
	{ key: 'pending', label: 'পেন্ডিং' },
	{ key: 'processing', label: 'প্রসেসিং' },
	{ key: 'completed', label: 'সম্পন্ন' },
	{ key: 'failed_rejected', label: 'রিজেক্ট/ব্যর্থ' },
	{ key: 'cancelled', label: 'বাতিলকৃত' }
];
