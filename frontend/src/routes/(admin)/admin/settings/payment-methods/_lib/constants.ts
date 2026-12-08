import { Smartphone, CreditCard, Banknote, Wallet } from 'lucide-svelte';
import type { GatewayId } from './types';

export const BASE_PATH = '/admin/system-settings/payment-methods';

export const PROVIDER_OPTIONS = [
	{ id: 'Bkash', name: 'Bkash', bnName: 'bKash', gateway: 'bkash' as GatewayId, defaultType: 'Payment (Manual)', icon: Smartphone },
	{ id: 'Nagad', name: 'Nagad', bnName: 'Nagad', gateway: 'nagad' as GatewayId, defaultType: 'Payment (Manual)', icon: Smartphone },
	{ id: 'Rocket', name: 'Rocket', bnName: 'Rocket', gateway: 'rocket' as GatewayId, defaultType: 'Payment (Manual)', icon: Smartphone },
	{ id: 'SSL Commerz', name: 'SSL Commerz', bnName: 'SSL Commerz', gateway: 'sslcommerz' as GatewayId, defaultType: 'Automated Gateway (API)', icon: CreditCard },
	{ id: 'AamarPay', name: 'AamarPay', bnName: 'AamarPay', gateway: null, defaultType: 'Automated Gateway (API)', icon: CreditCard },
	{ id: 'Upay', name: 'Upay', bnName: 'Upay', gateway: null, defaultType: 'Payment (Manual)', icon: Smartphone },
	{ id: 'Cash On Delivery', name: 'Cash On Delivery', bnName: 'Cash On Delivery', gateway: 'cod' as GatewayId, defaultType: 'Payment (Manual)', icon: Banknote }
] as const;

export const WALLET_PROVIDER = 'KAZI Wallet';

export function providerIcon(provider: string) {
	if (provider === WALLET_PROVIDER) return Wallet;
	return PROVIDER_OPTIONS.find((p) => p.name === provider)?.icon ?? Smartphone;
}

export const PAYMENT_TYPE_OPTIONS = [
	{ id: 'Sent Money (Manual)', key: 'pm_type_manual_sent' },
	{ id: 'Payment (Manual)', key: 'pm_type_manual_pay' },
	{ id: 'Automated Gateway (API)', key: 'pm_type_api' }
] as const;

// Which fields must be present before a gateway can go live.
export const REQUIRED_CREDENTIALS: Record<string, { plain: string[]; secret: string[] }> = {
	sslcommerz: { plain: ['store_id'], secret: ['store_pass'] },
	bkash: { plain: [], secret: ['app_key', 'app_secret'] },
	nagad: { plain: ['merchant_id'], secret: ['private_key'] }
};

export const BASE_URL_HINTS: Record<string, { sandbox: string; live: string }> = {
	sslcommerz: { sandbox: 'https://sandbox.sslcommerz.com', live: 'https://securepay.sslcommerz.com' },
	bkash: { sandbox: 'https://tokenized.sandbox.bka.sh/v1.2.0-beta', live: 'https://tokenized.pay.bka.sh/v1.2.0-beta' }
};

// Data templates customers see at checkout (content, not UI chrome); copied verbatim from the previous page.
export const DEFAULT_INSTRUCTIONS: Record<string, string> = {
	Bkash: `1. Dial *247# from your mobile or open the bKash app.
2. Select Make Payment from the menu.
3. Enter our bKash number: 01790081623
4. Enter the amount: [Amount]
5. Enter Reference: [Order ID / Invoice Number / Your Name]
6. Confirm the transaction with your bKash PIN.
7. After a successful payment, you will receive a confirmation SMS from bKash.
8. Your payment will be confirmed within 6-12 hours.`,
	Nagad: `1. Dial *167# from your mobile or open the Nagad app.
2. Select Merchant Pay from the menu.
3. Enter our Nagad merchant number: 01XXXXXXXXX
4. Enter the amount: [Amount]
5. Enter your [Order ID] in the reference field.
6. Complete the transaction with your Nagad PIN and submit the TrxID.
7. Your order will be confirmed promptly after payment verification.`,
	Rocket: `1. Open your Rocket app or dial *322#.
2. Select Merchant Pay and enter the biller code or choose Send Money.
3. Our Rocket number: 01XXXXXXXXX-X
4. Enter your Order ID as reference and complete the transaction with your PIN.
5. Save the TrxID and enter it in the form.`,
	'Cash On Delivery': `Pay in cash to the delivery rider when your order arrives.
Please inform the delivery rider in advance if you need change for large notes.`,
	'SSL Commerz': `Secure instant payment via Visa, Mastercard, Amex, NexusPay, and all Bangladeshi mobile banking and internet banking channels.`
};

export const INSTRUCTION_TAGS = ['[Amount]', '[Order ID]'];
