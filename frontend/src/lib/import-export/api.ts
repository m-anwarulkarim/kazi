import { api, ApiError, PUBLIC_API_URL } from '$lib/api';
import { getAccessToken, getRefreshTokenValue } from '$lib/auth/tab-session';
import { i18n, t} from '$lib/i18n/index.svelte.js';

export type Area = 'admin' | 'merchant';

export interface ExportDataset {
	key: string;
	title_en: string;
	title_bn: string;
	has_dates: boolean;
	has_status: boolean;
	has_merchant: boolean;
	has_archive: boolean;
}

export interface ImportColumn {
	name: string;
	required: boolean;
	help_en: string;
	help_bn: string;
	example: string;
}

export interface ImportDataset {
	key: string;
	title_en: string;
	title_bn: string;
	needs_merchant: boolean;
	columns: ImportColumn[];
}

export interface DatasetLists {
	export: ExportDataset[];
	import: ImportDataset[];
}

export interface RowError {
	row: number;
	column?: string;
	code: string;
	message_en: string;
	message_bn: string;
}

export interface PreviewRow {
	row: number;
	ok: boolean;
	action?: 'create' | 'update';
	values: Record<string, string>;
	errors?: RowError[];
}

export interface PreviewResult {
	job_id: string;
	dataset: string;
	total: number;
	valid: number;
	invalid: number;
	create: number;
	update: number;
	error_count: number;
	errors: RowError[] | null;
	sample: PreviewRow[];
	errors_truncated: boolean;
}

export type JobStatus = 'previewed' | 'queued' | 'running' | 'done' | 'failed';

export interface JobView {
	id: string;
	dataset: string;
	file_name: string;
	status: JobStatus;
	total: number;
	created: number;
	updated: number;
	skipped: number;
	failed: number;
	failure_reason: string | null;
	error_count: number;
	created_at: string;
	finished_at: string | null;
}

export interface CommitResult {
	job_id: string;
	async: boolean;
	job: JobView | null;
}

export interface MerchantOption {
	id: string;
	name: string;
}

export const MAX_UPLOAD_BYTES = 5 * 1024 * 1024;

/** The language part of a bilingual "English | Bangla" server message. */
export function pickLang(message: string): string {
	const [en, bn] = message.split(' | ');
	return i18n.isBangla && bn ? bn.trim() : en.trim();
}

/** Friendly text for any error thrown while talking to the import/export API. */
export function errorText(err: unknown): string {
	if (err instanceof ApiError && err.message) return pickLang(err.message);
	return t('could_not_reach_the_server_please_try_again');
}

export function rowErrorText(e: RowError): string {
	return i18n.isBangla ? e.message_bn : e.message_en;
}

function readToken(): string | null {
	try {
		return getAccessToken();
	} catch {
		return null;
	}
}

function fileNameFrom(res: Response, fallback: string): string {
	const m = /filename="?([^";]+)"?/i.exec(res.headers.get('Content-Disposition') ?? '');
	return m ? m[1] : fallback;
}

async function authedFetch(area: Area, path: string): Promise<Response> {
	const url = `${PUBLIC_API_URL.replace(/\/+$/, '')}/${path.replace(/^\/+/, '')}`;
	const run = () => fetch(url, { headers: { Authorization: `Bearer ${readToken() ?? ''}` } });
	let res = await run();
	if (res.status === 401) {
		// the API client refreshes an expired token on its own; one cheap call triggers it
		await api.get(`/${area}/export/datasets`).catch(() => undefined);
		res = await run();
	}
	return res;
}

/** Downloads a file (export, template or error report) with the signed-in user's token. */
export async function downloadFile(area: Area, path: string, fallbackName: string): Promise<void> {
	const res = await authedFetch(area, path);
	if (!res.ok) {
		let message = '';
		let code: string | undefined;
		try {
			const body = await res.json();
			message = typeof body?.message === 'string' ? body.message : '';
			code = body?.error?.code;
		} catch {
			/* not JSON */
		}
		throw new ApiError(res.status, message, code);
	}
	const blob = await res.blob();
	const href = URL.createObjectURL(blob);
	const a = document.createElement('a');
	a.href = href;
	a.download = fileNameFrom(res, fallbackName);
	document.body.appendChild(a);
	a.click();
	a.remove();
	setTimeout(() => URL.revokeObjectURL(href), 1000);
}

export async function loadDatasets(area: Area): Promise<DatasetLists> {
	const res = await api.get<DatasetLists>(`/${area}/export/datasets`);
	return res.data ?? { export: [], import: [] };
}

export interface ExportFilters {
	from: string;
	to: string;
	status: string;
	merchantId: string;
	includeArchived: boolean;
	format: 'csv' | 'xlsx';
}

export function exportQuery(f: ExportFilters, ds: ExportDataset): string {
	const q = new URLSearchParams({ format: f.format });
	if (ds.has_dates) {
		if (f.from) q.set('from', f.from);
		if (f.to) q.set('to', f.to);
	}
	if (ds.has_status && f.status.trim()) q.set('status', f.status.trim());
	if (ds.has_merchant && f.merchantId) q.set('merchant_id', f.merchantId);
	if (ds.has_archive && f.includeArchived) q.set('include_archived', '1');
	return q.toString();
}

export async function countRows(area: Area, key: string, query: string): Promise<{ count: number; limit: number; over_limit: boolean }> {
	const res = await api.get<{ count: number; limit: number; over_limit: boolean }>(`/${area}/export/${key}/count?${query}`);
	return res.data ?? { count: 0, limit: 0, over_limit: false };
}

export async function previewImport(area: Area, key: string, file: File, merchantId: string): Promise<PreviewResult> {
	const form = new FormData();
	form.append('file', file);
	if (merchantId) form.append('merchant_id', merchantId);
	const res = await api.upload<PreviewResult>(`/${area}/import/${key}/preview`, form);
	if (!res.data) throw new ApiError(500, '');
	return res.data;
}

export async function commitImport(area: Area, key: string, jobId: string, skipInvalid: boolean): Promise<CommitResult> {
	const res = await api.post<CommitResult>(`/${area}/import/${key}/commit`, { job_id: jobId, skip_invalid: skipInvalid });
	if (!res.data) throw new ApiError(500, '');
	return res.data;
}

export async function getJob(area: Area, id: string): Promise<JobView> {
	const res = await api.get<JobView>(`/${area}/import/jobs/${id}`);
	if (!res.data) throw new ApiError(500, '');
	return res.data;
}

export async function listJobs(area: Area): Promise<JobView[]> {
	const res = await api.get<JobView[]>(`/${area}/import/jobs`);
	return res.data ?? [];
}

export async function searchMerchants(q: string): Promise<MerchantOption[]> {
	const res = await api.get<MerchantOption[]>(`/admin/import/merchants?q=${encodeURIComponent(q)}`);
	return res.data ?? [];
}

/** Today in active timezone as YYYY-MM-DD, shifted by `offsetDays`. */
export function dhakaDay(offsetDays = 0): string {
	const d = new Date(Date.now() + offsetDays * 86_400_000);
	return d.toLocaleDateString('en-CA', { timeZone: i18n.timezone });
}
