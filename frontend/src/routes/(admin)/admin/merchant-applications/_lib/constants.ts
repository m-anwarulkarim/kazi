/**
 * Shared TypeScript interfaces, form factories, and dropdown constants for the
 * Admin Merchant Applications review queue (/admin/merchant-applications).
 */

/** Merchant onboarding application record returned by GET /admin/merchant-applications. */
export interface MerchantApp {
	id: string;
	merchant_id?: string;
	user_id: string;
	applicant_name?: string;
	applicant_phone?: string;
	applicant_email?: string;
	business_name: string;
	business_type: string;
	store_phone?: string;
	full_address?: string;
	landmark?: string;
	country_code?: string;
	postal_code?: string;
	state_code?: string;
	logo_url?: string;
	store_photo_url?: string;
	latitude?: number;
	longitude?: number;
	country?: string;
	trade_license?: string;
	tin_number?: string;
	nid_number?: string;
	bank_name?: string;
	bank_account?: string;
	bank_routing?: string;
	mfs_provider?: string;
	mfs_number?: string;
	documents?: string | Record<string, string>;
	metadata?: string | Record<string, unknown>;
	status: string;
	reviewer_name?: string;
	rejection_reason?: string;
	correction_note?: string;
	last_edited_at?: string;
	reviewed_at?: string;
	created_at: string;
}

/** Audit trail entry recording admin or applicant changes to an onboarding application. */
export interface AuditLogItem {
	id: string;
	actor_name?: string;
	actor_role: string;
	action: string;
	changed_fields?: Record<string, { old?: unknown; new?: unknown }>;
	reason?: string;
	created_at: string;
}

/** Creates a blank admin inline-edit form state for a merchant application. */
export const emptyEditForm = () => ({
	applicant_name: '',
	applicant_phone: '',
	applicant_email: '',
	business_name: '',
	business_type: 'restaurant',
	country_code: 'BD',
	store_phone: '',
	full_address: '',
	landmark: '',
	postal_code: '',
	state_code: '',
	latitude: '',
	longitude: '',
	logo_url: '',
	store_photo_url: '',
	trade_license: '',
	tin_number: '',
	nid_number: '',
	bank_name: '',
	bank_account: '',
	bank_routing: '',
	mfs_provider: '',
	mfs_number: '',
	correction_note: ''
});

/** Supported operating countries for merchant onboarding review. */
export const COUNTRY_OPTIONS = [
	{ value: 'BD', label: 'Bangladesh (BD)' },
	{ value: 'GB', label: 'United Kingdom (GB)' },
	{ value: 'US', label: 'United States (US)' }
];

/** Supported Mobile Financial Service (MFS) payout providers. */
export const MFS_OPTIONS = [
	{ value: '', label: '—' },
	{ value: 'bkash', label: 'bKash' },
	{ value: 'nagad', label: 'Nagad' },
	{ value: 'rocket', label: 'Rocket' }
];
