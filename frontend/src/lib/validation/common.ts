import { z } from 'zod';
import { i18n } from '$lib/i18n/index.svelte.js';

/** Picks the message for the current language. Call it when a schema is built (inside a function), not at module load. */
const m = (en: string, bn: string) => (i18n.isBangla ? bn : en);

export const requiredText = (label: { en: string; bn: string }, max = 200) =>
	z
		.string()
		.trim()
		.min(1, m(`${label.en} is required`, `${label.en} is required`))
		.max(max, m(`${label.en} is too long`, `${label.en} is too long`));

export const optionalText = (max = 500) => z.string().trim().max(max, m('Too long', 'Too long')).optional().or(z.literal(''));

/** International-friendly mobile number: 7-15 digits, optional leading +, spaces and dashes allowed. */
export const phoneField = (label = { en: 'Mobile number', bn: '' }) =>
	z
		.string()
		.trim()
		.min(1, m(`${label.en} is required`, `${label.en} is required`))
		.refine((v) => /^\+?[0-9\s-]{7,20}$/.test(v) && v.replace(/\D/g, '').length >= 7 && v.replace(/\D/g, '').length <= 15, {
			message: m(`Enter a valid ${label.en.toLowerCase()}`, `Enter a valid ${label.en.toLowerCase()}`)
		});

export const emailField = (required = true) => {
	const base = z.string().trim().email(m('Enter a valid email address', 'Enter a valid email address'));
	return required ? base : base.or(z.literal('')).optional();
};

/** A latitude / longitude pair that was really picked (not the 0,0 default). */
export const geoPoint = z
	.object({ lat: z.number().min(-90).max(90), lng: z.number().min(-180).max(180) })
	.refine((p) => !(p.lat === 0 && p.lng === 0), { message: 'Pick the exact point on the map' });
