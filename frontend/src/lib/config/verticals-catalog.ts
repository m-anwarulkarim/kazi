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
		emoji: '',
		title: 'Home Services & Repair',
		titleBn: '',
		subtitle: 'AC servicing, electrician, plumber & home deep cleaning — verified technicians with warranty',
		subtitleBn: '',
		badge: '7-Day Service Warranty',
		badgeBn: '',
		accent: 'from-[#072B1F] via-[#0B3D2C] to-[#062218]',
		ctaLabel: 'Book Service',
		ctaLabelBn: '',
		categories: [
			{ key: 'ac_repair', en: 'AC Service & Repair', bn: '' },
			{ key: 'cleaning', en: 'Home Deep Cleaning', bn: '' },
			{ key: 'electrical', en: 'Electrical', bn: '' },
			{ key: 'plumbing', en: 'Plumbing', bn: '' }
		]
	},
	beauty: {
		slug: 'beauty',
		emoji: '',
		title: 'Beauty & Wellness at Home',
		titleBn: '',
		subtitle: "Experienced beauticians, spa therapists, and men's grooming experts right at your doorstep",
		subtitleBn: '',
		badge: '100% Hygienic Kit',
		badgeBn: '',
		accent: 'from-[#072B1F] via-[#0D4230] to-[#062218]',
		ctaLabel: 'Book Slot',
		ctaLabelBn: '',
		categories: [
			{ key: 'beauty', en: 'Facial & Salon', bn: '' },
			{ key: 'massage', en: 'Spa & Massage', bn: '' },
			{ key: 'grooming', en: "Men's Grooming", bn: '' },
			{ key: 'bridal', en: 'Bridal & Makeup', bn: '' }
		]
	},
	laundry: {
		slug: 'laundry',
		emoji: '',
		title: 'Laundry & Dry Cleaning Express',
		titleBn: '',
		subtitle: 'Doorstep pickup and fast delivery with hygienic fabric care & steam ironing',
		subtitleBn: '',
		badge: '24-Hour Express Care',
		badgeBn: '',
		accent: 'from-[#062A25] via-[#0B4138] to-[#05201B]',
		ctaLabel: 'Schedule Pickup',
		ctaLabelBn: '',
		categories: [
			{ key: 'laundry', en: 'Wash & Fold', bn: '' },
			{ key: 'dry_clean', en: 'Dry Cleaning', bn: '' },
			{ key: 'steam_iron', en: 'Steam Ironing', bn: '' },
			{ key: 'shoe_care', en: 'Shoe & Bag Spa', bn: '' }
		]
	},
	telehealth: {
		slug: 'telehealth',
		emoji: '',
		title: 'Telehealth Doctors & Home Lab Tests',
		titleBn: '',
		subtitle: 'Live video consultations with verified doctors, digital e-prescriptions & doorstep diagnostics',
		subtitleBn: '',
		badge: 'BMDC Verified Doctors',
		badgeBn: '',
		accent: 'from-[#072C1E] via-[#0A452E] to-[#052116]',
		ctaLabel: 'Book Appointment',
		ctaLabelBn: '',
		categories: [
			{ key: 'general_physician', en: 'General Physician', bn: '' },
			{ key: 'pediatrics', en: 'Pediatrics & Child', bn: '' },
			{ key: 'dermatology', en: 'Skin & Hair', bn: '' },
			{ key: 'lab_test', en: 'Home Lab Test', bn: '' }
		]
	},
	travel: {
		slug: 'travel',
		emoji: '',
		title: 'Travel, Hotels & Flight Booking',
		titleBn: '',
		subtitle: 'Transparent bookings for resorts, boutique hotels, domestic flights & curated tour packages',
		subtitleBn: '',
		badge: 'Zero Hidden Charges',
		badgeBn: '',
		accent: 'from-[#092B1E] via-[#0F402C] to-[#062016]',
		ctaLabel: 'Book Trip',
		ctaLabelBn: '',
		categories: [
			{ key: 'hotel', en: 'Hotels & Resorts', bn: '' },
			{ key: 'flight', en: 'Flights', bn: '' },
			{ key: 'tour_package', en: 'Tour Packages', bn: '' }
		]
	},
	transport: {
		slug: 'transport',
		emoji: '',
		title: 'Public Transport & Intercity Tickets',
		titleBn: '',
		subtitle: 'Choose your exact seat on intercity buses, rail, metro passes & eco-mobility',
		subtitleBn: '',
		badge: 'Live Seat Selection & E-Ticket',
		badgeBn: '',
		accent: 'from-[#07281F] via-[#0C3E2F] to-[#051F17]',
		ctaLabel: 'Select Seat & Book',
		ctaLabelBn: '',
		supportsSeatMap: true,
		categories: [
			{ key: 'bus', en: 'AC / Non-AC Bus', bn: '' },
			{ key: 'train', en: 'Train / Rail', bn: '' },
			{ key: 'metro', en: 'Metro Pass', bn: '' },
			{ key: 'ferry', en: 'Launch / Ferry', bn: '' }
		]
	},
	events: {
		slug: 'events',
		emoji: '',
		title: 'Movies, Concerts & Event Tickets',
		titleBn: '',
		subtitle: 'Interactive seat picker & instant encrypted QR passes for cinema, concerts & live shows',
		subtitleBn: '',
		badge: 'Interactive Seat Map + QR Pass',
		badgeBn: '',
		accent: 'from-[#072B20] via-[#0E4332] to-[#051E16]',
		ctaLabel: 'Pick Seats & Book',
		ctaLabelBn: '',
		supportsSeatMap: true,
		categories: [
			{ key: 'movie', en: 'Movies & Cinema', bn: '' },
			{ key: 'concert', en: 'Concerts & Music', bn: '' },
			{ key: 'sports', en: 'Sports', bn: '' },
			{ key: 'conference', en: 'Tech & Expo', bn: '' }
		]
	},
	charity: {
		slug: 'charity',
		emoji: '',
		title: 'KAZI Charity & Food Bank',
		titleBn: '',
		subtitle: '100% transparent Zakat, Sadaqah, food bank meals & disaster relief with instant receipts',
		subtitleBn: '',
		badge: '100% Verified Impact Transparency',
		badgeBn: '',
		accent: 'from-emerald-700 via-teal-700 to-green-800',
		ctaLabel: 'Donate Now',
		ctaLabelBn: '',
		categories: [
			{ key: 'voluntary', en: 'Food Bank & Meals', bn: '' },
			{ key: 'fixed', en: 'Zakat & Sadaqah', bn: '' },
			{ key: 'roundup', en: 'Disaster Relief & Green', bn: '' }
		]
	}
};

export const VERTICAL_SLUGS = Object.keys(VERTICALS_CATALOG);
