/** CSV cell with RFC 4180 quoting and spreadsheet-formula neutralisation (=,+,-,@ prefixes). */
export function csvCell(v: unknown): string {
	let s = v == null ? '' : String(v);
	if (/^[=+\-@\t\r]/.test(s)) s = `'${s}`;
	return `"${s.replace(/"/g, '""')}"`;
}

/** UTF-8 CSV (with BOM so Excel detects the encoding) from a header row and data rows. */
export function toCsvText(header: string[], rows: unknown[][]): string {
	return '﻿' + [header.map(csvCell).join(','), ...rows.map((r) => r.map(csvCell).join(','))].join('\r\n');
}

/** Triggers a browser download of text content. */
export function downloadText(filename: string, text: string, mime = 'text/csv;charset=utf-8') {
	const url = URL.createObjectURL(new Blob([text], { type: mime }));
	const a = document.createElement('a');
	a.href = url;
	a.download = filename;
	a.click();
	URL.revokeObjectURL(url);
}
