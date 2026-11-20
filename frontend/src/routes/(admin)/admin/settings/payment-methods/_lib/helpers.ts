import { ApiError } from '$lib/api';
import { i18n, t } from '$lib/i18n/index.svelte.js';
import { DEFAULT_INSTRUCTIONS, PROVIDER_OPTIONS, REQUIRED_CREDENTIALS, WALLET_PROVIDER } from './constants';
import {
	PAYMENT_TYPE_API,
	SECRET_FIELDS,
	type ChecklistItem,
	type Draft,
	type GatewayId,
	type Mode,
	type PaymentMethodItem,
	type SecretField
} from './types';

export function emptySecrets(): Record<SecretField, string> {
	return { store_pass: '', app_key: '', app_secret: '', password: '', private_key: '' };
}

export function emptyDraft(): Draft {
	return {
		provider: 'Bkash',
		payment_type: 'Payment (Manual)',
		account_number: '',
		instruction: '',
		enabled: true,
		is_default: false,
		mode: 'sandbox',
		store_id: '',
		username: '',
		merchant_id: '',
		public_key: '',
		base_url: '',
		min_amount: 0,
		max_amount: 0,
		fee_pct: 0,
		sort_order: 0,
		secrets: emptySecrets()
	};
}

export function gatewayForProvider(provider: string): GatewayId | null {
	if (provider === WALLET_PROVIDER) return 'wallet';
	return (PROVIDER_OPTIONS.find((p) => p.name === provider)?.gateway as GatewayId | null | undefined) ?? null;
}

export function isApiType(paymentType: string): boolean {
	return paymentType === PAYMENT_TYPE_API;
}

export function providerLabel(provider: string): string {
	if (provider === WALLET_PROVIDER) return i18n.isBangla ? 'KAZI ওয়ালেট' : provider;
	const opt = PROVIDER_OPTIONS.find((p) => p.name === provider);
	if (!opt) return provider;
	return i18n.isBangla ? opt.bnName : opt.name;
}

export const toPaisa = (taka: number) => Math.round((Number(taka) || 0) * 100);
export const toTaka = (paisa: unknown) => (Number(paisa) || 0) / 100;

// Never keep a secret value, even if an old server still sends one.
export function normalizeItem(raw: Record<string, any>): PaymentMethodItem {
	const item: PaymentMethodItem = { ...raw } as PaymentMethodItem;
	for (const f of SECRET_FIELDS) {
		if (typeof raw[f] === 'string' && raw[f] !== '' && raw[`${f}_set`] === undefined) {
			item[`${f}_set`] = true;
			item[`${f}_last4`] = '';
		}
		delete item[f];
	}
	const enabled = raw.enabled ?? raw.is_active ?? true;
	item.enabled = enabled !== false;
	item.is_active = item.enabled;
	item.mode = raw.mode === 'live' || raw.mode === 'sandbox' ? raw.mode : raw.sandbox === false ? 'live' : 'sandbox';
	item.is_default = raw.is_default === true;
	item.payment_type = raw.payment_type || 'Payment (Manual)';
	return item;
}

export function draftFromItem(item: PaymentMethodItem): Draft {
	return {
		provider: item.provider,
		payment_type: item.payment_type || 'Payment (Manual)',
		account_number: item.account_number || '',
		instruction: item.instruction ?? defaultInstruction(item.provider),
		enabled: item.enabled !== false,
		is_default: item.is_default === true,
		mode: item.mode,
		store_id: item.store_id || '',
		username: item.username || '',
		merchant_id: item.merchant_id || '',
		public_key: item.public_key || '',
		base_url: item.base_url || '',
		min_amount: toTaka(item.min_amount),
		max_amount: toTaka(item.max_amount),
		fee_pct: Number(item.fee_pct) || 0,
		sort_order: Number(item.sort_order) || 0,
		secrets: emptySecrets()
	};
}

export function defaultInstruction(provider: string): string {
	return DEFAULT_INSTRUCTIONS[provider] || '';
}

const PLAIN_FIELDS = [
	'payment_type',
	'account_number',
	'instruction',
	'is_default',
	'store_id',
	'username',
	'merchant_id',
	'public_key',
	'base_url',
	'mode',
	'sort_order',
	'fee_pct'
] as const;

