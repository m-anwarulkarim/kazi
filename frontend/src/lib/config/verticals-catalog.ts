export interface ServiceOffer {
	id: string;
	title: string;
	titleBn?: string;
	provider: string;
	providerBn?: string;
	priceBdt: number;
	duration: string;
	durationBn?: string;
	rating: number;
	badge?: string;
	badgeBn?: string;
}

export interface VerticalConfig {
	slug: string;
	title: string;
	titleBn?: string;
	subtitle: string;
	subtitleBn?: string;
	badge: string;
	badgeBn?: string;
	accent: string;
	ctaLabel: string;
	ctaLabelBn?: string;
	offers: ServiceOffer[];
}

export const VERTICALS_CATALOG: Record<string, VerticalConfig> = {
	home: {
		slug: 'home',
		title: 'Home Services & Repair',
		titleBn: 'হোম সার্ভিস ও রিপেয়ার (Home Services)',
		subtitle: 'AC servicing, electrician, plumber & home deep cleaning — verified technicians with 7-day warranty',
		subtitleBn: 'এসি সার্ভিসিং, ইলেকট্রিশিয়ান, প্লাম্বার ও হোম ডিপ ক্লিনিং — ভেরিফায়েড টেকনিশিয়ান ও ৭ দিনের ওয়ারেন্টি',
		badge: '7-Day Service Warranty',
		badgeBn: '৭ দিনের সার্ভিস ওয়ারেন্টি',
		accent: 'from-[#072B1F] via-[#0B3D2C] to-[#062218]',
		ctaLabel: 'Book Service',
		ctaLabelBn: 'সার্ভিস বুক করুন',
		offers: []
	},
	beauty: {
		slug: 'beauty',
		title: 'Beauty & Wellness at Home',
		titleBn: 'বিউটি ও ওয়েলনেস অ্যাট হোম',
		subtitle: 'Experienced beauticians and men’s grooming experts right at your doorstep',
		subtitleBn: 'অভিজ্ঞ বিউটিশিয়ান ও মেনস গ্রুমিং এক্সপার্ট এখন সরাসরি আপনার বাসায়',
		badge: '100% Hygienic Kit',
		badgeBn: '১০০% হাইজিনিক কিট',
		accent: 'from-[#072B1F] via-[#0D4230] to-[#062218]',
		ctaLabel: 'Book Slot',
		ctaLabelBn: 'স্লট বুক করুন',
		offers: []
	},
	laundry: {
		slug: 'laundry',
		title: 'Laundry & Dry Cleaning Express',
		titleBn: 'লন্ড্রি ও ড্রাই ক্লিনিং এক্সপ্রেস',
		subtitle: 'Free pickup and 24-hour delivery with premium steam ironing',
		subtitleBn: 'ফ্রি পিকআপ ও ২৪ ঘণ্টায় প্রিমিয়াম স্টিম আয়রনসহ ডেলিভারি',
		badge: '24-Hour Delivery',
		badgeBn: '২৪ ঘণ্টায় ডেলিভারি',
		accent: 'from-[#062A25] via-[#0B4138] to-[#05201B]',
		ctaLabel: 'Schedule Pickup',
		ctaLabelBn: 'পিকআপ শিডিউল করুন',
		offers: []
	},
	telehealth: {
		slug: 'telehealth',
		title: 'Telehealth Doctors & Home Lab Tests',
		titleBn: 'টেলিহেলথ ডাক্তার ও হোম ল্যাব টেস্ট',
		subtitle: 'Video consultations with BMDC-registered doctors, e-prescriptions & home blood sample collection',
		subtitleBn: 'BMDC রেজিস্টার্ড ডাক্তারের সাথে ভিডিও কনসালটেশন, ই-প্রেসক্রিপশন এবং বাসা থেকে ব্লাড স্যাম্পল কালেকশন',
		badge: 'BMDC Verified Doctors',
		badgeBn: 'BMDC ভেরিফায়েড ডাক্তার',
		accent: 'from-[#072C1E] via-[#0A452E] to-[#052116]',
		ctaLabel: 'Book Appointment',
		ctaLabelBn: 'অ্যাপয়েন্টমেন্ট নিন',
		offers: []
	},
	travel: {
		slug: 'travel',
		title: 'Travel, Hotels & Flight Booking',
		titleBn: 'ট্রাভেল, হোটেল ও ফ্লাইট বুকিং',
		subtitle: "Instant deals and booking for Cox's Bazar, Sylhet, Sajek & domestic flights",
		subtitleBn: 'কক্সবাজার, সিলেট, সাজেক ও অভ্যন্তরীণ ফ্লাইটে তাৎক্ষণিক ডিল ও ইনস্ট্যান্ট বুকিং',
		badge: 'Zero Hidden Charges',
		badgeBn: 'জিরো হিডেন চার্জ',
		accent: 'from-[#092B1E] via-[#0F402C] to-[#062016]',
		ctaLabel: 'Book Trip',
		ctaLabelBn: 'ট্রিপ বুক করুন',
		offers: []
	},
	transport: {
		slug: 'transport',
		title: 'Public Transport & Intercity Tickets',
		titleBn: 'পাবলিক ট্রান্সপোর্ট ও ইন্টারসিটি টিকিট',
		subtitle: 'Metro Rail pass top-up, AC bus tickets & e-scooter QR rentals',
		subtitleBn: 'মেট্রোরেল পাস টপ-আপ, এসি বাস টিকিট এবং ই-স্কুটার QR রেন্টাল',
		badge: 'Instant E-Ticket',
		badgeBn: 'ইনস্ট্যান্ট ই-টিকিট',
		accent: 'from-[#07281F] via-[#0C3E2F] to-[#051F17]',
		ctaLabel: 'Book Ticket',
		ctaLabelBn: 'টিকিট বুক করুন',
		offers: []
	},
	events: {
		slug: 'events',
		title: 'Movies, Concerts & Event Tickets',
		titleBn: 'মুভি, কনসার্ট ও ইভেন্ট টিকেটিং',
		subtitle: 'Digital QR passes for Star Cineplex, live concerts & sports events',
		subtitleBn: 'স্টার সিনেপ্লেক্স, লাইভ কনসার্ট ও স্পোর্টস ইভেন্টের ডিজিটাল QR পাস',
		badge: 'Digital QR Entry',
		badgeBn: 'ডিজিটাল QR এন্ট্রি',
		accent: 'from-[#072B20] via-[#0E4332] to-[#051E16]',
		ctaLabel: 'Confirm Ticket',
		ctaLabelBn: 'টিকেট কনফার্ম করুন',
		offers: []
	},
	charity: {
		slug: 'charity',
		title: 'KAZI Charity & Food Bank (Micro-Donations)',
		titleBn: 'কাজী চ্যারিটি ও ফুড ব্যাংক (Micro-Donations)',
		subtitle: '100% transparent donations to families in need, food banks & disaster relief',
		subtitleBn: '১০০% স্বচ্ছভাবে অসহায় মানুষ, ফুড ব্যাংক এবং দুর্যোগ ত্রাণে অনুদান দিন',
		badge: '100% Zakat & Sadaqah Transparency',
		badgeBn: '১০০% জাকাত ও সাদাকা স্বচ্ছতা',
		accent: 'from-emerald-600 to-green-600',
		ctaLabel: 'Donate Now',
		ctaLabelBn: 'অনুদান দিন',
		offers: []
	}
};
