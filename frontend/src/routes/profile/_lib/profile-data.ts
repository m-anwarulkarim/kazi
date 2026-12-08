export interface VoucherItem {
	code: string;
	titleBn: string;
	titleEn: string;
	descBn: string;
	descEn: string;
	expiryBn: string;
	expiryEn: string;
	type: 'flat' | 'delivery' | 'cashback';
}

export const availableVouchers: VoucherItem[] = [
	{
		code: 'WELCOME50',
		titleBn: '',
		titleEn: '৳50 Flat Discount',
		descBn: '',
		descEn: 'On orders of ৳250 or more',
		expiryBn: '30 days left',
		expiryEn: '30 days left',
		type: 'flat'
	},
	{
		code: 'KAZIFREE',
		titleBn: '',
		titleEn: 'Unlimited Free Delivery',
		descBn: '',
		descEn: 'On all orders above ৳199',
		expiryBn: '15 days left',
		expiryEn: '15 days left',
		type: 'delivery'
	},
	{
		code: 'KAZI20',
		titleBn: '',
		titleEn: '20% Cashback Offer',
		descBn: '',
		descEn: 'Valid on KaziPay or digital payment',
		expiryBn: '7 days left',
		expiryEn: '7 days left',
		type: 'cashback'
	}
];

export function formatDate(dateStr: string, isBn = true): string {
	try {
		const d = new Date(dateStr);
		return d.toLocaleDateString(isBn ? 'bn-BD' : 'en-US', {
			year: 'numeric',
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	} catch {
		return dateStr;
	}
}

export function toBengaliNum(num: number | string, _isBn = false): string {
	return String(num);
}
