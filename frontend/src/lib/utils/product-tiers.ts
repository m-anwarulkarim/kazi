export type ProductDiscountMode = 'none' | 'single' | 'tiered_quantity' | 'tiered_amount';
export type ProductTierRewardType = 'unit_price' | 'flat_off' | 'percent_off';

/**
 * Canonical wire shape matching backend `models.ProductDiscountTier`.
 * - `min_value`: integer qty (>= 1) for `tiered_quantity`, or minor units for `tiered_amount`.
 * - `reward_value`: minor units for `unit_price` / `flat_off`, or percentage (0..95) for `percent_off`.
 */
export interface ProductDiscountTier {
	min_value: number;
	reward_type: ProductTierRewardType;
	reward_value: number;
	label?: string;
}

/** UI editing row in MAJOR currency units (for `unit_price`, `flat_off`, and `tiered_amount.min_value`). */
export interface ProductDiscountTierMajor {
	min_value: number;
	reward_type: ProductTierRewardType;
	reward_value: number;
	label?: string;
}

export interface EvaluatedTierDiscount {
	baseLineMinor: number;
	effectiveLineMinor: number;
	discountMinor: number;
	effectiveUnitMinor: number;
	appliedTier: ProductDiscountTier | null;
	nextTier: ProductDiscountTier | null;
	/** How many more units (tiered_quantity) or minor currency units (tiered_amount) are needed to unlock nextTier. */
	deltaToNext: number;
}

export function normalizeDiscountTiers(
	mode: string | undefined | null,
	raw: unknown
): { mode: ProductDiscountMode; tiers: ProductDiscountTier[] } {
	const m = String(mode || 'none').toLowerCase().trim() as ProductDiscountMode;
	if (m !== 'tiered_quantity' && m !== 'tiered_amount') {
		return { mode: m === 'single' ? 'single' : 'none', tiers: [] };
	}
	let arr: any[] = [];
	if (Array.isArray(raw)) {
		arr = raw;
	} else if (typeof raw === 'string' && raw.trim().startsWith('[')) {
		try {
			const parsed = JSON.parse(raw);
			if (Array.isArray(parsed)) arr = parsed;
		} catch {
			arr = [];
		}
	}
	const cleaned: ProductDiscountTier[] = [];
	for (const item of arr) {
		const minVal = Math.round(Number(item?.min_value) || 0);
		const rt = String(item?.reward_type || '').toLowerCase().trim() as ProductTierRewardType;
		let rv = Number(item?.reward_value) || 0;
		if (minVal <= 0 || !['unit_price', 'flat_off', 'percent_off'].includes(rt)) continue;
		if (!Number.isFinite(rv) || rv <= 0) continue;
		if (rt === 'percent_off' && rv > 95) rv = 95;
		cleaned.push({
			min_value: minVal,
			reward_type: rt,
			reward_value: rv,
			label: typeof item?.label === 'string' ? item.label.trim() : undefined
		});
	}
	cleaned.sort((a, b) => a.min_value - b.min_value);
	const dedup: ProductDiscountTier[] = [];
	for (const t of cleaned) {
		if (dedup.length > 0 && dedup[dedup.length - 1].min_value === t.min_value) {
			dedup[dedup.length - 1] = t;
		} else {
			dedup.push(t);
		}
	}
	return dedup.length > 0 ? { mode: m, tiers: dedup } : { mode: 'none', tiers: [] };
}

export function tiersMinorToMajor(
	mode: ProductDiscountMode,
	tiers: ProductDiscountTier[]
): ProductDiscountTierMajor[] {
	return (tiers || []).map((t) => ({
		min_value: mode === 'tiered_amount' ? Number(((t.min_value || 0) / 100).toFixed(2)) : Math.round(t.min_value || 0),
		reward_type: t.reward_type,
		reward_value: t.reward_type === 'percent_off' ? Number(t.reward_value || 0) : Number(((t.reward_value || 0) / 100).toFixed(2)),
		label: t.label || ''
	}));
}

export function tiersMajorToMinor(
	mode: ProductDiscountMode,
	tiers: ProductDiscountTierMajor[]
): ProductDiscountTier[] {
	if (mode !== 'tiered_quantity' && mode !== 'tiered_amount') return [];
	return (tiers || [])
		.map((t) => ({
			min_value:
				mode === 'tiered_amount'
					? Math.round((Number(t.min_value) || 0) * 100)
					: Math.max(0, Math.round(Number(t.min_value) || 0)),
			reward_type: t.reward_type,
			reward_value:
				t.reward_type === 'percent_off'
					? Math.min(95, Math.max(0, Number(t.reward_value) || 0))
					: Math.round((Number(t.reward_value) || 0) * 100),
			label: (t.label || '').trim() || undefined
		}))
		.filter((t) => t.min_value > 0 && t.reward_value > 0)
		.sort((a, b) => a.min_value - b.min_value);
}

