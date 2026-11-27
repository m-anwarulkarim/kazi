import type { CheckoutState, MerchantInfo, Quote, UserAddress } from '$lib/components/checkout/checkout-state.svelte';
import type { PaymentConfig } from '$lib/components/checkout/payment-config';

export interface CheckoutContext {
	co: CheckoutState;
	effectiveQuote: Quote | null;
	effectiveQuoteStatus: 'idle' | 'loading' | 'ok' | 'unavailable' | 'error';
	merchant: MerchantInfo | null;
	savedAddresses: UserAddress[];
	walletBalance: number | null;
	flags: Record<string, boolean>;
	paymentConfig: PaymentConfig;
	corpAllowance: any;
	useCorporateAllowance: boolean;
	setUseCorporateAllowance: (val: boolean) => void;
	checkoutFlowMode: 'multi_step' | 'single_page';
	isNavigatingToOrder: boolean;
}
