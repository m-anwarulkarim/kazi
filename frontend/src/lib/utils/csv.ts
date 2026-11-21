/**
 * Shared CSV Utility for KAZI SuperApp
 * Handles safe CSV escaping, Excel UTF-8 BOM, formula injection defense,
 * browser download triggering, and robust client-side CSV parsing.
 */

/**
 * Escapes a cell for CSV formatting with formula injection defense.
 * Neutralizes leading '=', '+', '-', '@', '\t', '\r' with single quote.
 * Wraps phone numbers as ="..." so Excel preserves leading zeros (e.g. 017...).
 */
export function escapeCsvCell(val: unknown, isPhone = false): string {
	let str = String(val ?? '');
	if (isPhone && str) {
		return `="${str.replace(/"/g, '""')}"`;
	}
	// Defend against CSV Formula Injection (DDE attacks)
	if (/^[=\+\-@\t\r]/.test(str)) {
		str = `'` + str;
	}
	if (str.includes(',') || str.includes('"') || str.includes('\n') || str.includes('\r')) {
		return `"${str.replace(/"/g, '""')}"`;
	}
	return str;
}

/**
 * Builds standard UTF-8 CSV content with BOM so Excel correctly decodes Bangla / Unicode text.
 */
export function buildCsv(
	headers: string[],
	rows: (string | number | boolean | null | undefined)[][]
): string {
	const bom = '\uFEFF';
	const escapedHeaders = headers.map((h) => escapeCsvCell(h)).join(',');
	const escapedRows = rows
		.map((row) => row.map((cell) => escapeCsvCell(cell)).join(','))
		.join('\r\n');
	return bom + (escapedRows ? `${escapedHeaders}\r\n${escapedRows}` : escapedHeaders);
}

/**
 * Triggers a browser file download of CSV content.
 */
export function downloadCsv(filename: string, csvContent: string): void {
	if (typeof window === 'undefined') return;
	const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
	const url = URL.createObjectURL(blob);
	const a = document.createElement('a');
	a.href = url;
	a.download = filename.endsWith('.csv') ? filename : `${filename}.csv`;
	document.body.appendChild(a);
	a.click();
	document.body.removeChild(a);
	URL.revokeObjectURL(url);
}

/**
 * Parses a CSV string into headers and rows.
 * Handles quoted fields, commas inside quotes, escaped double quotes (""), and CRLF newlines.
 */
export function parseCsv(text: string): { headers: string[]; rows: Record<string, string>[] } {
	// Strip UTF-8 BOM if present
	let cleanText = text.replace(/^\uFEFF/, '').trim();
	if (!cleanText) {
		return { headers: [], rows: [] };
	}

	const lines: string[][] = [];
	let currentRow: string[] = [];
	let currentCell = '';
	let insideQuotes = false;

	for (let i = 0; i < cleanText.length; i++) {
		const char = cleanText[i];
		const nextChar = cleanText[i + 1];

		if (char === '"') {
			if (insideQuotes && nextChar === '"') {
				// Escaped quote
				currentCell += '"';
				i++;
			} else {
				// Toggle quote mode
				insideQuotes = !insideQuotes;
			}
		} else if (char === ',' && !insideQuotes) {
			currentRow.push(currentCell.trim());
			currentCell = '';
		} else if ((char === '\r' || char === '\n') && !insideQuotes) {
			if (char === '\r' && nextChar === '\n') {
				i++; // Skip \n in \r\n
			}
			currentRow.push(currentCell.trim());
			if (currentRow.some((c) => c !== '')) {
				lines.push(currentRow);
			}
			currentRow = [];
			currentCell = '';
		} else {
			currentCell += char;
		}
	}

	// Last cell
	currentRow.push(currentCell.trim());
	if (currentRow.some((c) => c !== '')) {
		lines.push(currentRow);
	}

	if (lines.length === 0) {
		return { headers: [], rows: [] };
	}

	// Normalize headers
	const rawHeaders = lines[0];
	const headers = rawHeaders.map((h) => h.replace(/^["']|["']$/g, '').trim());

	const rows: Record<string, string>[] = [];
	for (let r = 1; r < lines.length; r++) {
		const line = lines[r];
		const rowObj: Record<string, string> = {};
		for (let h = 0; h < headers.length; h++) {
			let val = line[h] ?? '';
			// Strip spreadsheet injection prefix or phone formula wrapper
			if (val.startsWith('="') && val.endsWith('"')) {
				val = val.slice(2, -1);
			} else if (val.startsWith("'")) {
				val = val.slice(1);
			}
			rowObj[headers[h]] = val;
		}
		rows.push(rowObj);
	}

	return { headers, rows };
}

/**
 * Standard product CSV headers for import/export.
 */
export const PRODUCT_CSV_HEADERS = [
	'name',
	'name_bn',
	'category_name',
	'base_price',
	'compare_at_price',
	'cost_price',
	'sku',
	'stock_quantity',
	'track_stock',
	'is_available',
	'is_featured',
	'description',
	'image_url'
];

/**
 * Standard category CSV headers for import/export.
 */
export const CATEGORY_CSV_HEADERS = [
	'name',
	'name_bn',
	'sort_order',
	'is_active'
];

/**
 * Generates sample CSV template for products.
 */
export function generateProductSampleCsv(): string {
	const headers = PRODUCT_CSV_HEADERS;
	const sampleRows = [
		[
			'Kacchi Biryani Regular',
			'কাচ্চি বিরিয়ানি রেগুলার',
			'Biryani',
			280,
			320,
			200,
			'KACCHI-REG-01',
			50,
			'true',
			'true',
			'true',
			'Traditional mutton kacchi with potato and salad',
			'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=500'
		],
		[
			'Chicken Burger Supreme',
			'চিকেন বার্গার সুপ্রিম',
			'Fast Food',
			180,
			210,
			130,
			'CHK-BGR-02',
			100,
			'true',
			'true',
			'false',
			'Juicy grilled chicken patty with fresh lettuce and sauce',
			'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=500'
		],
		[
			'Special Cold Coffee',
			'স্পেশাল কোল্ড কফি',
			'Beverages',
			120,
			140,
			80,
			'BEV-CC-03',
			80,
			'false',
			'true',
			'false',
			'Rich blend of roasted beans with creamy ice cream',
			'https://images.unsplash.com/photo-1517701604599-bb29b565090c?w=500'
		]
	];
	return buildCsv(headers, sampleRows);
}

/**
 * Generates sample CSV template for categories.
 */
export function generateCategorySampleCsv(): string {
	const headers = CATEGORY_CSV_HEADERS;
	const sampleRows = [
		['Biryani', 'বিরিয়ানি', 1, 'true'],
		['Fast Food', 'ফাস্ট ফুড', 2, 'true'],
		['Beverages', 'পানীয় ও জুস', 3, 'true'],
		['Desserts', 'মিষ্টি ও ডেজার্ট', 4, 'true']
	];
	return buildCsv(headers, sampleRows);
}
