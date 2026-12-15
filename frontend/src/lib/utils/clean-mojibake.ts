// Reverse-lookup map for Windows-1252 characters in the 0x80..0x9F range
// back to their original single byte values.
const CP1252_UNICODE_TO_BYTE: Record<number, number> = {
	0x20ac: 0x80, // €
	0x201a: 0x82, // ‚
	0x0192: 0x83, // ƒ
	0x201e: 0x84, // „
	0x2026: 0x85, // …
	0x2020: 0x86, // †
	0x2021: 0x87, // ‡
	0x02c6: 0x88, // ˆ
	0x2030: 0x89, // ‰
	0x0160: 0x8a, // Š
	0x2039: 0x8b, // ‹
	0x0152: 0x8c, // Œ
	0x017d: 0x8e, // Ž
	0x2018: 0x91, // ‘
	0x2019: 0x92, // ’
	0x201c: 0x93, // “
	0x201d: 0x94, // ”
	0x2022: 0x95, // •
	0x2013: 0x96, // –
	0x2014: 0x97, // —
	0x02dc: 0x98, // ˜
	0x2122: 0x99, // ™
	0x0161: 0x9a, // š
	0x203a: 0x9b, // ›
	0x0153: 0x9c, // œ
	0x017e: 0x9e, // ž
	0x0178: 0x9f // Ÿ
};

const MOJIBAKE_HINT_RE = /(?:à¦|à§|Â£|Â·|â€”|â€“|â€™|â€œ|â€|â˜…|Ã[\u0080-\u00bf])/;

/**
 * Losslessly repairs UTF-8 strings that were double-encoded through Windows-1252 / Latin-1
 * (e.g. "à§³200" -> "৳200", "Â£5" -> "£5", "â€”" -> "—", "à¦¢à¦¾à¦•à¦¾" -> "ঢাকা").
 * Leaves clean Unicode strings untouched.
 */
export function cleanMojibake(input?: string | null): string {
	if (!input) return '';
	if (!MOJIBAKE_HINT_RE.test(input)) return input;

	const bytes: number[] = [];
	for (let i = 0; i < input.length; i++) {
		const cp = input.charCodeAt(i);
		if (cp <= 0xff) {
			bytes.push(cp);
		} else if (cp in CP1252_UNICODE_TO_BYTE) {
			bytes.push(CP1252_UNICODE_TO_BYTE[cp]);
		} else {
			// Mixed clean Unicode + partial punctuation mojibake fallback
			return input
				.replace(/à§³/g, '৳')
				.replace(/Â£/g, '£')
				.replace(/â€”/g, '—')
				.replace(/â€“/g, '–')
				.replace(/â€™/g, '’')
				.replace(/â˜…/g, '★');
		}
	}

	try {
		return new TextDecoder('utf-8', { fatal: true }).decode(new Uint8Array(bytes));
	} catch {
		return input
			.replace(/à§³/g, '৳')
			.replace(/Â£/g, '£')
			.replace(/â€”/g, '—')
			.replace(/â€“/g, '–')
			.replace(/â€™/g, '’')
			.replace(/â˜…/g, '★');
	}
}