// Only what changed. Secrets are included only when the admin typed a new value.
export function diffToBody(base: Draft, cur: Draft): Record<string, unknown> {
	const body: Record<string, unknown> = {};
	for (const k of PLAIN_FIELDS) {
		const a = base[k];
		const b = cur[k];
		if (k === 'fee_pct' || k === 'sort_order') {
			if ((Number(a) || 0) !== (Number(b) || 0)) body[k] = Number(b) || 0;
		} else if (a !== b) {
			body[k] = b;
		}
	}
	if (base.enabled !== cur.enabled) body.enabled = cur.enabled;
	if (toPaisa(base.min_amount) !== toPaisa(cur.min_amount)) body.min_amount = toPaisa(cur.min_amount);
	if (toPaisa(base.max_amount) !== toPaisa(cur.max_amount)) body.max_amount = toPaisa(cur.max_amount);
	for (const f of SECRET_FIELDS) {
		const v = cur.secrets[f].trim();
		if (v) body[f] = v;
	}
	return body;
}

export const isDirty = (base: Draft, cur: Draft) => Object.keys(diffToBody(base, cur)).length > 0;

export function hasCredentialChanges(base: Draft, cur: Draft): boolean {
	const body = diffToBody(base, cur);
	return ['store_id', 'username', 'merchant_id', 'public_key', 'base_url', ...SECRET_FIELDS].some((k) => k in body);
}

// Request body for the legacy "save the whole list" endpoint: no secret values ever.
export function serializeItem(item: PaymentMethodItem): Record<string, unknown> {
	const out: Record<string, unknown> = {};
	for (const [k, v] of Object.entries(item)) {
		if (k === 'virtual' || k.endsWith('_set') || k.endsWith('_last4')) continue;
		out[k] = v;
	}
	return out;
}

export function itemFromDraft(id: string, d: Draft, secrets = true): Record<string, unknown> {
	const out: Record<string, unknown> = {
		id,
		provider: d.provider,
		payment_type: d.payment_type,
		account_number: d.account_number,
		instruction: d.instruction,
		is_default: d.is_default,
		is_active: d.enabled,
		enabled: d.enabled,
		mode: d.mode,
		sandbox: d.mode !== 'live',
		store_id: d.store_id,
		username: d.username,
		merchant_id: d.merchant_id,
		public_key: d.public_key,
		base_url: d.base_url,
		min_amount: toPaisa(d.min_amount),
		max_amount: toPaisa(d.max_amount),
		fee_pct: d.fee_pct,
		sort_order: d.sort_order
	};
	if (secrets) {
		for (const f of SECRET_FIELDS) if (d.secrets[f].trim()) out[f] = d.secrets[f].trim();
	}
	return out;
}

export function credentialStatus(item: PaymentMethodItem | null, gateway: GatewayId | null) {
	if (!item || !gateway) return { ok: false, missing: [] as string[] };
	const req = REQUIRED_CREDENTIALS[gateway];
	if (!req) return { ok: true, missing: [] as string[] };
	const missing = [
		...req.plain.filter((f) => !String(item[f] ?? '').trim()),
		...req.secret.filter((f) => item[`${f}_set`] !== true)
	];
	return { ok: missing.length === 0, missing };
}

export function buildChecklist(
	item: PaymentMethodItem | null,
	gateway: GatewayId | null,
	testOk: boolean,
	webhookOk: boolean
): ChecklistItem[] {
	return [
		{ key: 'credentials', ok: credentialStatus(item, gateway).ok },
		{ key: 'test', ok: testOk },
		{ key: 'webhook', ok: webhookOk }
	];
}

// Server messages are "বাংলা | English"; show the half for the active language.
export function pickLocale(msg: string): string {
	if (!msg.includes('|')) return msg;
	const [bn, en] = msg.split('|').map((s) => s.trim());
	return i18n.isBangla ? bn || en : en || bn;
}

export function errorMessage(e: unknown, fallbackKey = 'pm_err_generic'): string {
	if (e instanceof ApiError) {
		if (e.status === 404 || e.status === 405) return t('pm_err_unavailable');
		if (e.status === 403) return t('pm_err_forbidden');
		if (e.message && !/^Request failed/.test(e.message)) return pickLocale(e.message);
	}
	return t(fallbackKey);
}

export function formatWhen(iso?: string | null): string {
	if (!iso) return t('pm_never');
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return iso;
	return d.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-GB', { dateStyle: 'medium', timeStyle: 'short' });
}

export function modeOf(item: { mode?: Mode } | null): Mode {
	return item?.mode === 'live' ? 'live' : 'sandbox';
}
