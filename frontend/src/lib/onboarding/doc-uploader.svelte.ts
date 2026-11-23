import { api, ApiError, formatApiError } from '$lib/api';
import { i18n, t} from '$lib/i18n/index.svelte.js';

/** Files larger than this are refused before they are sent (the server enforces the same limit). */
export const MAX_DOC_BYTES = 5 * 1024 * 1024;
const ALLOWED_TYPES = ['image/jpeg', 'image/png', 'image/webp'];

export interface DocUploaderOptions {
	/** `folder` query of POST /upload. */
	folder: string;
	/** Endpoint that attaches an uploaded file to the applicant's application. */
	saveEndpoint: string;
	/** Called after a document has been saved; the page refreshes its application from here. */
	onSaved: (savedData: unknown) => void | Promise<void>;
}

/**
 * Shared document-upload state for the merchant and rider onboarding pages: uploads one file at a
 * time, keeps a local preview while the upload runs, remembers a failed file so it can be retried,
 * and turns API error codes into plain bilingual messages.
 */
export class DocUploader {
	/** Key of the document being uploaded right now, or null. */
	uploading = $state<string | null>(null);
	/** Per-document error message. */
	errors = $state<Record<string, string>>({});
	/** Per-document `blob:` preview of the file just chosen. */
	previews = $state<Record<string, string>>({});
	/** Documents whose last upload failed and can be retried. */
	retryable = $state<Record<string, boolean>>({});

	private failedFiles = new Map<string, File>();

	constructor(private readonly opts: DocUploaderOptions) {}

	private tr(en: string, bn: string): string {
		return i18n.isBangla ? bn : en;
	}

	private setError(key: string, message: string, file?: File) {
		this.errors = { ...this.errors, [key]: message };
		if (file) {
			this.failedFiles.set(key, file);
			this.retryable = { ...this.retryable, [key]: true };
		}
	}

	private clear(key: string, keepPreview = false) {
		const { [key]: _e, ...errors } = this.errors;
		const { [key]: _r, ...retryable } = this.retryable;
		this.errors = errors;
		this.retryable = retryable;
		this.failedFiles.delete(key);
		if (!keepPreview) this.dropPreview(key);
	}

	private dropPreview(key: string) {
		const url = this.previews[key];
		if (!url) return;
		URL.revokeObjectURL(url);
		const { [key]: _p, ...rest } = this.previews;
		this.previews = rest;
	}

	private describe(err: unknown, fallback: string): string {
		const code = err instanceof ApiError ? err.code : undefined;
		switch (code) {
			case 'invalid_file_url':
				return t('this_file_was_not_uploaded_through_the_app_please');
			case 'doc_type_invalid':
				return t('this_document_type_is_not_supported');
			case 'no_application':
				return t('submit_your_application_first_then_upload_document');
			case 'already_approved':
				return t('your_application_is_already_approved');
			case 'application_rejected':
				return t('a_rejected_application_cannot_take_documents_pleas');
			default:
				return formatApiError(err, fallback);
		}
	}

	/** Uploads `file` for document `key`. Safe to call repeatedly; only one upload runs at a time. */
	async upload(key: string, file: File): Promise<void> {
		if (this.uploading) return;
		if (!ALLOWED_TYPES.includes(file.type)) {
			this.setError(key, t('only_jpg_png_or_webp_images_are_allowed'));
			return;
		}
		if (file.size > MAX_DOC_BYTES) {
			this.setError(key, t('the_image_must_be_5_mb_or_smaller'));
			return;
		}

		this.dropPreview(key);
		this.previews = { ...this.previews, [key]: URL.createObjectURL(file) };
		this.clear(key, true);
		this.uploading = key;
		try {
			const form = new FormData();
			form.append('file', file);
			const up = await api.upload<{ url: string }>(`/upload?folder=${encodeURIComponent(this.opts.folder)}`, form);
			if (!up.success || !up.data?.url) {
				this.setError(key, formatApiError(up.error || up.message, t('upload_failed')), file);
				return;
			}
			const fileUrl = up.data.url.startsWith('http') ? up.data.url : `${window.location.origin}${up.data.url}`;
			const saved = await api.post<unknown>(this.opts.saveEndpoint, { doc_type: key, file_url: fileUrl });
			if (!saved.success) {
				this.setError(key, formatApiError(saved.error || saved.message, t('could_not_save_the_document')), file);
				return;
			}
			await this.opts.onSaved(saved.data);
			this.clear(key);
		} catch (err) {
			this.setError(key, this.describe(err, t('upload_failed_check_your_connection')), file);
		} finally {
			this.uploading = null;
		}
	}

	/** Retries the last failed file of document `key`. */
	retry(key: string): Promise<void> {
		const file = this.failedFiles.get(key);
		return file ? this.upload(key, file) : Promise.resolve();
	}

	/** Releases every preview URL; call when the page is destroyed. */
	dispose() {
		for (const url of Object.values(this.previews)) URL.revokeObjectURL(url);
		this.previews = {};
		this.failedFiles.clear();
	}
}
