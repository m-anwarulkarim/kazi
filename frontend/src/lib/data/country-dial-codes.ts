export interface CountryDialItem {
	code: string;
	name: string;
	dial: string;
	placeholder: string;
	hint: string;
}

export const WORLD_COUNTRY_DIALS: CountryDialItem[] = [
	{ code: 'BD', name: 'Bangladesh', dial: '+880', placeholder: '01712345678', hint: '11 digits (01XXXXXXXXX)' },
	{ code: 'GB', name: 'United Kingdom', dial: '+44', placeholder: '07123456789', hint: 'UK mobile (07XXXXXXXXX)' },
	{ code: 'US', name: 'United States', dial: '+1', placeholder: '2025550123', hint: '10-digit US number' },
	{ code: 'CA', name: 'Canada', dial: '+1', placeholder: '4165550123', hint: '10-digit CA number' },
	{ code: 'IN', name: 'India', dial: '+91', placeholder: '9876543210', hint: '10-digit mobile' },
	{ code: 'PK', name: 'Pakistan', dial: '+92', placeholder: '03001234567', hint: '10-11 digits' },
	{ code: 'AE', name: 'United Arab Emirates', dial: '+971', placeholder: '501234567', hint: '9-digit UAE mobile' },
	{ code: 'SA', name: 'Saudi Arabia', dial: '+966', placeholder: '501234567', hint: '9-digit KSA mobile' },
	{ code: 'QA', name: 'Qatar', dial: '+974', placeholder: '33123456', hint: '8-digit mobile' },
	{ code: 'KW', name: 'Kuwait', dial: '+965', placeholder: '50123456', hint: '8-digit mobile' },
	{ code: 'OM', name: 'Oman', dial: '+968', placeholder: '92123456', hint: '8-digit mobile' },
	{ code: 'BH', name: 'Bahrain', dial: '+973', placeholder: '36123456', hint: '8-digit mobile' },
	{ code: 'MY', name: 'Malaysia', dial: '+60', placeholder: '0123456789', hint: '9-11 digits' },
	{ code: 'SG', name: 'Singapore', dial: '+65', placeholder: '81234567', hint: '8-digit mobile' },
	{ code: 'AU', name: 'Australia', dial: '+61', placeholder: '0412345678', hint: '9-10 digits' },
	{ code: 'NZ', name: 'New Zealand', dial: '+64', placeholder: '0211234567', hint: '8-10 digits' },
	{ code: 'DE', name: 'Germany', dial: '+49', placeholder: '01512345678', hint: '10-12 digits' },
	{ code: 'FR', name: 'France', dial: '+33', placeholder: '0612345678', hint: '9-10 digits' },
	{ code: 'IT', name: 'Italy', dial: '+39', placeholder: '3123456789', hint: '9-10 digits' },
	{ code: 'ES', name: 'Spain', dial: '+34', placeholder: '612345678', hint: '9-digit mobile' },
	{ code: 'NL', name: 'Netherlands', dial: '+31', placeholder: '0612345678', hint: '9-10 digits' },
	{ code: 'PT', name: 'Portugal', dial: '+351', placeholder: '912345678', hint: '9-digit mobile' },
	{ code: 'SE', name: 'Sweden', dial: '+46', placeholder: '0701234567', hint: '9-10 digits' },
	{ code: 'NO', name: 'Norway', dial: '+47', placeholder: '41234567', hint: '8-digit mobile' },
	{ code: 'DK', name: 'Denmark', dial: '+45', placeholder: '20123456', hint: '8-digit mobile' },
	{ code: 'CH', name: 'Switzerland', dial: '+41', placeholder: '0791234567', hint: '9-10 digits' },
	{ code: 'IE', name: 'Ireland', dial: '+353', placeholder: '0851234567', hint: '9-10 digits' },
	{ code: 'TR', name: 'Turkey', dial: '+90', placeholder: '5321234567', hint: '10-digit mobile' },
	{ code: 'EG', name: 'Egypt', dial: '+20', placeholder: '01012345678', hint: '10-11 digits' },
	{ code: 'NG', name: 'Nigeria', dial: '+234', placeholder: '08012345678', hint: '10-11 digits' },
	{ code: 'ZA', name: 'South Africa', dial: '+27', placeholder: '0821234567', hint: '9-10 digits' },
	{ code: 'KE', name: 'Kenya', dial: '+254', placeholder: '0712345678', hint: '9-10 digits' },
	{ code: 'JP', name: 'Japan', dial: '+81', placeholder: '09012345678', hint: '10-11 digits' },
	{ code: 'KR', name: 'South Korea', dial: '+82', placeholder: '01012345678', hint: '10-11 digits' },
	{ code: 'CN', name: 'China', dial: '+86', placeholder: '13800138000', hint: '11-digit mobile' },
	{ code: 'ID', name: 'Indonesia', dial: '+62', placeholder: '08123456789', hint: '9-12 digits' },
	{ code: 'TH', name: 'Thailand', dial: '+66', placeholder: '0812345678', hint: '9-10 digits' },
	{ code: 'VN', name: 'Vietnam', dial: '+84', placeholder: '0912345678', hint: '9-10 digits' },
	{ code: 'PH', name: 'Philippines', dial: '+63', placeholder: '09171234567', hint: '10-11 digits' },
	{ code: 'NP', name: 'Nepal', dial: '+977', placeholder: '9841234567', hint: '10-digit mobile' },
	{ code: 'LK', name: 'Sri Lanka', dial: '+94', placeholder: '0712345678', hint: '9-10 digits' },
	{ code: 'BR', name: 'Brazil', dial: '+55', placeholder: '11912345678', hint: '10-11 digits' },
	{ code: 'MX', name: 'Mexico', dial: '+52', placeholder: '5512345678', hint: '10-digit mobile' },
	{ code: 'AR', name: 'Argentina', dial: '+54', placeholder: '1112345678', hint: '10-digit mobile' }
];
