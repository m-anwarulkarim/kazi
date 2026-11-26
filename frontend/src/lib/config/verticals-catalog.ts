export interface VerticalCategoryOption {
	key: string;
	en: string;
	bn: string;
}

export interface VerticalOffer {
	id: string;
	vertical: string;
	category: string;
	title: string;
	title_bn?: string | null;
	description?: string | null;
	description_bn?: string | null;
	provider_name: string;
	provider_name_bn?: string | null;
	price_paisa: number;
	price_bdt: number;
	duration_label: string;
	duration_label_bn?: string | null;
	badge?: string | null;
	badge_bn?: string | null;
	image_url?: string | null;
	rating_avg: number;
	rating_count: number;
	bookings_count: number;
	total_capacity?: number | null;
	remaining_capacity?: number | null;
	occupied_seats: string[];
	metadata: Record<string, any>;
	is_featured: boolean;
	is_active: boolean;
	sort_order: number;
}

export interface VerticalConfig {
	slug: string;
	emoji: string;
	title: string;
	titleBn: string;
	subtitle: string;
	subtitleBn: string;
	badge: string;
	badgeBn: string;
	accent: string;
	ctaLabel: string;
	ctaLabelBn: string;
	supportsSeatMap?: boolean;
	categories: VerticalCategoryOption[];
}

