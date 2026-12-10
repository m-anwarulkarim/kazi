export interface AdminCountryRow {
	id: string;
	code: string;
	name: string;
	currency_code: string;
	currency_symbol: string;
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
	config?: Record<string, unknown>;
	created_at: string;
	updated_at: string;
}

export interface CustomFieldEntry {
	key: string;
	value: string;
}
