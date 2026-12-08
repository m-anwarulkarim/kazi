import { toast } from 'svelte-sonner';
import { i18n } from '$lib/i18n/index.svelte.js';

// Exact Bengali to English dictionary (simplified: all app toasts are now default English)
const DICT_BN_TO_EN: Record<string, string> = {};
const DICT_EN_TO_BN: Record<string, string> = {};

const BN_REGEX = /[\u0980-\u09FF]/;

export function localizeToastMessage(msg: unknown): unknown {
	if (typeof msg !== 'string') return msg;
	const trimmed = msg.trim();
	if (!trimmed) return msg;

	const isBn = i18n.isBangla;

	// Handle backend / system bilingual format "<English> | <Bangla>"
	if (trimmed.includes('|')) {
		const parts = trimmed.split('|').map((s) => s.trim()).filter(Boolean);
		if (parts.length >= 2) {
			const bnPart = parts.find((p) => BN_REGEX.test(p));
			const enPart = parts.find((p) => !BN_REGEX.test(p));
			if (isBn && bnPart) {
				return localizeToastMessage(bnPart);
			} else if (!isBn && enPart) {
				return localizeToastMessage(enPart);
			}
			const fallbackPart = isBn ? parts[parts.length - 1] : parts[0];
			return localizeToastMessage(fallbackPart);
		}
	}

	if (!isBn) {
		if (BN_REGEX.test(trimmed) && DICT_BN_TO_EN[trimmed]) {
			return DICT_BN_TO_EN[trimmed];
		}
	} else {
		if (!BN_REGEX.test(trimmed) && DICT_EN_TO_BN[trimmed]) {
			return DICT_EN_TO_BN[trimmed];
		}
	}

	return msg;
}

export function localizeToastData(data?: any): any {
	if (!data || typeof data !== 'object') return data;
	if (data.description && typeof data.description === 'string') {
		return {
			...data,
			description: localizeToastMessage(data.description)
		};
	}
	return data;
}

let isPatched = false;

/**
 * Installs transparent global internationalization over `svelte-sonner`'s toast.
 * Whenever `toast.success`, `toast.error`, etc. is called anywhere in the app,
 * the message is automatically translated into the user's active language!
 */
export function installToastI18n() {
	if (typeof window === 'undefined' || isPatched) return;
	isPatched = true;

	const origSuccess = toast.success;
	const origError = toast.error;
	const origWarning = toast.warning;
	const origInfo = toast.info;
	const origMessage = toast.message;
	const origLoading = toast.loading;

	toast.success = (msg: any, data?: any) => {
		return (origSuccess as any)(localizeToastMessage(msg), localizeToastData(data));
	};

	toast.error = (msg: any, data?: any) => {
		return (origError as any)(localizeToastMessage(msg), localizeToastData(data));
	};

	toast.warning = (msg: any, data?: any) => {
		return (origWarning as any)(localizeToastMessage(msg), localizeToastData(data));
	};

	toast.info = (msg: any, data?: any) => {
		return (origInfo as any)(localizeToastMessage(msg), localizeToastData(data));
	};

	toast.message = (msg: any, data?: any) => {
		return (origMessage as any)(localizeToastMessage(msg), localizeToastData(data));
	};

	toast.loading = (msg: any, data?: any) => {
		return (origLoading as any)(localizeToastMessage(msg), localizeToastData(data));
	};
}

/**
 * Universal bilingual toast function for components that prefer explicit dual-language calls
 */
export const notify = {
	success(message: string | { bn: string; en: string }, data?: any) {
		const text = typeof message === 'string' ? message : i18n.isBangla ? message.bn : message.en;
		return toast.success(text, data);
	},
	error(message: string | { bn: string; en: string }, data?: any) {
		const text = typeof message === 'string' ? message : i18n.isBangla ? message.bn : message.en;
		return toast.error(text, data);
	},
	warning(message: string | { bn: string; en: string }, data?: any) {
		const text = typeof message === 'string' ? message : i18n.isBangla ? message.bn : message.en;
		return toast.warning(text, data);
	},
	info(message: string | { bn: string; en: string }, data?: any) {
		const text = typeof message === 'string' ? message : i18n.isBangla ? message.bn : message.en;
		return toast.info(text, data);
	}
};

// Auto-install on client bundle load
if (typeof window !== 'undefined') {
	installToastI18n();
}