export const VERTICALS_CATALOG: Record<string, VerticalConfig> = {
	home: {
		slug: 'home',
		emoji: '🔧',
		title: 'Home Services & Repair',
		titleBn: 'হোম সার্ভিস ও রিপেয়ার',
		subtitle: 'AC servicing, electrician, plumber & home deep cleaning — verified technicians with warranty',
		subtitleBn: 'এসি সার্ভিসিং, ইলেকট্রিশিয়ান, প্লাম্বার ও হোম ডিপ ক্লিনিং — ভেরিফায়েড টেকনিশিয়ান ও ওয়ারেন্টিসহ',
		badge: '7-Day Service Warranty',
		badgeBn: '৭ দিনের সার্ভিস ওয়ারেন্টি',
		accent: 'from-[#072B1F] via-[#0B3D2C] to-[#062218]',
		ctaLabel: 'Book Service',
		ctaLabelBn: 'সার্ভিস বুক করুন',
		categories: [
			{ key: 'ac_repair', en: 'AC Service & Repair', bn: 'এসি সার্ভিস' },
			{ key: 'cleaning', en: 'Home Deep Cleaning', bn: 'হোম ক্লিনিং' },
			{ key: 'electrical', en: 'Electrical', bn: 'ইলেকট্রিশিয়ান' },
			{ key: 'plumbing', en: 'Plumbing', bn: 'প্লাম্বিং' }
		]
	},
	beauty: {
		slug: 'beauty',
		emoji: '💅',
		title: 'Beauty & Wellness at Home',
		titleBn: 'বিউটি ও ওয়েলনেস অ্যাট হোম',
		subtitle: "Experienced beauticians, spa therapists, and men's grooming experts right at your doorstep",
		subtitleBn: 'অভিজ্ঞ বিউটিশিয়ান, স্পা থেরাপিস্ট ও গ্রুমিং এক্সপার্ট এখন সরাসরি আপনার বাসায়',
		badge: '100% Hygienic Kit',
		badgeBn: '১০০% হাইজিনিক কিট',
		accent: 'from-[#072B1F] via-[#0D4230] to-[#062218]',
		ctaLabel: 'Book Slot',
		ctaLabelBn: 'স্লট বুক করুন',
		categories: [
			{ key: 'beauty', en: 'Facial & Salon', bn: 'ফেসিয়াল ও পার্লার' },
			{ key: 'massage', en: 'Spa & Massage', bn: 'স্পা ও ম্যাসাজ' },
			{ key: 'grooming', en: "Men's Grooming", bn: 'মেনস গ্রুমিং' },
			{ key: 'bridal', en: 'Bridal & Makeup', bn: 'ব্রাইডাল ও মেকআপ' }
		]
	},
	laundry: {
		slug: 'laundry',
		emoji: '👔',
		title: 'Laundry & Dry Cleaning Express',
		titleBn: 'লন্ড্রি ও ড্রাই ক্লিনিং এক্সপ্রেস',
		subtitle: 'Doorstep pickup and fast delivery with hygienic fabric care & steam ironing',
		subtitleBn: 'বাসা থেকে ফ্রি পিকআপ ও দ্রুত ডেলিভারিসহ প্রিমিয়াম স্টিম আয়রন',
		badge: '24-Hour Express Care',
		badgeBn: '২৪ ঘণ্টায় এক্সপ্রেস কেয়ার',
		accent: 'from-[#062A25] via-[#0B4138] to-[#05201B]',
		ctaLabel: 'Schedule Pickup',
		ctaLabelBn: 'পিকআপ শিডিউল করুন',
		categories: [
			{ key: 'laundry', en: 'Wash & Fold', bn: 'ওয়াশ ও ফোল্ড' },
			{ key: 'dry_clean', en: 'Dry Cleaning', bn: 'ড্রাই ক্লিনিং' },
			{ key: 'steam_iron', en: 'Steam Ironing', bn: 'স্টিম আয়রন' },
			{ key: 'shoe_care', en: 'Shoe & Bag Spa', bn: 'জুতা ও ব্যাগ কেয়ার' }
		]
	},
	telehealth: {
		slug: 'telehealth',
		emoji: '🩺',
		title: 'Telehealth Doctors & Home Lab Tests',
		titleBn: 'টেলিহেলথ ডাক্তার ও হোম ল্যাব টেস্ট',
		subtitle: 'Live video consultations with verified doctors, digital e-prescriptions & doorstep diagnostics',
		subtitleBn: 'ভেরিফায়েড ডাক্তারের সাথে লাইভ ভিডিও কনসালটেশন, ডিজিটাল ই-প্রেসক্রিপশন ও হোম ল্যাব টেস্ট',
		badge: 'BMDC Verified Doctors',
		badgeBn: 'ভেরিফায়েড ডাক্তার',
		accent: 'from-[#072C1E] via-[#0A452E] to-[#052116]',
		ctaLabel: 'Book Appointment',
		ctaLabelBn: 'অ্যাপয়েন্টমেন্ট নিন',
		categories: [
			{ key: 'general_physician', en: 'General Physician', bn: 'মেডিসিন / সাধারণ' },
			{ key: 'pediatrics', en: 'Pediatrics & Child', bn: 'শিশু রোগ' },
			{ key: 'dermatology', en: 'Skin & Hair', bn: 'চর্ম ও চুল' },
			{ key: 'lab_test', en: 'Home Lab Test', bn: 'হোম ল্যাব টেস্ট' }
		]
	},
	travel: {
		slug: 'travel',
		emoji: '✈️',
		title: 'Travel, Hotels & Flight Booking',
		titleBn: 'ট্রাভেল, হোটেল ও ফ্লাইট বুকিং',
		subtitle: 'Transparent bookings for resorts, boutique hotels, domestic flights & curated tour packages',
		subtitleBn: 'রিসোর্ট, হোটেল, ফ্লাইট ও ট্যুর প্যাকেজে স্বচ্ছ মূল্যে তাৎক্ষণিক বুকিং',
		badge: 'Zero Hidden Charges',
		badgeBn: 'জিরো হিডেন চার্জ',
		accent: 'from-[#092B1E] via-[#0F402C] to-[#062016]',
		ctaLabel: 'Book Trip',
		ctaLabelBn: 'ট্রিপ বুক করুন',
		categories: [
			{ key: 'hotel', en: 'Hotels & Resorts', bn: 'হোটেল ও রিসোর্ট' },
			{ key: 'flight', en: 'Flights', bn: 'ফ্লাইট' },
			{ key: 'tour_package', en: 'Tour Packages', bn: 'ট্যুর প্যাকেজ' }
		]
	},
	transport: {
		slug: 'transport',
		emoji: '🚌',
		title: 'Public Transport & Intercity Tickets',
		titleBn: 'পাবলিক ট্রান্সপোর্ট ও ইন্টারসিটি টিকিট',
		subtitle: 'Choose your exact seat on intercity buses, rail, metro passes & eco-mobility',
		subtitleBn: 'সিট ম্যাপ থেকে পছন্দের সিট বেছে নিন — ইন্টারসিটি বাস, মেট্রো ও ট্রেন ই-টিকিট',
		badge: 'Live Seat Selection & E-Ticket',
		badgeBn: 'লাইভ সিট ও ই-টিকিট',
		accent: 'from-[#07281F] via-[#0C3E2F] to-[#051F17]',
		ctaLabel: 'Select Seat & Book',
		ctaLabelBn: 'সিট বেছে বুক করুন',
		supportsSeatMap: true,
		categories: [
			{ key: 'bus', en: 'AC / Non-AC Bus', bn: 'বাস টিকেট' },
			{ key: 'train', en: 'Train / Rail', bn: 'ট্রেন টিকেট' },
			{ key: 'metro', en: 'Metro Pass', bn: 'মেট্রো পাস' },
			{ key: 'ferry', en: 'Launch / Ferry', bn: 'লঞ্চ / ফেরি' }
		]
	},
	events: {
		slug: 'events',
		emoji: '🎬',
		title: 'Movies, Concerts & Event Tickets',
		titleBn: 'মুভি, কনসার্ট ও ইভেন্ট টিকেটিং',
		subtitle: 'Interactive seat picker & instant encrypted QR passes for cinema, concerts & live shows',
		subtitleBn: 'ইন্টারঅ্যাক্টিভ সিট ম্যাপ ও তাৎক্ষণিক QR টিকেট পাস — সিনেমা, কনসার্ট ও ইভেন্ট',
		badge: 'Interactive Seat Map + QR Pass',
		badgeBn: 'সিট ম্যাপ + QR পাস',
		accent: 'from-[#072B20] via-[#0E4332] to-[#051E16]',
		ctaLabel: 'Pick Seats & Book',
		ctaLabelBn: 'সিট নির্বাচন করুন',
		supportsSeatMap: true,
		categories: [
			{ key: 'movie', en: 'Movies & Cinema', bn: 'মুভি ও সিনেমা' },
			{ key: 'concert', en: 'Concerts & Music', bn: 'কনসার্ট' },
			{ key: 'sports', en: 'Sports', bn: 'স্পোর্টস' },
			{ key: 'conference', en: 'Tech & Expo', bn: 'কনফারেন্স ও এক্সপো' }
		]
	},
	charity: {
		slug: 'charity',
		emoji: '💚',
		title: 'KAZI Charity & Food Bank',
		titleBn: 'কাজী চ্যারিটি ও ফুড ব্যাংক',
		subtitle: '100% transparent Zakat, Sadaqah, food bank meals & disaster relief with instant receipts',
		subtitleBn: '১০০% স্বচ্ছ জাকাত, সাদাকা, ফুড ব্যাংক ও দুর্যোগ ত্রাণে অনুদান — তাৎক্ষণিক রসিদসহ',
		badge: '100% Verified Impact Transparency',
		badgeBn: '১০০% স্বচ্ছ ইমপ্যাক্ট রসিদ',
		accent: 'from-emerald-700 via-teal-700 to-green-800',
		ctaLabel: 'Donate Now',
		ctaLabelBn: 'অনুদান দিন',
		categories: [
			{ key: 'voluntary', en: 'Food Bank & Meals', bn: 'খাদ্য ও ফুড ব্যাংক' },
			{ key: 'fixed', en: 'Zakat & Sadaqah', bn: 'জাকাত ও সাদাকা' },
			{ key: 'roundup', en: 'Disaster Relief & Green', bn: 'ত্রাণ ও পরিবেশ' }
		]
	}
};

export const VERTICAL_SLUGS = Object.keys(VERTICALS_CATALOG);
