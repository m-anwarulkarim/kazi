import { api, ApiError } from '$lib/api';
import { formatPrice } from '$lib/i18n/index.svelte.js';
import { country } from '$lib/stores/country.svelte';
import type { Wallet, WalletTransaction } from '$lib/types';

class WalletStore {
	wallet = $state<Wallet | null>(null);
	transactions = $state<WalletTransaction[]>([]);
	loading = $state(false);

	get balance(): number {
		return this.wallet?.balance ?? 0;
	}

	get balanceFormatted(): string {
		const cur = (this.wallet?.currency || country.current.currency_code || 'BDT').toUpperCase();
		return formatPrice(((this.wallet?.balance ?? 0) / 100).toFixed(2), cur);
	}

	async fetch(): Promise<void> {
		this.loading = true;
		try {
			const res = await api.get<Wallet>('/wallet');
			if (res.success && res.data) {
				this.wallet = res.data;
			}
		} catch {
			// silent
		} finally {
			this.loading = false;
		}
	}

	async fetchTransactions(limit = 20, offset = 0): Promise<void> {
		try {
			const res = await api.get<{ transactions: WalletTransaction[]; total: number }>(`/wallet/transactions?limit=${limit}&offset=${offset}`);
			if (res.success && res.data) {
				const txs = res.data.transactions ?? [];
				this.transactions = offset === 0 ? txs : [...this.transactions, ...txs];
			}
		} catch {
			// silent
		}
	}

	// amount is in paisa. The server creates a top-up request; if a gateway_url is returned
	// (e.g. for bKash Tokenized Checkout), the caller should redirect the user to complete payment.
	async topUp(
		amount: number,
		method: string
	): Promise<{ success: boolean; pending?: boolean; gateway_url?: string; error?: string }> {
		this.loading = true;
		try {
			const res = await api.post<{ status: string; payment_ref?: string; gateway_url?: string }>(
				'/wallet/topup',
				{ amount, method }
			);
			if (res.success && res.data) {
				const pending = res.data.status !== 'completed';
				if (!pending) await this.fetch();
				return { success: true, pending, gateway_url: res.data.gateway_url };
			}
			return { success: false, error: res.error || 'Top-up failed' };
		} catch (err) {
			return { success: false, error: err instanceof ApiError ? err.message : 'Server connection error' };
		} finally {
			this.loading = false;
		}
	}
}

export const walletStore = new WalletStore();
