import type { CountryConfig } from '$lib/stores/country.svelte';

export interface SupportHotline {
	tel: string;
	display: string;
	whatsapp: string;
}

export interface CountryPlaceholders {
	code: string;
	phone: string;
	phoneOrEmail: string;
	address: string;
	streetAddress: string;
	city: string;
	area: string;
	postcode: string;
	state: string;
	landmark: string;
	note: string;
	lat: string;
	lng: string;
	pickupExample: string;
	dropoffExample: string;
	shopExample: string;
	companyExample: string;
	vehicleExample: string;
	currencyCode: string;
	currencySymbol: string;
	budgetExample: string;
	codLabel: string;
	smsOrderExample: string;
	costCenterExample: string;
	supportHotline: SupportHotline;
}

type CountryPreset = Omit<CountryPlaceholders, 'code' | 'phoneOrEmail' | 'address' | 'note' | 'codLabel' | 'supportHotline'>;

const HOTLINES: Record<string, SupportHotline> = {
	BD: { tel: '+8809612345678', display: '+880 9612-345678', whatsapp: '8809612345678' },
	GB: { tel: '+442079934043', display: '+44 20 7993 4043', whatsapp: '442079934043' },
	US: { tel: '+18005550199', display: '+1 (800) 555-0199', whatsapp: '18005550199' },
	AE: { tel: '+9718005294', display: '+971 800 5294', whatsapp: '9718005294' },
	SA: { tel: '+9668001245294', display: '+966 800 124 5294', whatsapp: '9668001245294' },
	CA: { tel: '+18005550199', display: '+1 (800) 555-0199', whatsapp: '18005550199' },
	AU: { tel: '+611800555019', display: '+61 1800 555 019', whatsapp: '611800555019' },
	IN: { tel: '+9118001234567', display: '+91 1800 123 4567', whatsapp: '9118001234567' }
};
const FALLBACK_HOTLINE: SupportHotline = HOTLINES.GB;

