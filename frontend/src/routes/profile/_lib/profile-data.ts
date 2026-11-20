export const availableVouchers = [
	{
		code: 'WELCOME50',
		title: '৫০ টাকা ফ্ল্যাট ছাড়',
		desc: 'সর্বনিম্ন ৳২৫০ অর্ডারে প্রযোজ্য',
		expiry: '৩০ দিন বাকি',
		type: 'flat'
	},
	{
		code: 'KAZIFREE',
		title: 'আনলিমিটেড ফ্রি ডেলিভারি',
		desc: '৳১৯৯ এর বেশি যেকোনো খাবার অর্ডারে',
		expiry: '১৫ দিন বাকি',
		type: 'delivery'
	},
	{
		code: 'KAZI20',
		title: '২০% ক্যাশব্যাক অফার',
		desc: 'কাজি ওয়ালেট বা অনলাইন পেমেন্টে প্রযোজ্য',
		expiry: '৭ দিন বাকি',
		type: 'cashback'
	}
];

export function formatDate(dateStr: string): string {
	try {
		const d = new Date(dateStr);
		return d.toLocaleDateString('bn-BD', {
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

export function toBengaliNum(num: number): string {
	const bengaliDigits = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];
	return String(num)
		.split('')
		.map((d) => bengaliDigits[Number(d)] ?? d)
		.join('');
}
