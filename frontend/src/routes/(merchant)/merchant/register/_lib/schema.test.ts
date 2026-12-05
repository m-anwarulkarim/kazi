import { describe, expect, it, vi } from 'vitest';

vi.mock('$lib/i18n/index.svelte.js', () => ({ i18n: { isBangla: false } }));

import { parseForm } from '$lib/validation/zod-form';
import { registerSchema, type RegisterContext } from './schema';

const ctx = (over: Partial<RegisterContext> = {}): RegisterContext => ({
	isOtherType: false,
	countryCode: 'BD',
	phoneExample: '01712345678',
	normalizePhone: (raw) => (/^01[3-9]\d{8}$/.test(raw) ? `+880${raw.slice(1)}` : null),
	phoneTaken: false,
	emailTaken: false,
	...over
});

const good = {
	businessName: 'Green Valley',
	customType: '',
	fullName: 'Rafi Ahmed',
	phone: '01712345678',
	email: 'rafi@example.com',
	pickupAddress: 'House 4, Road 2, Dhaka',
	password: 'secret1',
	confirmPassword: 'secret1'
};

describe('merchant register schema', () => {
	it('accepts a complete, valid form', () => {
		expect(parseForm(registerSchema(ctx()), good).ok).toBe(true);
	});
	it('reports one message per field, naming the field', () => {
		const r = parseForm(registerSchema(ctx()), { ...good, businessName: '', email: 'nope', password: '123', confirmPassword: '124' });
		expect(r.ok).toBe(false);
		expect(Object.keys(r.errors).sort()).toEqual(['businessName', 'confirmPassword', 'email', 'password']);
	});
	it('rejects a phone that is not valid for the country', () => {
		const r = parseForm(registerSchema(ctx()), { ...good, phone: '12345' });
		expect(r.errors.phone).toMatch(/valid BD mobile number/);
	});
	it('rejects a phone or email that is already taken', () => {
		const r = parseForm(registerSchema(ctx({ phoneTaken: true, emailTaken: true })), good);
		expect(r.errors.phone).toMatch(/already registered/);
		expect(r.errors.email).toMatch(/already registered/);
	});
	it('only asks for a custom type when "other" is chosen', () => {
		expect(parseForm(registerSchema(ctx()), good).ok).toBe(true);
		expect(parseForm(registerSchema(ctx({ isOtherType: true })), good).errors.customType).toBeTruthy();
		expect(parseForm(registerSchema(ctx({ isOtherType: true })), { ...good, customType: 'Florist' }).ok).toBe(true);
	});
});
