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
		titleBn: '৫০ টাকা ফ্ল্যাট ছাড়',
		titleEn: '৳50 Flat Discount',
		descBn: 'সর্বনিম্ন ৳২৫০ অর্ডারে প্রযোজ্য',
		descEn: 'On orders of ৳250 or more',
		expiryBn: '৩০ দিন বাকি',
		expiryEn: '30 days left',
		type: 'flat'
	},
	{
		code: 'KAZIFREE',
		titleBn: 'আনলিমিটেড ফ্রি ডেলিভারি',
		titleEn: 'Unlimited Free Delivery',
		descBn: '৳১৯৯ এর বেশি যেকোনো খাবার অর্ডারে',
		descEn: 'On all orders above ৳199',
		expiryBn: '১৫ দিন বাকি',
		expiryEn: '15 days left',
		type: 'delivery'
	},
	{
		code: 'KAZI20',
		titleBn: '২০% ক্যাশব্যাক অফার',
		titleEn: '20% Cashback Offer',
		descBn: 'কাজি ওয়ালেট বা অনলাইন পেমেন্টে প্রযোজ্য',
		descEn: 'Valid on KaziPay or digital payment',
		expiryBn: '৭ দিন বাকি',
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

export function toBengaliNum(num: number | string, isBn = true): string {
	if (!isBn) return String(num);
	const bengaliDigits = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];
	return String(num)
		.split('')
		.map((d) => bengaliDigits[Number(d)] ?? d)
		.join('');
}
