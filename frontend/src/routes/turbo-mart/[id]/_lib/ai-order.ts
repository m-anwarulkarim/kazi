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
const INTENT_TERMS_BN = [
	'অর্ডার',
	'অর্ডার করতে চাই',
	'অর্ডার করো',
	'অর্ডার দাও',
	'কিনে দাও',
	'কিনবো',
	'নিতে চাই',
	'পাঠাও',
	'পাঠিয়ে দাও',
	'দাও',
	'কার্টে নাও',
	'কার্টে দাও',
	'প্যাক করো'
];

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
const NUM_MAP_BN: Record<string, number> = {
	'১': 1,
	'২': 2,
	'৩': 3,
	'৪': 4,
	'৫': 5,
	'৬': 6,
	'৭': 7,
	'৮': 8,
	'৯': 9,
	'১০': 10,
	এক: 1,
	দুই: 2,
	তিন: 3,
	চার: 4,
	পাঁচ: 5,
	ডজন: 1, // 1 dozen pack
	'১ ডজন': 1
};

export function hasOrderIntent(query: string): boolean {
	const q = query.toLowerCase().trim();
	if (!q) return false;
	const matchBn = INTENT_TERMS_BN.some((term) => q.includes(term));
	const matchEn = INTENT_TERMS_EN.some((term) => q.includes(term));
	return matchBn || matchEn;
}

export function parseAiOrder(query: string, catalog: TurboProduct[]): AiOrderResult {
	const raw = query.trim();
	const qLower = raw.toLowerCase();
	const intent = hasOrderIntent(raw);

	// Remove general order phrases to leave product and quantity keywords
	let cleanText = qLower;
	for (const phrase of [...INTENT_TERMS_BN, ...INTENT_TERMS_EN]) {
		cleanText = cleanText.replaceAll(phrase, ' ');
	}
	cleanText = cleanText.replace(/\s+/g, ' ').trim();

	// If empty after stripping (e.g. user just said "অর্ডার করতে চাই")
	if (!cleanText || cleanText.length < 2) {
		return {
			isOrderIntent: true,
			items: [],
			unmatchedTerms: [],
			summaryBn: 'আপনি এই স্টোর থেকে কোন পণ্যটি অর্ডার করতে চান? নাম বা বিবরণ বলুন বা লিখুন।',
			summaryEn: 'What would you like to order from this store? Please speak or type the item name.',
			totalAmount: 0,
			requiresClarification: true
		};
	}

	// Split by multi-item delimiters: "আর", "এবং", "ও", "with", "and", ",", "+"
	const segments = cleanText.split(/\s+(?:আর|এবং|ও|with|and|\+)\s+|,\s*/);
	const matchedItems: AiParsedItem[] = [];
	const unmatched: string[] = [];

	for (const segment of segments) {
		const seg = segment.trim();
		if (!seg) continue;

		// Extract quantity
		let qty = 1;

		// Check for Bengali/English digits or words
		const qtyMatch = seg.match(/(\d+|[১২৩৪৫৬৭৮৯১০]+)\s*(?:টা|টি|পিস|প্যাকেট|কেজি|লিটার|ডজন|pcs|packs?|kg|ltr?|litres?)?/i);
		if (qtyMatch) {
			const rawNum = qtyMatch[1];
			if (NUM_MAP_BN[rawNum]) {
				qty = NUM_MAP_BN[rawNum];
			} else {
				const parsed = parseInt(rawNum, 10);
				if (!isNaN(parsed) && parsed > 0 && parsed <= 50) {
					qty = parsed;
				}
			}
		} else {
			// Word matches: এক, দুই, তিন
			for (const [w, n] of Object.entries(NUM_MAP_BN)) {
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
				if (['টা', 'টি', 'পিস', 'কেজি', 'লিটার', 'এর', 'প্যাকেট', 'pack', 'pcs'].includes(tok)) continue;

				if (pNameBn.includes(tok)) score += 5;
				if (pName.includes(tok)) score += 5;
				if (pBrand.includes(tok)) score += 3;
				if (pCatBn.includes(tok) || pCat.includes(tok)) score += 2;
			}

			// Common Bangladeshi grocery terms
			if ((seg.includes('দুধ') || seg.includes('milk')) && (pNameBn.includes('দুধ') || pName.includes('milk'))) score += 10;
			if ((seg.includes('ডিম') || seg.includes('egg')) && (pNameBn.includes('ডিম') || pName.includes('egg'))) score += 10;
			if ((seg.includes('তেল') || seg.includes('oil')) && (pNameBn.includes('তেল') || pName.includes('oil'))) score += 10;
			if ((seg.includes('ব্রেড') || seg.includes('পাউরুটি') || seg.includes('bread')) && (pNameBn.includes('ব্রেড') || pName.includes('bread'))) score += 10;
			if ((seg.includes('টমেটো') || seg.includes('tomato')) && (pNameBn.includes('টমেটো') || pName.includes('tomato'))) score += 10;
			if ((seg.includes('চাল') || seg.includes('rice')) && (pNameBn.includes('চাল') || pName.includes('rice'))) score += 10;
			if ((seg.includes('ডাল') || seg.includes('lentil')) && (pNameBn.includes('ডাল') || pName.includes('lentil'))) score += 10;
			if ((seg.includes('আলু') || seg.includes('potato')) && (pNameBn.includes('আলু') || pName.includes('potato'))) score += 10;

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
