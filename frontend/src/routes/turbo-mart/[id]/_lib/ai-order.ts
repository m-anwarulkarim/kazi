import type { TurboProduct } from './products-data';

export interface AiParsedItem {
	product: TurboProduct;
	quantity: number;
	matchReason: string;
}

export interface AiOrderResult {
	isOrderIntent: boolean;
	items: AiParsedItem[];
	unmatchedTerms: string[];
	summaryBn: string;
	summaryEn: string;
	totalAmount: number;
	requiresClarification?: boolean;
}

// Order intent indicator phrases
const INTENT_TERMS_EN = [
	'order',
	'i want to order',
	'order for me',
	'buy',
	'purchase',
	'deliver',
	'send me',
	'get me',
	'bring me',
	'add to cart'
];

// Quantity parser helpers
const NUM_MAP_EN: Record<string, number> = {
	one: 1,
	two: 2,
	three: 3,
	four: 4,
	five: 5,
	dozen: 1
};

export function hasOrderIntent(query: string): boolean {
	const q = query.toLowerCase().trim();
	if (!q) return false;
	return INTENT_TERMS_EN.some((term) => q.includes(term));
}

export function parseAiOrder(query: string, catalog: TurboProduct[]): AiOrderResult {
	const raw = query.trim();
	const qLower = raw.toLowerCase();
	const intent = hasOrderIntent(raw);

	// Remove general order phrases to leave product and quantity keywords
	let cleanText = qLower;
	for (const phrase of INTENT_TERMS_EN) {
		cleanText = cleanText.replaceAll(phrase, ' ');
	}
	cleanText = cleanText.replace(/\s+/g, ' ').trim();

	// If empty after stripping (e.g. user just said "I want to order")
	if (!cleanText || cleanText.length < 2) {
		return {
			isOrderIntent: true,
			items: [],
			unmatchedTerms: [],
			summaryBn: 'What would you like to order from this store? Please speak or type the item name.',
			summaryEn: 'What would you like to order from this store? Please speak or type the item name.',
			totalAmount: 0,
			requiresClarification: true
		};
	}

	// Split by multi-item delimiters: "with", "and", ",", "+"
	const segments = cleanText.split(/\s+(?:with|and|\+)\s+|,\s*/);
	const matchedItems: AiParsedItem[] = [];
	const unmatched: string[] = [];

	for (const segment of segments) {
		const seg = segment.trim();
		if (!seg) continue;

		// Extract quantity
		let qty = 1;

		// Check for digits or number words
		const qtyMatch = seg.match(/(\d+)\s*(?:pcs|packs?|kg|ltr?|litres?|dozen)?/i);
		if (qtyMatch) {
			const parsed = parseInt(qtyMatch[1], 10);
			if (!isNaN(parsed) && parsed > 0 && parsed <= 50) {
				qty = parsed;
			}
		} else {
			for (const [w, n] of Object.entries(NUM_MAP_EN)) {
				if (seg.includes(w)) {
					qty = n;
					break;
				}
			}
		}

		// Find best matching product in catalog
		let bestProduct: TurboProduct | null = null;
		let highestScore = 0;

		for (const prod of catalog) {
			let score = 0;
			const pName = prod.name.toLowerCase();
			const pNameBn = prod.nameBn.toLowerCase();
			const pBrand = prod.brand.toLowerCase();
			const pCat = prod.categoryName.toLowerCase();
			const pCatBn = prod.categoryNameBn.toLowerCase();

			// Specific key terms
			const tokens = seg.split(/\s+/);
			for (const tok of tokens) {
				if (tok.length <= 1) continue;
				if (['pack', 'packs', 'pcs', 'kg', 'ltr', 'litre', 'litres'].includes(tok)) continue;

				if (pNameBn.includes(tok)) score += 5;
				if (pName.includes(tok)) score += 5;
				if (pBrand.includes(tok)) score += 3;
				if (pCatBn.includes(tok) || pCat.includes(tok)) score += 2;
			}

			// Common grocery terms
			if (seg.includes('milk') && pName.includes('milk')) score += 10;
			if (seg.includes('egg') && pName.includes('egg')) score += 10;
			if (seg.includes('oil') && pName.includes('oil')) score += 10;
			if (seg.includes('bread') && pName.includes('bread')) score += 10;
			if (seg.includes('tomato') && pName.includes('tomato')) score += 10;
			if (seg.includes('rice') && pName.includes('rice')) score += 10;
			if (seg.includes('lentil') && pName.includes('lentil')) score += 10;
			if (seg.includes('potato') && pName.includes('potato')) score += 10;

			if (score > highestScore && score >= 4) {
				highestScore = score;
				bestProduct = prod;
			}
		}

		if (bestProduct) {
			// Avoid duplicate product additions in same query, combine quantities
			const existing = matchedItems.find((m) => m.product.id === bestProduct!.id);
			if (existing) {
				existing.quantity += qty;
			} else {
				matchedItems.push({
					product: bestProduct,
					quantity: qty,
					matchReason: `Matched for "${seg}"`
				});
			}
		} else {
			unmatched.push(seg);
		}
	}

	const totalAmount = matchedItems.reduce((acc, m) => acc + m.product.price * m.quantity, 0);

	const summaryBn = matchedItems.length > 0
		? matchedItems.map((m) => `${m.quantity}x ${m.product.nameBn} (৳${m.product.price * m.quantity})`).join(', ')
		: '';
	const summaryEn = matchedItems.length > 0
		? matchedItems.map((m) => `${m.quantity}x ${m.product.name} (৳${m.product.price * m.quantity})`).join(', ')
		: '';

	return {
		isOrderIntent: intent || matchedItems.length > 0,
		items: matchedItems,
		unmatchedTerms: unmatched,
		summaryBn,
		summaryEn,
		totalAmount,
		requiresClarification: matchedItems.length === 0
	};
}
