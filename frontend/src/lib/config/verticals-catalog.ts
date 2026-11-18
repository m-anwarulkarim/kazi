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
		offers: [
			{ id: 'h1', title: 'AC Master Cleaning & Gas Check', titleBn: 'এসি মাস্টার ক্লিনিং ও গ্যাস চেক', provider: 'Kazi CoolCare Pro', priceBdt: 950, duration: '90 min', durationBn: '৯০ মি.', rating: 4.9, badge: 'Popular', badgeBn: 'জনপ্রিয়' },
			{ id: 'h2', title: 'Home Deep Cleaning (2 Bedroom)', titleBn: 'হোম ডিপ ক্লিনিং (২ বেডরুম)', provider: 'Sparkle Home BD', priceBdt: 2400, duration: '3 hrs', durationBn: '৩ ঘণ্টা', rating: 4.8 },
			{ id: 'h3', title: 'Electrician & Fan/Board Repair', titleBn: 'ইলেকট্রিশিয়ান ও ফ্যান/বোর্ড রিপেয়ার', provider: 'VoltFix Express', priceBdt: 450, duration: '45 min', durationBn: '৪৫ মি.', rating: 4.9 },
			{ id: 'h4', title: 'Emergency Plumbing & Pipe Leak Fix', titleBn: 'জরুরি প্লাম্বিং ও পাইপ লিক ফিক্স', provider: 'AquaFix Dhaka', priceBdt: 550, duration: '60 min', durationBn: '৬০ মি.', rating: 4.7 }
		]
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
		offers: [
			{ id: 'b1', title: 'Gold Facial & Skin Glow Package', titleBn: 'গোল্ড ফেসিয়াল ও স্কিন গ্লো প্যাকেজ', provider: 'Persona Home Studio', priceBdt: 1850, duration: '75 min', durationBn: '৭৫ মি.', rating: 4.9, badge: 'Bestseller', badgeBn: 'বেস্টসেলার' },
			{ id: 'b2', title: "Men's Haircut + Beard Styling", titleBn: 'মেনস হেয়ারকাট + বেয়ার্ড স্টাইলিং', provider: 'Gentleman Barbers', priceBdt: 650, duration: '45 min', durationBn: '৪৫ মি.', rating: 4.8 },
			{ id: 'b3', title: 'Manicure & Pedicure Spa', titleBn: 'মেনিকিউর ও পেডিকিউর স্পা', provider: 'GlamAtHome BD', priceBdt: 1200, duration: '60 min', durationBn: '৬০ মি.', rating: 4.9 },
			{ id: 'b4', title: 'Bridal Pre-Glow Care', titleBn: 'ব্রাইডাল প্রি-গ্লো কেয়ার', provider: 'Aura Beauty Pro', priceBdt: 4500, duration: '2.5 hrs', durationBn: '২.৫ ঘণ্টা', rating: 5.0 }
		]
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
		offers: [
			{ id: 'l1', title: 'Wash & Fold (5 kg Pack)', titleBn: 'ওয়াশ অ্যান্ড ফোল্ড (৫ কেজি প্যাক)', provider: 'Kazi CleanLab', priceBdt: 490, duration: '24 hrs', durationBn: '২৪ ঘণ্টা', rating: 4.9, badge: 'Best Value', badgeBn: 'সেরা ভ্যালু' },
			{ id: 'l2', title: 'Premium Suit / Blazer Dry Clean', titleBn: 'প্রিমিয়াম স্যুট / ব্লেজার ড্রাই ক্লিন', provider: 'Bandbox Express', priceBdt: 550, duration: '48 hrs', durationBn: '৪৮ ঘণ্টা', rating: 4.8 },
			{ id: 'l3', title: 'Saree / Panjabi Dry Wash + Steam', titleBn: 'শাড়ি / পাঞ্জাবি ড্রাই ওয়াশ + স্টিম', provider: 'SilkCare Dhaka', priceBdt: 380, duration: '36 hrs', durationBn: '৩৬ ঘণ্টা', rating: 4.9 },
			{ id: 'l4', title: 'Shoe / Sneakers Deep Cleaning', titleBn: 'জুতা / স্নিকার্স ডিপ ক্লিনিং', provider: 'SneakerSpa BD', priceBdt: 450, duration: '48 hrs', durationBn: '৪৮ ঘণ্টা', rating: 4.8 }
		]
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
		offers: [
			{ id: 't1', title: 'General Physician Video Consultation', titleBn: 'জেনারেল ফিজিশিয়ান ভিডিও কনসালটেশন', provider: 'Dr. Rafiul Islam (MBBS)', providerBn: 'ডা. রাফিউল ইসলাম (MBBS)', priceBdt: 399, duration: '15 min', durationBn: '১৫ মি.', rating: 4.9, badge: 'Online Now', badgeBn: 'এখনই অনলাইন' },
			{ id: 't2', title: 'Pediatrics Specialist Consultation', titleBn: 'শিশু বিশেষজ্ঞ (Pediatrics) পরামর্শ', provider: 'Dr. Tasnim Jahan (FCPS)', providerBn: 'ডা. তাসনিম জাহান (FCPS)', priceBdt: 650, duration: '20 min', durationBn: '২০ মি.', rating: 5.0 },
			{ id: 't3', title: 'Complete Blood Checkup (CBC + Lipid + Sugar)', titleBn: 'কমপ্লিট ব্লাড চেকআপ (CBC + লিপিড + সুগার)', provider: 'Praava / Kazi HomeLab', priceBdt: 1450, duration: 'Home Sample', durationBn: 'হোম স্যাম্পল', rating: 4.9 },
			{ id: 't4', title: 'Dietitian & Nutrition Consult', titleBn: 'ডায়েটিশিয়ান ও নিউট্রিশন কনসাল্ট', provider: 'Nutritionist Nadia', providerBn: 'নিউট্রিশনিস্ট নাদিয়া', priceBdt: 500, duration: '25 min', durationBn: '২৫ মি.', rating: 4.8 }
		]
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
		offers: [
			{ id: 'tr1', title: "Cox's Bazar Sea-View Resort (1 Night + Breakfast)", titleBn: 'কক্সবাজার সি-ভিউ রিসোর্ট (১ রাত + ব্রেকফাস্ট)', provider: 'Sayeman / Ocean Paradise', priceBdt: 5800, duration: '1 Night', durationBn: '১ রাত', rating: 4.9, badge: '30% Off', badgeBn: '৩০% ছাড়' },
			{ id: 'tr2', title: 'Sylhet Tea-Garden Luxury Cottage', titleBn: 'সিলেট টি-গার্ডেন লাক্সারি কটেজ', provider: 'Grand Sultan / Resort', priceBdt: 7200, duration: '1 Night', durationBn: '১ রাত', rating: 4.9 },
			{ id: 'tr3', title: "Dhaka → Cox's Bazar Air Ticket (One Way)", titleBn: 'ঢাকা ➔ কক্সবাজার এয়ার টিকিট (ওয়ান ওয়ে)', provider: 'US-Bangla / Novoair', priceBdt: 4650, duration: '55 min', durationBn: '৫৫ মি.', rating: 4.8 },
			{ id: 'tr4', title: 'Sajek Valley Weekend Group Tour', titleBn: 'সাজেক ভ্যালি উইকেন্ড গ্রুপ ট্যুর', provider: 'Kazi Holidays', priceBdt: 4999, duration: '2N / 3D', durationBn: '২ রাত ৩ দিন', rating: 4.8 }
		]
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
		offers: [
			{ id: 'tp1', title: 'Dhaka → Chattogram (Hyundai Business Class Bus)', titleBn: 'ঢাকা ➔ চট্টগ্রাম (হুন্দাই বিজনেস ক্লাস বাস)', provider: 'Green Line / Shohagh', priceBdt: 1600, duration: '5 hrs', durationBn: '৫ ঘণ্টা', rating: 4.9, badge: 'Confirmed Seat', badgeBn: 'নিশ্চিত সিট' },
			{ id: 'tp2', title: 'Dhaka → Sylhet (AC Scania)', titleBn: 'ঢাকা ➔ সিলেট (এসি স্ক্যানিয়া)', provider: 'Hanif / Ena Enterprise', priceBdt: 1200, duration: '5.5 hrs', durationBn: '৫.৫ ঘণ্টা', rating: 4.8 },
			{ id: 'tp3', title: 'MRT Rapid Pass Balance Recharge', titleBn: 'MRT Rapid Pass ব্যালেন্স রিচার্জ', provider: 'Dhaka Metro Rail', priceBdt: 500, duration: 'Instant', durationBn: 'ইনস্ট্যান্ট', rating: 4.9 },
			{ id: 'tp4', title: 'Campus E-Scooter 1-Hour Pass', titleBn: 'ক্যাম্পাস ই-স্কুটার ১ ঘণ্টার পাস', provider: 'Kazi EcoScoot', priceBdt: 120, duration: '60 min', durationBn: '৬০ মি.', rating: 4.7 }
		]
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
		offers: [
			{ id: 'e1', title: 'Star Cineplex Premium Ticket + Popcorn', titleBn: 'স্টার সিনেপ্লেক্স প্রিমিয়াম টিকিট + পপকর্ন', provider: 'Star Cineplex (Bashundhara)', providerBn: 'Star Cineplex (বসুন্ধরা)', priceBdt: 650, duration: 'Today 7:30 PM', durationBn: 'আজ ৭:৩০ PM', rating: 4.9, badge: 'Hot Show', badgeBn: 'হট শো' },
			{ id: 'e2', title: 'Dhaka Rock Fest — VIP Zone Pass', titleBn: 'ঢাকা রক ফেস্ট — VIP জোন পাস', provider: 'ICCB Expo Arena', priceBdt: 1500, duration: 'Fri 6 PM', durationBn: 'শুক্রবার ৬ PM', rating: 4.9 },
			{ id: 'e3', title: 'Stand-Up Comedy Night', titleBn: 'স্ট্যান্ড-আপ কমেডি নাইট', provider: 'Banani Cultural Club', priceBdt: 500, duration: 'Sat 8 PM', durationBn: 'শনিবার ৮ PM', rating: 4.8 },
			{ id: 'e4', title: 'KAZI Food Carnival Family Pass', titleBn: 'কাজী ফুড কার্নিভাল ফ্যামিলি পাস', provider: 'Hatirjheel Amphitheatre', priceBdt: 400, duration: 'Weekend', durationBn: 'সপ্তাহান্ত', rating: 4.9 }
		]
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
		offers: [
			{ id: 'ch1', title: 'Nutritious Meal for a Street Child', titleBn: 'একজন পথশিশুর পুষ্টিকর এক বেলার খাবার', provider: 'Bidyanondo / Kazi FoodBank', priceBdt: 100, duration: 'Instant Impact', durationBn: 'তাৎক্ষণিক প্রভাব', rating: 5.0, badge: 'Most Donated', badgeBn: 'সবচেয়ে বেশি দান' },
			{ id: 'ch2', title: 'Weekly Food Pack for a Family', titleBn: 'একটি পরিবারের সাপ্তাহিক ফুড প্যাক', provider: 'As-Sunnah / Relief Partner', priceBdt: 1200, duration: '7 Days of Food', durationBn: '৭ দিনের খাবার', rating: 5.0 },
			{ id: 'ch3', title: 'Emergency Flood & Winter Relief Fund', titleBn: 'জরুরি বন্যা ও শীতবস্ত্র তহবিল', provider: 'Kazi Disaster Relief', priceBdt: 500, duration: 'Impact Certificate', durationBn: 'ইমপ্যাক্ট সার্টিফিকেট', rating: 5.0 },
			{ id: 'ch4', title: 'Tree Plantation — Plant 10 Fruit Trees', titleBn: 'বৃক্ষরোপণ — ১০টি ফলদ গাছ লাগান', provider: 'Green Bangladesh', priceBdt: 350, duration: 'Geo-Tagged', durationBn: 'জিও-ট্যাগড', rating: 4.9 }
		]
	}
};
