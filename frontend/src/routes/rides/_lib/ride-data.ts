import { Banknote, Bike, Bus, Car, Crown, Smartphone, Wallet } from "lucide-svelte";
import { isValidCoordinate } from "$lib/utils/geo";

export const DHAKA_PRESETS = [
	{ label: 'ধানমন্ডি ২৭', labelEn: 'Dhanmondi 27', lat: 23.7512, lng: 90.3742 },
	{ label: 'ধানমন্ডি ৩২ (লেকপার)', labelEn: 'Dhanmondi 32', lat: 23.7525, lng: 90.3789 },
	{ label: 'সীমান্ত স্কয়ার (ধানমন্ডি)', labelEn: 'Shimanto Square Dhanmondi', lat: 23.7397, lng: 90.3752 },
	{ label: 'গুলশান ১ (সার্কেল)', labelEn: 'Gulshan 1 Circle', lat: 23.7808, lng: 90.4168 },
	{ label: 'গুলশান ২ (সার্কেল)', labelEn: 'Gulshan 2 Circle', lat: 23.7925, lng: 90.4144 },
	{ label: 'বনানী ১১', labelEn: 'Banani 11', lat: 23.7937, lng: 90.4066 },
	{ label: 'কামাল আতাতুর্ক এভিনিউ', labelEn: 'Kemal Ataturk Ave Banani', lat: 23.7933, lng: 90.4045 },
	{ label: 'মিরপুর ১০ (গোলচত্বর)', labelEn: 'Mirpur 10 Circle', lat: 23.8069, lng: 90.3687 },
	{ label: 'মিরপুর ১', labelEn: 'Mirpur 1', lat: 23.7956, lng: 90.3537 },
	{ label: 'মিরপুর ১২', labelEn: 'Mirpur 12', lat: 23.8272, lng: 90.3644 },
	{ label: 'মিরপুর ডিওএইচএস', labelEn: 'Mirpur DOHS', lat: 23.8341, lng: 90.3678 },
	{ label: 'উত্তরা সেক্টর ৭', labelEn: 'Uttara Sector 7', lat: 23.8696, lng: 90.4005 },
	{ label: 'উত্তরা সেক্টর ৩ (ফ্রেন্ডস ক্লাব)', labelEn: 'Uttara Sector 3', lat: 23.8654, lng: 90.3952 },
	{ label: 'উত্তরা সেক্টর ১০', labelEn: 'Uttara Sector 10', lat: 23.8821, lng: 90.3884 },
	{ label: 'মতিঝিল শাপলা চত্বর', labelEn: 'Motijheel Shapla Chattar', lat: 23.733, lng: 90.4172 },
	{ label: 'বসুন্ধরা R/A (গেট)', labelEn: 'Bashundhara Main Gate', lat: 23.8151, lng: 90.4255 },
	{ label: 'বসুন্ধরা ব্লক সি', labelEn: 'Bashundhara Block C', lat: 23.8188, lng: 90.4312 },
	{ label: 'শাহজালাল আন্তর্জাতিক বিমানবন্দর', labelEn: 'HSIA Airport Terminal 1 & 2', lat: 23.8433, lng: 90.3978 },
	{ label: 'মহাখালী বাস টার্মিনাল', labelEn: 'Mohakhali Bus Terminal', lat: 23.7777, lng: 90.4005 },
	{ label: 'মহাখালী আমতলী', labelEn: 'Mohakhali Amtoli', lat: 23.7801, lng: 90.4035 },
	{ label: 'ফার্মগেট (আনন্দ সিনেমা)', labelEn: 'Farmgate Ananda', lat: 23.7571, lng: 90.3888 },
	{ label: 'শাহবাগ (পিজি হাসপাতাল)', labelEn: 'Shahbagh BSMMU', lat: 23.7388, lng: 90.3958 },
	{ label: 'কারওয়ান বাজার', labelEn: 'Karwan Bazar', lat: 23.7516, lng: 90.3934 },
	{ label: 'পান্থপথ (স্কয়ার হাসপাতাল)', labelEn: 'Panthapath Square Hospital', lat: 23.7519, lng: 90.3855 },
	{ label: 'তেজগাঁও শিল্পাঞ্চল', labelEn: 'Tejgaon Industrial Area', lat: 23.7644, lng: 90.4048 },
	{ label: 'শ্যামলী স্কয়ার', labelEn: 'Shyamoli Square', lat: 23.7717, lng: 90.3625 },
	{ label: 'মোহাম্মদপুর টাউন হল', labelEn: 'Mohammadpur Town Hall', lat: 23.7594, lng: 90.3621 },
	{ label: 'মোহাম্মদপুর রিং রোড', labelEn: 'Mohammadpur Ring Road', lat: 23.7661, lng: 90.3582 },
	{ label: 'বারিধারা ডিপ্লোম্যাটিক জোন', labelEn: 'Baridhara Diplomatic Zone', lat: 23.8005, lng: 90.4218 },
	{ label: 'বাড্ডা লিংক রোড', labelEn: 'Badda Link Road', lat: 23.7802, lng: 90.4261 },
	{ label: 'রামপুরা ব্রিজ', labelEn: 'Rampura Bridge', lat: 23.7628, lng: 90.4244 },
	{ label: 'খিলগাঁও তালতলা', labelEn: 'Khilgaon Taltola', lat: 23.7518, lng: 90.4228 },
	{ label: 'মালিবাগ মোড়', labelEn: 'Malibagh Mor', lat: 23.7478, lng: 90.4132 },
	{ label: 'যাত্রাবাড়ী চৌরাস্তা', labelEn: 'Jatrabari Chowrasta', lat: 23.7118, lng: 90.4344 },
	{ label: 'সদরঘাট লঞ্চ টার্মিনাল', labelEn: 'Sadarghat Launch Terminal', lat: 23.7045, lng: 90.4125 },
	{ label: 'লালবাগ কেল্লা', labelEn: 'Lalbagh Fort', lat: 23.7196, lng: 90.3881 },
	{ label: 'গাবতলী বাস টার্মিনাল', labelEn: 'Gabtoli Bus Terminal', lat: 23.7845, lng: 90.3448 },
	{ label: 'সায়েদাবাদ বাস টার্মিনাল', labelEn: 'Sayedabad Bus Terminal', lat: 23.7192, lng: 90.4278 },
	{ label: 'কুড়িল বিশ্বরোড ফ্লাইওভার', labelEn: 'Kuril Bishwa Road', lat: 23.8185, lng: 90.4195 },
	{ label: 'আগারগাঁও নির্বাচন কমিশন ভবন', labelEn: 'Agargaon EC Bhaban', lat: 23.7788, lng: 90.3785 }
];