const PRESETS: Record<string, CountryPreset> = {
	BD: {
		phone: '+880 1712-345678',
		streetAddress: 'e.g. House 45, Road 8, Dhanmondi, Dhaka',
		city: 'Dhaka',
		area: 'Dhanmondi, Dhaka',
		postcode: '1209',
		state: 'Dhaka',
		landmark: 'e.g. Near Central Mosque',
		lat: '23.810300',
		lng: '90.412500',
		pickupExample: 'Enter pickup location (e.g. Dhanmondi 27)',
		dropoffExample: 'Enter destination (e.g. Gulshan 1, Banani 11)',
		shopExample: 'e.g. Unimart / Local Pharmacy',
		companyExample: 'e.g. Apex Tech Ltd.',
		vehicleExample: 'Vehicle model / color / plate (e.g. White Sedan, Dhaka Metro-Ga 12-3456)',
		currencyCode: 'BDT',
		currencySymbol: '৳',
		budgetExample: 'e.g. ৳500',
		smsOrderExample: 'ORDER KACCHI 1 DHAKA',
		costCenterExample: 'CC-DHAKA-01'
	},
	GB: {
		phone: '+44 7700 900123',
		streetAddress: 'e.g. 221B Baker St, Marylebone, London',
		city: 'London',
		area: 'Central London',
		postcode: 'SW1A 1AA',
		state: 'Greater London',
		landmark: 'e.g. Near Baker Street Station',
		lat: '51.507400',
		lng: '-0.127800',
		pickupExample: "Enter pickup location (e.g. Oxford Circus, King's Cross)",
		dropoffExample: 'Enter destination (e.g. Canary Wharf, London Bridge)',
		shopExample: 'e.g. Tesco Express / Boots Pharmacy',
		companyExample: 'e.g. Thames Digital Ltd.',
		vehicleExample: 'Vehicle model / color / plate (e.g. Silver Hatchback, AB21 CDE)',
		currencyCode: 'GBP',
		currencySymbol: '£',
		budgetExample: 'e.g. £15',
		smsOrderExample: 'ORDER BURGER 1 LONDON',
		costCenterExample: 'CC-LON-01'
	},
	US: {
		phone: '+1 (202) 555-0123',
		streetAddress: 'e.g. 350 5th Ave, Midtown, New York',
		city: 'New York',
		area: 'Midtown, New York',
		postcode: '10001',
		state: 'NY',
		landmark: 'e.g. Near Penn Station',
		lat: '40.712800',
		lng: '-74.006000',
		pickupExample: 'Enter pickup location (e.g. Times Square, SoHo)',
		dropoffExample: 'Enter destination (e.g. JFK Airport, Brooklyn Bridge)',
		shopExample: 'e.g. Trader Joe’s / CVS Pharmacy',
		companyExample: 'e.g. Hudson Labs Inc.',
		vehicleExample: 'Vehicle model / color / plate (e.g. White Sedan, ABC-1234)',
		currencyCode: 'USD',
		currencySymbol: '$',
		budgetExample: 'e.g. $20',
		smsOrderExample: 'ORDER PIZZA 1 NYC',
		costCenterExample: 'CC-NYC-01'
	},
	AE: {
		phone: '+971 50 123 4567',
		streetAddress: 'e.g. Marina Plaza, Dubai Marina, Dubai',
		city: 'Dubai',
		area: 'Dubai Marina',
		postcode: '00000',
		state: 'Dubai',
		landmark: 'e.g. Near Dubai Mall',
		lat: '25.204800',
		lng: '55.270800',
		pickupExample: 'Enter pickup location (e.g. Downtown Dubai, Marina)',
		dropoffExample: 'Enter destination (e.g. DXB Airport, Business Bay)',
		shopExample: 'e.g. Carrefour / Life Pharmacy',
		companyExample: 'e.g. Crescent Ventures LLC',
		vehicleExample: 'Vehicle model / color / plate (e.g. White SUV, A 12345)',
		currencyCode: 'AED',
		currencySymbol: 'AED',
		budgetExample: 'e.g. AED 50',
		smsOrderExample: 'ORDER SHAWARMA 1 DUBAI',
		costCenterExample: 'CC-DXB-01'
	},
	SA: {
		phone: '+966 50 123 4567',
		streetAddress: 'e.g. Olaya St, Al Olaya, Riyadh',
		city: 'Riyadh',
		area: 'Al Olaya, Riyadh',
		postcode: '12211',
		state: 'Riyadh',
		landmark: 'e.g. Near Kingdom Centre',
		lat: '24.713600',
		lng: '46.675300',
		pickupExample: 'Enter pickup location (e.g. Al Olaya, Al Malaz)',
		dropoffExample: 'Enter destination (e.g. King Khalid Airport, Diplomatic Quarter)',
		shopExample: 'e.g. Danube / Nahdi Pharmacy',
		companyExample: 'e.g. Riyadh Digital Co.',
		vehicleExample: 'Vehicle model / color / plate (e.g. White Sedan, ABC 1234)',
		currencyCode: 'SAR',
		currencySymbol: 'SAR',
		budgetExample: 'e.g. SAR 50',
		smsOrderExample: 'ORDER KABSA 1 RIYADH',
		costCenterExample: 'CC-RUH-01'
	},
	CA: {
		phone: '+1 (416) 555-0199',
		streetAddress: 'e.g. 290 Bremner Blvd, Downtown, Toronto',
		city: 'Toronto',
		area: 'Downtown Toronto',
		postcode: 'M5V 3L9',
		state: 'ON',
		landmark: 'e.g. Near Union Station',
		lat: '43.653200',
		lng: '-79.383200',
		pickupExample: 'Enter pickup location (e.g. Union Station, Yorkville)',
		dropoffExample: 'Enter destination (e.g. Pearson Airport, Harbourfront)',
		shopExample: 'e.g. Loblaws / Shoppers Drug Mart',
		companyExample: 'e.g. Maple Tech Inc.',
		vehicleExample: 'Vehicle model / color / plate (e.g. Grey SUV, ABCD 123)',
		currencyCode: 'CAD',
		currencySymbol: 'CA$',
		budgetExample: 'e.g. CA$25',
		smsOrderExample: 'ORDER BURGER 1 TORONTO',
		costCenterExample: 'CC-TOR-01'
	},
	AU: {
		phone: '+61 412 345 678',
		streetAddress: 'e.g. 200 George St, Sydney NSW',
		city: 'Sydney',
		area: 'Sydney CBD',
		postcode: '2000',
		state: 'NSW',
		landmark: 'e.g. Near Circular Quay',
		lat: '-33.868800',
		lng: '151.209300',
		pickupExample: 'Enter pickup location (e.g. Circular Quay, Surry Hills)',
		dropoffExample: 'Enter destination (e.g. Sydney Airport, Bondi Beach)',
		shopExample: 'e.g. Woolworths / Chemist Warehouse',
		companyExample: 'e.g. Harbour Tech Pty Ltd.',
		vehicleExample: 'Vehicle model / color / plate (e.g. White Hatch, ABC 12D)',
		currencyCode: 'AUD',
		currencySymbol: 'A$',
		budgetExample: 'e.g. A$25',
		smsOrderExample: 'ORDER BURGER 1 SYDNEY',
		costCenterExample: 'CC-SYD-01'
	},
	IN: {
		phone: '+91 98765 43210',
		streetAddress: 'e.g. 12 MG Road, Indiranagar, Bengaluru',
		city: 'Bengaluru',
		area: 'Indiranagar, Bengaluru',
		postcode: '560038',
		state: 'Karnataka',
		landmark: 'e.g. Near Indiranagar Metro',
		lat: '12.971600',
		lng: '77.594600',
		pickupExample: 'Enter pickup location (e.g. Indiranagar, Koramangala)',
		dropoffExample: 'Enter destination (e.g. MG Road, Kempegowda Airport)',
		shopExample: 'e.g. Reliance Fresh / Apollo Pharmacy',
		companyExample: 'e.g. Deccan Systems Pvt. Ltd.',
		vehicleExample: 'Vehicle model / color / plate (e.g. White Sedan, KA 01 AB 1234)',
		currencyCode: 'INR',
		currencySymbol: '₹',
		budgetExample: 'e.g. ₹300',
		smsOrderExample: 'ORDER BIRYANI 1 BLR',
		costCenterExample: 'CC-BLR-01'
	}
};

