import { Smartphone, CreditCard, Banknote, Wallet } from 'lucide-svelte';
import type { GatewayId } from './types';

export const BASE_PATH = '/admin/system-settings/payment-methods';

export const PROVIDER_OPTIONS = [
	{ id: 'Bkash', name: 'Bkash', bnName: 'বিকাশ', gateway: 'bkash' as GatewayId, defaultType: 'Payment (Manual)', icon: Smartphone },
	{ id: 'Nagad', name: 'Nagad', bnName: 'নগদ', gateway: 'nagad' as GatewayId, defaultType: 'Payment (Manual)', icon: Smartphone },
	{ id: 'Rocket', name: 'Rocket', bnName: 'রকেট', gateway: 'rocket' as GatewayId, defaultType: 'Payment (Manual)', icon: Smartphone },
	{ id: 'SSL Commerz', name: 'SSL Commerz', bnName: 'এসএসএল কমার্স', gateway: 'sslcommerz' as GatewayId, defaultType: 'Automated Gateway (API)', icon: CreditCard },
	{ id: 'AamarPay', name: 'AamarPay', bnName: 'আমারপে', gateway: null, defaultType: 'Automated Gateway (API)', icon: CreditCard },
	{ id: 'Upay', name: 'Upay', bnName: 'উপায়', gateway: null, defaultType: 'Payment (Manual)', icon: Smartphone },
	{ id: 'Cash On Delivery', name: 'Cash On Delivery', bnName: 'ক্যাশ অন ডেলিভারি', gateway: 'cod' as GatewayId, defaultType: 'Payment (Manual)', icon: Banknote }
] as const;

export const WALLET_PROVIDER = 'KAZI Wallet';

export function providerIcon(provider: string) {
	if (provider === WALLET_PROVIDER) return Wallet;
	return PROVIDER_OPTIONS.find((p) => p.name === provider)?.icon ?? Smartphone;
}

export const PAYMENT_TYPE_OPTIONS = [
	{ id: 'Sent Money (Manual)', key: 'pm_type_manual_sent' },
	{ id: 'Payment (Manual)', key: 'pm_type_manual_pay' },
	{ id: 'Automated Gateway (API)', key: 'pm_type_api' }
] as const;

// Which fields must be present before a gateway can go live.
export const REQUIRED_CREDENTIALS: Record<string, { plain: string[]; secret: string[] }> = {
	sslcommerz: { plain: ['store_id'], secret: ['store_pass'] },
	bkash: { plain: [], secret: ['app_key', 'app_secret'] },
	nagad: { plain: ['merchant_id'], secret: ['private_key'] }
};

export const BASE_URL_HINTS: Record<string, { sandbox: string; live: string }> = {
	sslcommerz: { sandbox: 'https://sandbox.sslcommerz.com', live: 'https://securepay.sslcommerz.com' },
	bkash: { sandbox: 'https://tokenized.sandbox.bka.sh/v1.2.0-beta', live: 'https://tokenized.pay.bka.sh/v1.2.0-beta' }
};

// Data templates customers see at checkout (content, not UI chrome); copied verbatim from the previous page.
export const DEFAULT_INSTRUCTIONS: Record<string, string> = {
	Bkash: `১. আপনার মোবাইল থেকে *247# ডায়াল করুন অথবা বিকাশ অ্যাপ খুলুন।
২. মেনু থেকে Make Payment (পেমেন্ট) করুন নির্বাচন করুন।
৩. আমাদের বিকাশ নাম্বার লিখুন: 01790081623
৪. পরিমাণ লিখুন: [টাকার পরিমাণ]
৫. Reference (রেফারেন্স) লিখুন: [অর্ডার আইডি / ইনভয়েস নাম্বার / আপনার নাম]
৬. আপনার বিকাশ পিন দিয়ে লেনদেনটি নিশ্চিত করুন।
৭. সফল লেনদেনের পর বিকাশ থেকে একটি কনফার্মেশন SMS পাবেন।
৮. 6/12 Hours Ar Modee Confrim Hoye Jabe`,
	Nagad: `১. আপনার মোবাইল থেকে *167# ডায়াল করুন অথবা নগদ অ্যাপ ওপেন করুন।
২. মেনু থেকে Merchant Pay (পেমেন্ট) নির্বাচন করুন।
৩. আমাদের নগদ মার্চেন্ট নাম্বার লিখুন: 01XXXXXXXXX
৪. পরিমাণ লিখুন: [টাকার পরিমাণ]
৫. রেফারেন্সে আপনার [অর্ডার আইডি] লিখুন।
৬. নগদ পিন কোড দিয়ে লেনদেন সম্পন্ন করুন এবং প্রাপ্ত TrxID প্রদান করুন।
৭. সফল পেমেন্টের পর দ্রুত অর্ডার কনফার্ম হবে।`,
	Rocket: `১. আপনার রকেট অ্যাপ ওপেন করুন অথবা *322# ডায়াল করুন।
২. মার্চেন্ট পে নির্বাচন করে বিলার কোড দিন বা সেন্ড মানি করুন।
৩. আমাদের রকেট নম্বর: 01XXXXXXXXX-X
৪. রেফারেন্সে অর্ডার আইডি দিন এবং পিন দিয়ে লেনদেন সম্পন্ন করুন।
৫. প্রাপ্ত TrxID সেভ রাখুন এবং ফর্মে ইনপুট করুন।`,
	'Cash On Delivery': `অর্ডার ডেলিভারির সময় নগদ টাকা ডেলিভারি ম্যানের কাছে পরিশোধ করুন।
ভাংতি বা বড় নোট থাকলে ডেলিভারি ম্যানকে আগে থেকে অবগত করুন।`,
	'SSL Commerz': `ভিসা, মাস্টারকার্ড, অ্যামেক্স কার্ড, নেক্সাসপে এবং সকল বাংলাদেশি মোবাইল ব্যাংকিং ও ইন্টারনেট ব্যাংকিংয়ের মাধ্যমে সম্পূর্ণ নিরাপদ ইনস্ট্যান্ট পেমেন্ট।`
};

export const INSTRUCTION_TAGS = ['[টাকার পরিমাণ]', '[অর্ডার আইডি]'];
