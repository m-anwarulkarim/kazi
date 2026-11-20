import { t } from '$lib/i18n/index.svelte.js';
import {
	fetchHealth,
	fetchHistory,
	fetchSettings,
	fetchWebhookInfo,
	patchGateway,
	putMethods,
	testGateway
} from './client';
import { BASE_URL_HINTS, DEFAULT_INSTRUCTIONS, PROVIDER_OPTIONS, WALLET_PROVIDER } from './constants';
import {
	buildChecklist,
	credentialStatus,
	defaultInstruction,
	diffToBody,
	draftFromItem,
	emptyDraft,
	errorMessage,
	gatewayForProvider,
	hasCredentialChanges,
	isApiType,
	isDirty,
	itemFromDraft,
	normalizeItem,
	serializeItem
} from './helpers';
import type {
	ChecklistItem,
	Draft,
	HealthEntry,
	HistoryEntry,
	Mode,
	PaymentMethodItem,
	TestResult,
	WebhookInfo
} from './types';

const FLAG_BY_PROVIDER: Record<string, string> = {
	'Cash On Delivery': 'cod_enabled',
	Bkash: 'bkash_enabled',
	Nagad: 'nagad_enabled',
	Rocket: 'rocket_enabled',
	'SSL Commerz': 'sslcommerz_enabled',
	[WALLET_PROVIDER]: 'wallet_enabled'
};

// Blank, unconfigured entries (no credentials) so every supported method can be configured.
function placeholderItems(): PaymentMethodItem[] {
	const mk = (id: string, provider: string, type: string): PaymentMethodItem =>
		normalizeItem({
			id,
			provider,
			payment_type: type,
			instruction: DEFAULT_INSTRUCTIONS[provider] ?? '',
			is_default: id === 'cod',
			virtual: true
		});
	return [
		mk('cod', 'Cash On Delivery', 'Payment (Manual)'),
		mk('bkash', 'Bkash', 'Payment (Manual)'),
		mk('nagad', 'Nagad', 'Payment (Manual)'),
		mk('rocket', 'Rocket', 'Payment (Manual)'),
		mk('sslcommerz', 'SSL Commerz', 'Automated Gateway (API)')
	];
}

export class PaymentSettings {
	methods = $state<PaymentMethodItem[]>([]);
	selectedId = $state('');
	loading = $state(true);
	loadError = $state('');
	saving = $state(false);

	base = $state<Draft>(emptyDraft());
	draft = $state<Draft>(emptyDraft());

	health = $state<Record<string, HealthEntry>>({});
	healthState = $state<'idle' | 'ok' | 'unavailable'>('idle');

	tests = $state<Record<string, TestResult>>({});
	testing = $state(false);

	webhook = $state<WebhookInfo | null>(null);
	webhookLoading = $state(false);
	webhookError = $state('');

	history = $state<HistoryEntry[]>([]);
	historyLoading = $state(false);
	historyError = $state('');

	get selected(): PaymentMethodItem | null {
		return this.methods.find((m) => m.id === this.selectedId) ?? null;
	}
	get isNew() {
		return this.selectedId === 'new';
	}
	get dirty() {
		return isDirty(this.base, this.draft);
	}
	get canSave() {
		return this.isNew || this.dirty;
	}
	get gateway() {
		return gatewayForProvider(this.draft.provider);
	}
	get isApi() {
		return isApiType(this.draft.payment_type);
	}
	get credentialsChanged() {
		return hasCredentialChanges(this.base, this.draft);
	}
	get test(): TestResult | null {
		return this.tests[this.selectedId] ?? null;
	}
	get checklist(): ChecklistItem[] {
		return buildChecklist(
			this.selected,
			this.gateway,
			this.test?.ok === true,
			this.webhook?.secret_configured === true
		);
	}
	get credsOk() {
		return credentialStatus(this.selected, this.gateway).ok;
	}

	async load(keepId?: string) {
		this.loading = true;
		this.loadError = '';
		try {
			const res = await fetchSettings();
			const data = res.data ?? {};
			let list: PaymentMethodItem[] =
				Array.isArray(data.methods) && data.methods.length > 0
					? data.methods.map((m: Record<string, any>) => normalizeItem(m))
					: placeholderItems();

			if (!list.some((m) => m.provider === WALLET_PROVIDER)) {
				list = [
					...list,
					normalizeItem({
						id: 'wallet',
						provider: WALLET_PROVIDER,
						payment_type: 'Payment (Manual)',
						is_default: false,
						virtual: data.wallet_enabled === undefined
					})
				];
			}
			for (const m of list) {
				const flag = FLAG_BY_PROVIDER[m.provider];
				if (flag && typeof data[flag] === 'boolean') {
					m.enabled = data[flag];
					m.is_active = data[flag];
				}
			}
			this.methods = list;

			const target =
				(keepId && list.find((m) => m.id === keepId)) ||
				list.find((m) => m.id === this.selectedId) ||
				list.find((m) => m.provider === 'Bkash') ||
				list[0];
			if (target) this.select(target.id);
			void this.loadHealth();
		} catch (e) {
			this.loadError = errorMessage(e, 'pm_load_failed');
		} finally {
			this.loading = false;
		}
	}

	select(id: string) {
		const item = this.methods.find((m) => m.id === id);
		if (!item) return;
		this.selectedId = id;
		this.draft = draftFromItem(item);
		this.base = draftFromItem(item);
		this.webhook = null;
		this.webhookError = '';
		if (this.isApi && this.gateway && !item.virtual) void this.loadWebhook();
	}