export const VEHICLES = [
	{ id: 'bike', label: 'কাজী বাইক', labelEn: 'Bike Express', desc: 'সবচেয়ে দ্রুত', descEn: 'Fastest commute', icon: Bike },
	{ id: 'car', label: 'কমফোর্ট কার', labelEn: 'Comfort', desc: 'এসি প্রিমিয়াম', descEn: 'Everyday AC sedan', icon: Car },
	{ id: 'premium', label: 'এক্সিকিউটিভ', labelEn: 'Executive', desc: 'বিজনেস ক্লাস', descEn: 'Business class', icon: Crown },
	{ id: 'shuttle', label: 'ম্যাক্স / শাটল', labelEn: 'Max (6 Seats)', desc: 'গ্রুপ ও ফ্যামিলি', descEn: 'Up to 6 seats', icon: Bus }
] as const;

export const PAYMENT_METHODS = [
	{ id: 'cash', label: 'ক্যাশ', labelEn: 'Cash', icon: Banknote },
	{ id: 'wallet', label: 'কাজী ওয়ালেট', labelEn: 'KAZI Wallet', icon: Wallet },
	{ id: 'bkash', label: 'বিকাশ', labelEn: 'bKash', icon: Smartphone }
] as const;

export const STATUS_STEPS = [
	{ key: 'requested', label: 'ড্রাইভার খোঁজা হচ্ছে' },
	{ key: 'accepted', label: 'ড্রাইভার নিশ্চিত' },
	{ key: 'driver_arriving', label: 'পিকআপে পৌঁছেছে' },
	{ key: 'in_progress', label: 'যাত্রা চলছে' },
	{ key: 'completed', label: 'সম্পন্ন' }
];

export const CANCEL_REASONS = [
	'পরিকল্পনা পরিবর্তন হয়েছে',
	'ড্রাইভার অনেক দূরে',
	'অপেক্ষা করার সময় অনেক বেশি',
	'ভুল লোকেশন দিয়েছি',
	'অন্য যানবাহন পেয়েছি'
];

/** Checks whether coordinates fall within Bangladesh's geographic boundary (~20.5°N - 26.65°N, 88.0°E - 92.7°E). */
export function isInsideBangladesh(lat?: number | null, lng?: number | null): boolean {
	if (lat == null || lng == null || !Number.isFinite(lat) || !Number.isFinite(lng)) return false;
	return lat >= 20.5 && lat <= 26.65 && lng >= 88.0 && lng <= 92.7;
}


export function formatBDT(paisa?: number): string {
	const val = Number.isFinite(paisa) ? (paisa as number) : 0;
	return '৳' + Math.round(val / 100).toLocaleString('bn-BD');
}

export function stepIndex(status?: string): number {
	const idx = STATUS_STEPS.findIndex((s) => s.key === status);
	return idx >= 0 ? idx : 0;
}

export function statusBadgeText(status?: string): string {
	switch (status) {
		case 'requested':
			return 'নিকটস্থ ড্রাইভার খোঁজা হচ্ছে...';
		case 'accepted':
			return 'ড্রাইভার নিশ্চিত হয়েছেন!';
		case 'driver_arriving':
			return 'ড্রাইভার পিকআপ পয়েন্টের দিকে আসছেন';
		case 'in_progress':
			return 'আপনার যাত্রা চলছে';
		case 'completed':
			return 'যাত্রা সম্পন্ন হয়েছে';
		case 'cancelled':
			return 'রাইড বাতিল হয়েছে';
		default:
			return status || 'প্রসেসিং';
	}
}
