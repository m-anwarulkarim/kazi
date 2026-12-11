export interface AdminCountryRow {
	id: string;
	code: string;
	name: string;
	currency_code: string;
	currency_symbol: string;
	currency_decimals?: 0 | 2;
	phone_code: string;
	distance_unit: 'km' | 'miles';
	tax_rules?: {
		vat_pct?: number;
		tax_inclusive?: boolean;
		label?: string;
		tax_label?: string;
		[key: string]: unknown;
	};
	default_lat?: number;
	default_lng?: number;
	default_locale: string;
	timezone: string;
	is_active: boolean;
	operating_status?: 'live' | 'soft_launch' | 'paused';
	config?: Record<string, unknown>;
	created_at: string;
	updated_at: string;
}

export interface CustomFieldEntry {
	key: string;
	value: string;
}
