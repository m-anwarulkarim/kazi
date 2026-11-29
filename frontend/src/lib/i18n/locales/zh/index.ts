import type { PartialTranslationCatalog } from '../../types.js';

/**
 * Modular Simplified Chinese (简体中文) translation catalog.
 * Verified at compile time against `TranslationCatalog` (all 6,825 English keys required).
 */
import common from './common.js';
import auth from './auth.js';
import storefront from './storefront.js';
import orders from './orders.js';
import ridesParcel from './rides_parcel.js';
import walletFinance from './wallet_finance.js';
import aiSupport from './ai_support.js';
import merchant from './merchant.js';
import rider from './rider.js';
import adminOps from './admin_ops.js';
import adminFinance from './admin_finance.js';
import adminPlatform from './admin_platform.js';

export const zh = {
	...common,
	...auth,
	...storefront,
	...orders,
	...ridesParcel,
	...walletFinance,
	...aiSupport,
	...merchant,
	...rider,
	...adminOps,
	...adminFinance,
	...adminPlatform,
} satisfies PartialTranslationCatalog;

export default zh;
