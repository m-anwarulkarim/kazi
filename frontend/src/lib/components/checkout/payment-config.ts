// Storefront view of the admin payment-methods settings (GET /settings/public → group "payment-methods").

export interface PaymentRule {
	min?: number; // paisa, 0/undefined = none
	max?: number; // paisa
	fee_pct?: number;
	sort?: number;
}

export interface PaymentConfig {
	// Online gateways only appear when the admin has put them LIVE (and they passed the go-live checks).
	live: Record<string, boolean>;
	rules: Record<string, PaymentRule>;
}

const GATEWAYS = ['cod', 'wallet', 'bkash', 'nagad', 'rocket', 'sslcommerz', 'card', 'stripe', 'apple_pay', 'google_pay', 'paypal'];

const num = (v: unknown): number | undefined => {
	const n = Number(v);
	return Number.isFinite(n) && n > 0 ? n : undefined;
};

export function emptyPaymentConfig(): PaymentConfig {
	return { live: {}, rules: {} };
}

// Accepts rules either nested (`methods.<gw>.{min_amount,...}`) or flat (`<gw>_min_amount`).
export function parsePaymentConfig(g: Record<string, any> | null | undefined): PaymentConfig {
	const cfg = emptyPaymentConfig();
	if (!g) return cfg;

	const live = g.online_gateways_live;
	if (live && typeof live === 'object') {
		for (const [k, v] of Object.entries(live)) cfg.live[k] = v === true;
	}

	for (const gw of GATEWAYS) {
		const nested = g.methods && typeof g.methods === 'object' ? g.methods[gw] : undefined;
		const pick = (field: string) => nested?.[field] ?? g[`${gw}_${field}`];
		const rule: PaymentRule = {
			min: num(pick('min_amount')),
			max: num(pick('max_amount')),
			fee_pct: num(pick('fee_pct')),
			sort: Number.isFinite(Number(pick('sort_order'))) && pick('sort_order') !== undefined ? Number(pick('sort_order')) : undefined
		};
		if (rule.min || rule.max || rule.fee_pct || rule.sort !== undefined) cfg.rules[gw] = rule;
	}
	return cfg;
}