	startNew() {
		this.selectedId = 'new';
		const d = emptyDraft();
		d.provider = 'Nagad';
		d.instruction = defaultInstruction('Nagad');
		this.draft = d;
		this.base = $state.snapshot(d) as Draft;
		this.webhook = null;
	}

	resetDraft() {
		if (this.isNew) {
			this.startNew();
			return;
		}
		const item = this.selected;
		if (item) this.draft = draftFromItem(item);
	}

	setProvider(name: string) {
		const d = this.draft;
		d.provider = name;
		const meta = PROVIDER_OPTIONS.find((p) => p.name === name);
		if (meta) d.payment_type = meta.defaultType;
		if (!d.instruction || Object.values(DEFAULT_INSTRUCTIONS).includes(d.instruction)) {
			d.instruction = DEFAULT_INSTRUCTIONS[name] ?? '';
		}
		const gw = gatewayForProvider(name);
		const hint = gw ? BASE_URL_HINTS[gw] : undefined;
		if (hint && !d.base_url) d.base_url = hint[d.mode];
	}

	setMode(mode: Mode) {
		const d = this.draft;
		const gw = this.gateway;
		const hint = gw ? BASE_URL_HINTS[gw] : undefined;
		// Keep the base URL in step with the mode while it still holds the other mode's default.
		if (hint && (!d.base_url || d.base_url === hint[d.mode])) d.base_url = hint[mode];
		d.mode = mode;
	}

	wouldDisableLast(): boolean {
		if (this.draft.enabled) return false;
		return !this.methods.some((m) => m.id !== this.selectedId && m.enabled);
	}

	private listPayload(list: Record<string, unknown>[]) {
		const enabledOf = (provider: string) => {
			const m = list.find((x) => x.provider === provider);
			return m ? m.enabled !== false && m.is_active !== false : true;
		};
		const def = list.find((m) => m.is_default) ?? list[0];
		const payload: Record<string, unknown> = {
			methods: list,
			default_method: def ? String(def.provider).toLowerCase().replace(/\s+/g, '_') : 'cod'
		};
		for (const [provider, flag] of Object.entries(FLAG_BY_PROVIDER)) payload[flag] = enabledOf(provider);
		return payload;
	}

	private storedList(): Record<string, unknown>[] {
		return this.methods.filter((m) => !m.virtual).map(serializeItem);
	}

	// Returns the saved method's id. Throws a user-facing Error on failure.
	async save(): Promise<string> {
		const d = this.draft;
		if (this.wouldDisableLast()) throw new Error(t('pm_last_method'));
		this.saving = true;
		try {
			let id = this.selectedId;
			const gw = this.gateway;
			const item = this.selected;

			if (this.isNew) {
				id = `${d.provider.toLowerCase().replace(/\s+/g, '_')}_${Date.now()}`;
				let list = this.storedList();
				if (d.is_default) list = list.map((m) => ({ ...m, is_default: false }));
				list.push(itemFromDraft(id, d));
				await putMethods(this.listPayload(list));
			} else if (gw && item) {
				const body = diffToBody(this.base, d);
				body.method_id = item.id;
				await patchGateway(gw, body);
			} else if (item) {
				let list = this.storedList().map((m) => {
					if (m.id === item.id) return { ...m, ...itemFromDraft(item.id, d) };
					return d.is_default ? { ...m, is_default: false } : m;
				});
				if (!list.some((m) => m.id === item.id)) list = [...list, itemFromDraft(item.id, d)];
				await putMethods(this.listPayload(list));
			}
			await this.load(id);
			return id;
		} catch (e) {
			if (e instanceof Error && e.message === t('pm_last_method')) throw e;
			throw new Error(errorMessage(e, 'pm_save_failed'));
		} finally {
			this.saving = false;
		}
	}

	async remove(id: string) {
		const item = this.methods.find((m) => m.id === id);
		if (!item) return;
		this.saving = true;
		try {
			const list = this.storedList().filter((m) => m.id !== id);
			await putMethods(this.listPayload(list));
			await this.load();
		} catch (e) {
			throw new Error(errorMessage(e, 'pm_save_failed'));
		} finally {
			this.saving = false;
		}
	}

	async runTest() {
		const gw = this.gateway;
		if (!gw || this.isNew) return;
		const id = this.selectedId;
		this.testing = true;
		try {
			const res = await testGateway(gw);
			this.tests[id] = res.data ?? { ok: false, message: t('pm_test_fail') };
		} catch (e) {
			this.tests[id] = { ok: false, message: errorMessage(e, 'pm_test_fail') };
		} finally {
			this.testing = false;
		}
	}

	async loadWebhook() {
		const gw = this.gateway;
		if (!gw) return;
		this.webhookLoading = true;
		this.webhookError = '';
		try {
			const res = await fetchWebhookInfo(gw);
			this.webhook = res.data ?? null;
		} catch (e) {
			this.webhook = null;
			this.webhookError = errorMessage(e, 'pm_webhook_unavailable');
		} finally {
			this.webhookLoading = false;
		}
	}

	async loadHealth() {
		try {
			this.health = await fetchHealth();
			this.healthState = 'ok';
		} catch {
			this.health = {};
			this.healthState = 'unavailable';
		}
	}

	async loadHistory() {
		this.historyLoading = true;
		this.historyError = '';
		try {
			const res = await fetchHistory(50);
			this.history = Array.isArray(res.data) ? res.data : [];
		} catch (e) {
			this.history = [];
			this.historyError = errorMessage(e, 'pm_history_unavailable');
		} finally {
			this.historyLoading = false;
		}
	}
}