export function isTierScheduleActive(
	startsAt?: string | null,
	endsAt?: string | null,
	nowMs = Date.now()
): boolean {
	if (startsAt) {
		const s = Date.parse(startsAt);
		if (Number.isFinite(s) && nowMs < s) return false;
	}
	if (endsAt) {
		const e = Date.parse(endsAt);
		if (Number.isFinite(e) && nowMs > e) return false;
	}
	return true;
}

/**
 * Pure mirror of backend `EvaluateProductTierDiscount`.
 * `unitMinor` is the single-item price in minor units (paisa/pence/cents).
 */
export function evaluateProductTierDiscount(
	opts: {
		discount_mode?: string | null;
		discount_tiers?: unknown;
		discount_starts_at?: string | null;
		discount_ends_at?: string | null;
	},
	unitMinor: number,
	qty: number,
	nowMs = Date.now()
): EvaluatedTierDiscount {
	const safeQty = Math.max(0, Math.round(qty || 0));
	const safeUnit = Math.max(0, Math.round(unitMinor || 0));
	const baseLine = safeUnit * safeQty;
	const empty: EvaluatedTierDiscount = {
		baseLineMinor: baseLine,
		effectiveLineMinor: baseLine,
		discountMinor: 0,
		effectiveUnitMinor: safeUnit,
		appliedTier: null,
		nextTier: null,
		deltaToNext: 0
	};

	const { mode, tiers } = normalizeDiscountTiers(opts.discount_mode, opts.discount_tiers);
	if ((mode !== 'tiered_quantity' && mode !== 'tiered_amount') || tiers.length === 0) {
		return empty;
	}
	if (!isTierScheduleActive(opts.discount_starts_at, opts.discount_ends_at, nowMs)) {
		return empty;
	}
	if (safeQty === 0 || safeUnit === 0) {
		return {
			...empty,
			nextTier: tiers[0],
			deltaToNext: tiers[0].min_value
		};
	}

	const metric = mode === 'tiered_amount' ? baseLine : safeQty;
	let applied: ProductDiscountTier | null = null;
	let next: ProductDiscountTier | null = null;
	for (const tier of tiers) {
		if (metric >= tier.min_value) {
			applied = tier;
		} else if (!next) {
			next = tier;
		}
	}

	let discount = 0;
	if (applied) {
		if (applied.reward_type === 'unit_price') {
			const targetUnit = Math.max(0, Math.round(applied.reward_value));
			if (targetUnit < safeUnit) {
				discount = (safeUnit - targetUnit) * safeQty;
			}
		} else if (applied.reward_type === 'flat_off') {
			discount = Math.max(0, Math.round(applied.reward_value));
		} else if (applied.reward_type === 'percent_off') {
			const pct = Math.min(95, Math.max(0, applied.reward_value));
			discount = Math.round((baseLine * pct) / 100);
		}
	}
	discount = Math.min(baseLine, Math.max(0, discount));
	const effectiveLine = baseLine - discount;
	const effectiveUnit = safeQty > 0 ? Math.round(effectiveLine / safeQty) : safeUnit;

	return {
		baseLineMinor: baseLine,
		effectiveLineMinor: effectiveLine,
		discountMinor: discount,
		effectiveUnitMinor: effectiveUnit,
		appliedTier: applied,
		nextTier: next,
		deltaToNext: next ? Math.max(0, next.min_value - metric) : 0
	};
}

export function formatTierRewardLabel(
	tier: ProductDiscountTier,
	fmtMajor: (major: number) => string,
	unitLabel = 'ea'
): string {
	if (tier.reward_type === 'unit_price') {
		return `${fmtMajor(tier.reward_value / 100)}/${unitLabel}`;
	}
	if (tier.reward_type === 'flat_off') {
		return `${fmtMajor(tier.reward_value / 100)} off`;
	}
	return `${tier.reward_value}% off`;
}

export function formatTierCompactBadge(
	mode: ProductDiscountMode,
	tiers: ProductDiscountTier[],
	fmtMajor: (major: number) => string,
	unitLabel = 'ea'
): string {
	if (!tiers || tiers.length === 0) return '';
	const first = tiers[0];
	const reward = formatTierRewardLabel(first, fmtMajor, unitLabel);
	if (mode === 'tiered_quantity') {
		return `${first.min_value}+ ${unitLabel}: ${reward}`;
	}
	if (mode === 'tiered_amount') {
		return `Spend ${fmtMajor(first.min_value / 100)}+: ${reward}`;
	}
	return '';
}

export function isoToDateTimeLocal(iso?: string | null): string {
	if (!iso) return '';
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return '';
	const pad = (n: number) => String(n).padStart(2, '0');
	return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function dateTimeLocalToIso(local?: string | null): string {
	const raw = (local || '').trim();
	if (!raw) return '';
	const d = new Date(raw);
	if (Number.isNaN(d.getTime())) return '';
	return d.toISOString();
}
