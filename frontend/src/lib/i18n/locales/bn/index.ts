import type { PartialTranslationCatalog } from '../../types.js';

/**
 * Modular Bengali translation catalog.
 * Verified at compile time against `TranslationCatalog` (all English keys required).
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
import uiStrings from './ui_strings.js';

export const bn = {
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
	...uiStrings,
} satisfies PartialTranslationCatalog;

export default bn;
