import { z } from 'zod';
import { i18n } from '$lib/i18n/index.svelte.js';

/** What the schema needs to know about the page's live state (country, taken phone/email, "other" business type). */
export interface RegisterContext {
	isOtherType: boolean;
	countryCode: string;
	phoneExample: string;
	/** returns the international form of the number, or null when it is not a valid number for the country */
	normalizePhone: (raw: string) => string | null;
	phoneTaken: boolean;
	emailTaken: boolean;
}

/** Field ids in page order: the first invalid one gets the focus. */
export const REGISTER_FIELD_ORDER = ['businessName', 'customType', 'fullName', 'phone', 'email', 'pickupAddress', 'password', 'confirmPassword'] as const;

/** DOM ids of the inputs, so a failed submit can focus the right one. */
export const REGISTER_FIELD_IDS: Record<string, string> = {
	businessName: 'ms-business-name',
	customType: 'ms-custom-type',
	fullName: 'ms-your-name',
	phone: 'ms-phone',
	email: 'ms-email',
	pickupAddress: 'ms-pickup-address',
	password: 'ms-password',
	confirmPassword: 'ms-confirm-password'
};

/** The merchant sign-up form. Build it when submitting (it reads the live state). */
export function registerSchema(ctx: RegisterContext) {
	return z
		.object({
			businessName: z.string().trim().min(2, 'Please enter your business name.'),
			customType: z.string().trim(),
			fullName: z.string().trim().min(2, 'Please enter your full name.'),
			phone: z.string().trim(),
			email: z.string().trim().email('Please enter a valid email address.'),
			pickupAddress: z.string().trim().min(4, 'Please enter your exact store / pickup address.'),
			password: z.string().min(6, 'Password must be at least 6 characters.'),
			confirmPassword: z.string()
		})
		.superRefine((v, c) => {
			if (ctx.isOtherType && v.customType.length < 2) {
				c.addIssue({ code: 'custom', path: ['customType'], message: 'Please tell us your business type.' });
			}
			if (!ctx.normalizePhone(v.phone)) {
				c.addIssue({
					code: 'custom',
					path: ['phone'],
					message: `Please enter a valid ${ctx.countryCode} mobile number (e.g. ${ctx.phoneExample}).`
				});
			} else if (ctx.phoneTaken) {
				c.addIssue({ code: 'custom', path: ['phone'], message: 'This mobile number is already registered. Please sign in or use another number.' });
			}
			if (ctx.emailTaken && z.string().email().safeParse(v.email).success) {
				c.addIssue({ code: 'custom', path: ['email'], message: 'This email address is already registered. Please sign in or use another email.' });
			}
			if (v.password !== v.confirmPassword) {
				c.addIssue({ code: 'custom', path: ['confirmPassword'], message: 'Passwords do not match.' });
			}
		});
}
