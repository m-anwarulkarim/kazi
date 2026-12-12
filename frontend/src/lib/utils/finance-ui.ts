import { PUBLIC_API_URL } from '$lib/api';
import { getAccessToken, getRefreshTokenValue } from '$lib/auth/tab-session';
import { i18n } from '$lib/i18n/index.svelte';
import { country } from '$lib/stores/country.svelte';

// Delegates to the currency-aware i18n.formatPrice instead of hardcoding ৳,
// so admin/finance pages render the right symbol for the record or active country currency.
export function bdt(paisa: number | null | undefined, currency?: string): string {
	const v = (paisa ?? 0) / 100;
	const abs = Math.abs(v).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
	const cur = (currency || country.currencyCode || i18n.currency || 'BDT').toUpperCase();
	return (v < 0 ? '-' : '') + i18n.formatPrice(abs, cur);
}

export function pct(basisPoints: number | null | undefined): string {
	return (((basisPoints ?? 0) as number) / 100).toFixed(2) + '%';
}

export function isoDate(d: Date): string {
	return d.toISOString().slice(0, 10);
}

export function rangeFor(period: 'day' | 'week' | 'month'): { from: string; to: string; group: string } {
	const to = new Date();
	const from = new Date();
	if (period === 'day') from.setDate(to.getDate() - 6);
	else if (period === 'week') from.setDate(to.getDate() - 7 * 11 - 6);
	else from.setMonth(to.getMonth() - 11, 1);
	return { from: isoDate(from), to: isoDate(to), group: period };
}

/** Authenticated CSV/file download (the API needs the Bearer token, so a plain link will not work). */
export async function downloadAuthed(path: string, fallbackName: string): Promise<void> {
	const token = getAccessToken();
	const url = `${PUBLIC_API_URL.replace(/\/+$/, '')}/${path.replace(/^\/+/, '')}`;
	const res = await fetch(url, { headers: token ? { Authorization: `Bearer ${token}` } : {} });
	if (!res.ok) throw new Error(`HTTP ${res.status}`);
	const cd = res.headers.get('Content-Disposition') || '';
	const m = /filename="?([^";]+)"?/.exec(cd);
	const blob = await res.blob();
	const a = document.createElement('a');
	a.href = URL.createObjectURL(blob);
	a.download = m?.[1] || fallbackName;
	document.body.appendChild(a);
	a.click();
	a.remove();
	setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}