const NEUTRAL_FALLBACK: CountryPreset = {
	phone: '+44 7700 900123',
	streetAddress: 'e.g. 123 High Street, City Centre',
	city: 'City',
	area: 'City Centre',
	postcode: '10001',
	state: 'Region',
	landmark: 'e.g. Near Central Station',
	lat: '51.507400',
	lng: '-0.127800',
	pickupExample: 'Enter pickup location',
	dropoffExample: 'Enter destination',
	shopExample: 'e.g. Local Supermarket / Pharmacy',
	companyExample: 'e.g. Acme Corp Ltd.',
	vehicleExample: 'Vehicle model / color / plate (e.g. White Sedan, ABC-123)',
	currencyCode: 'GBP',
	currencySymbol: '£',
	budgetExample: 'e.g. 20',
	smsOrderExample: 'ORDER MEAL 1',
	costCenterExample: 'CC-HQ-01'
};

export function getCountryPlaceholders(
	code?: string,
	cfg?: Partial<CountryConfig> | null
): CountryPlaceholders {
	const iso = (code || cfg?.code || '').trim().toUpperCase();
	const base = PRESETS[iso] ?? NEUTRAL_FALLBACK;

	const phoneCode = (cfg?.phone_code || cfg?.config?.phone_prefix || '').trim();
	const cfgPhoneExample = (cfg?.config?.phone_example || '').trim();
	let phone = base.phone;
	if (cfgPhoneExample) {
		phone =
			cfgPhoneExample.startsWith('+') || !phoneCode
				? cfgPhoneExample
				: `${phoneCode} ${cfgPhoneExample.replace(/^0/, '')}`;
	} else if (phoneCode && !PRESETS[iso]) {
		phone = `${phoneCode} 7000 000000`;
	}

	const currencyCode = (cfg?.currency_code || cfg?.currency || base.currencyCode).trim();
	const currencySymbol = (cfg?.currency_symbol || base.currencySymbol).trim();
	const lat =
		typeof cfg?.default_lat === 'number' && Number.isFinite(cfg.default_lat) && cfg.default_lat !== 0
			? cfg.default_lat.toFixed(6)
			: base.lat;
	const lng =
		typeof cfg?.default_lng === 'number' && Number.isFinite(cfg.default_lng) && cfg.default_lng !== 0
			? cfg.default_lng.toFixed(6)
			: base.lng;

	const budgetExample = PRESETS[iso]
		? base.budgetExample
		: `e.g. ${currencySymbol}20`;

	return {
		...base,
		code: iso || 'INTL',
		phone,
		phoneOrEmail: `${phone} / you@example.com`,
		address: base.streetAddress,
		note: 'Preferred color, size, or delivery note',
		lat,
		lng,
		currencyCode,
		currencySymbol,
		budgetExample,
		codLabel: `COD Collection (${currencySymbol})`,
		supportHotline: HOTLINES[iso] ?? FALLBACK_HOTLINE
	};
}
