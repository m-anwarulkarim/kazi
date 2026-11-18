import { api } from '$lib/api';

declare global {
	interface Window {
		fbq?: (...args: any[]) => void;
		_fbq?: any;
		ttq?: any;
		TiktokAnalyticsObject?: string;
		dataLayer?: any[];
		gtag?: (...args: any[]) => void;
	}
}

interface PixelConfig {
	fbEnabled: boolean;
	fbPixelId: string;
	fbCapiEnabled: boolean;
	fbTrackPurchase: boolean;
	ttEnabled: boolean;
	ttPixelId: string;
	ttEventsApiEnabled: boolean;
	gtmEnabled: boolean;
	gtmId: string;
	ga4Enabled: boolean;
	ga4Id: string;
	ecommerceDataLayer: boolean;
	fbDomainToken: string;
	googleVerifyCode: string;
}

const defaultConfig: PixelConfig = {
	fbEnabled: false,
	fbPixelId: '',
	fbCapiEnabled: false,
	fbTrackPurchase: true,
	ttEnabled: false,
	ttPixelId: '',
	ttEventsApiEnabled: false,
	gtmEnabled: false,
	gtmId: '',
	ga4Enabled: false,
	ga4Id: '',
	ecommerceDataLayer: true,
	fbDomainToken: '',
	googleVerifyCode: ''
};

let cfg: PixelConfig = { ...defaultConfig };
let initialized = false;
let initializing: Promise<void> | null = null;
let lastTrackedPath = '';
let lastFirstPartyPath = '';

function getOrCreateSessionId(): string {
	if (typeof window === 'undefined') return '';
	try {
		let sid = sessionStorage.getItem('kazi_sid');
		if (!sid) {
			sid = `s_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 10)}`;
			sessionStorage.setItem('kazi_sid', sid);
		}
		return sid;
	} catch {
		return `s_${Date.now().toString(36)}`;
	}
}

function sendFirstPartyAnalytics(eventType: 'PAGEVIEW' | 'VIEW_CONTENT' | 'ADD_TO_CART' | 'INITIATE_CHECKOUT' | 'PURCHASE', pathOverride?: string, pathName?: string) {
	if (typeof window === 'undefined') return;
	const path = pathOverride || `${window.location.pathname}${window.location.search}`;
	if (path.startsWith('/admin') || path.startsWith('/merchant') || path.startsWith('/rider')) return;

	if (eventType === 'PAGEVIEW') {
		if (path === lastFirstPartyPath) return;
		lastFirstPartyPath = path;
	}

	const payload = {
		session_id: getOrCreateSessionId(),
		path_url: path,
		path_name: pathName || (typeof document !== 'undefined' ? document.title.split('|')[0].trim() : ''),
		event_type: eventType,
		referrer: typeof document !== 'undefined' ? document.referrer || '' : ''
	};

	fetch('/api/v1/analytics/track', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(payload),
		keepalive: true
	}).catch(() => {});
}

function readCookie(name: string): string {
	if (typeof document === 'undefined') return '';
	const match = document.cookie.match(new RegExp('(?:^|; )' + name + '=([^;]*)'));
	return match ? decodeURIComponent(match[1]) : '';
}

function generateEventId(prefix: string): string {
	const rand = Math.random().toString(36).slice(2, 10);
	return `${prefix}_${Date.now()}_${rand}`;
}

function upsertMetaTag(name: string, content: string) {
	if (typeof document === 'undefined' || !content) return;
	let el = document.querySelector(`meta[name="${name}"]`) as HTMLMetaElement | null;
	if (!el) {
		el = document.createElement('meta');
		el.name = name;
		document.head.appendChild(el);
	}
	el.content = content;
}

function injectMetaPixel(pixelId: string) {
	if (typeof window === 'undefined' || !pixelId) return;
	if (document.getElementById('kazi-meta-pixel')) return;

	const f: any = window;
	if (!f.fbq) {
		const n: any = function (...args: any[]) {
			if (n.callMethod) {
				n.callMethod.apply(n, args);
			} else {
				n.queue.push(args);
			}
		};
		if (!f._fbq) f._fbq = n;
		n.push = n;
		n.loaded = true;
		n.version = '2.0';
		n.queue = [];
		f.fbq = n;

		const script = document.createElement('script');
		script.id = 'kazi-meta-pixel';
		script.async = true;
		script.src = 'https://connect.facebook.net/en_US/fbevents.js';
		document.head.appendChild(script);
	}

	window.fbq?.('init', pixelId);
	const evId = generateEventId('pv');
	window.fbq?.('track', 'PageView', {}, { eventID: evId });
	lastTrackedPath = window.location.pathname;
	sendServerEvent({ event_name: 'PageView', event_id: evId });
}

function injectTikTokPixel(pixelId: string) {
	if (typeof window === 'undefined' || !pixelId) return;
	if (document.getElementById('kazi-tiktok-pixel')) return;

	const w: any = window;
	w.TiktokAnalyticsObject = 'ttq';
	const ttq: any = (w.ttq = w.ttq || []);
	ttq.methods = [
		'page',
		'track',
		'identify',
		'instances',
		'debug',
		'on',
		'off',
		'once',
		'ready',
		'alias',
		'group',
		'enableCookie',
		'disableCookie'
	];
	ttq.setAndDefer = function (t: any, e: string) {
		t[e] = function (...args: any[]) {
			t.push([e, ...args]);
		};
	};
	for (let i = 0; i < ttq.methods.length; i++) {
		ttq.setAndDefer(ttq, ttq.methods[i]);
	}
	ttq.load = function (id: string) {
		const script = document.createElement('script');
		script.id = 'kazi-tiktok-pixel';
		script.type = 'text/javascript';
		script.async = true;
		script.src = `https://analytics.tiktok.com/i18n/pixel/events.js?sdkid=${encodeURIComponent(id)}&lib=ttq`;
		document.head.appendChild(script);
	};

	ttq.load(pixelId);
	ttq.page();
}

function injectGTM(containerId: string) {
	if (typeof window === 'undefined' || !containerId) return;
	if (document.getElementById('kazi-gtm-script')) return;

	window.dataLayer = window.dataLayer || [];
	window.dataLayer.push({ 'gtm.start': new Date().getTime(), event: 'gtm.js' });

	const script = document.createElement('script');
	script.id = 'kazi-gtm-script';
	script.async = true;
	script.src = `https://www.googletagmanager.com/gtm.js?id=${encodeURIComponent(containerId)}`;
	document.head.appendChild(script);
}

function injectGA4(measurementId: string) {
	if (typeof window === 'undefined' || !measurementId) return;
	if (document.getElementById('kazi-ga4-script')) return;

	window.dataLayer = window.dataLayer || [];
	if (!window.gtag) {
		window.gtag = function (...args: any[]) {
			window.dataLayer?.push(args);
		};
	}

	const script = document.createElement('script');
	script.id = 'kazi-ga4-script';
	script.async = true;
	script.src = `https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(measurementId)}`;
	document.head.appendChild(script);

	window.gtag('js', new Date());
	window.gtag('config', measurementId);
}

function sendServerEvent(payload: {
	event_name: string;
	event_id: string;
	value?: number;
	currency?: string;
	content_ids?: string[];
	content_name?: string;
	content_type?: string;
	num_items?: number;
	search_string?: string;
	email?: string;
	phone?: string;
}) {
	if (typeof window === 'undefined') return;
	if (!cfg.fbCapiEnabled && !cfg.ttEventsApiEnabled) return;

	const body = {
		...payload,
		currency: payload.currency || 'BDT',
		event_source_url: window.location.href,
		fbp: readCookie('_fbp'),
		fbc: readCookie('_fbc')
	};

	fetch('/api/v1/tracking/event', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body),
		keepalive: true
	}).catch(() => {});
}

async function init() {
	if (typeof window === 'undefined') return;
	if (initialized) return;
	if (initializing) return initializing;

	initializing = (async () => {
		try {
			const res = await api.get<Record<string, Record<string, any>>>('/settings/public');
			if (!res.success || !res.data) return;

			const fb = res.data['facebook-pixel'] || {};
			const tt = res.data['tiktok-pixel'] || {};
			const tm = res.data['tag-manager'] || {};
			const fd = res.data['facebook-domain'] || {};
			const sc = res.data['search-console'] || {};

			cfg = {
				fbEnabled: Boolean(fb.enabled),
				fbPixelId: String(fb.pixel_id || '').trim(),
				fbCapiEnabled: Boolean(fb.capi_enabled),
				fbTrackPurchase: fb.track_purchase !== false,
				ttEnabled: Boolean(tt.enabled),
				ttPixelId: String(tt.pixel_id || '').trim(),
				ttEventsApiEnabled: Boolean(tt.events_api_enabled),
				gtmEnabled: Boolean(tm.gtm_enabled),
				gtmId: String(tm.gtm_container_id || '').trim(),
				ga4Enabled: Boolean(tm.ga4_enabled),
				ga4Id: String(tm.ga4_measurement_id || '').trim(),
				ecommerceDataLayer: tm.ecommerce_datalayer !== false,
				fbDomainToken: String(fd.verification_token || '').trim(),
				googleVerifyCode: String(sc.verification_code || '').trim()
			};

			if (cfg.fbDomainToken) {
				upsertMetaTag('facebook-domain-verification', cfg.fbDomainToken);
			}
			if (cfg.googleVerifyCode) {
				upsertMetaTag('google-site-verification', cfg.googleVerifyCode);
			}

			if (cfg.fbEnabled && cfg.fbPixelId) {
				injectMetaPixel(cfg.fbPixelId);
			}
			if (cfg.ttEnabled && cfg.ttPixelId) {
				injectTikTokPixel(cfg.ttPixelId);
			}
			if (cfg.gtmEnabled && cfg.gtmId) {
				injectGTM(cfg.gtmId);
			}
			if (cfg.ga4Enabled && cfg.ga4Id) {
				injectGA4(cfg.ga4Id);
			}

			initialized = true;
		} catch {
			// silent fail — never break storefront UX
		} finally {
			initializing = null;
		}
	})();

	return initializing;
}

function trackPageView(path?: string) {
	if (typeof window === 'undefined') return;
	const currentPath = path || `${window.location.pathname}${window.location.search}`;
	sendFirstPartyAnalytics('PAGEVIEW', currentPath);

	if (!initialized) return;
	if (currentPath === lastTrackedPath) return;
	lastTrackedPath = currentPath;

	const evId = generateEventId('pv');
	if (cfg.fbEnabled && window.fbq) {
		window.fbq('track', 'PageView', {}, { eventID: evId });
	}
	if (cfg.ttEnabled && window.ttq) {
		window.ttq.page();
	}
	if (cfg.ga4Enabled && window.gtag && cfg.ga4Id) {
		window.gtag('config', cfg.ga4Id, { page_path: currentPath });
	}
	sendServerEvent({ event_name: 'PageView', event_id: evId });
}

function trackViewContent(item: { id: string; name: string; category?: string; price?: number }) {
	if (typeof window === 'undefined') return;
	sendFirstPartyAnalytics('VIEW_CONTENT', undefined, item.name);
	const evId = generateEventId('vc');
	const val = item.price ?? 0;

	if (cfg.fbEnabled && window.fbq) {
		window.fbq(
			'track',
			'ViewContent',
			{
				content_ids: [item.id],
				content_name: item.name,
				content_category: item.category || 'food',
				content_type: 'product',
				value: val,
				currency: 'BDT'
			},
			{ eventID: evId }
		);
	}
	if (cfg.ttEnabled && window.ttq) {
		window.ttq.track('ViewContent', {
			content_id: item.id,
			content_name: item.name,
			value: val,
			currency: 'BDT'
		});
	}
	if (cfg.ecommerceDataLayer && window.dataLayer) {
		window.dataLayer.push({
			event: 'view_item',
			ecommerce: {
				currency: 'BDT',
				value: val,
				items: [{ item_id: item.id, item_name: item.name, price: val }]
			}
		});
	}
	sendServerEvent({
		event_name: 'ViewContent',
		event_id: evId,
		content_ids: [item.id],
		content_name: item.name,
		value: val
	});
}

function trackAddToCart(item: {
	id: string;
	name: string;
	price: number;
	quantity?: number;
	restaurantName?: string;
}) {
	if (typeof window === 'undefined') return;
	sendFirstPartyAnalytics('ADD_TO_CART', undefined, item.name);
	if (!cfg.fbTrackPurchase) return;
	const qty = item.quantity ?? 1;
	const val = item.price * qty;
	const evId = generateEventId('atc');

	if (cfg.fbEnabled && window.fbq) {
		window.fbq(
			'track',
			'AddToCart',
			{
				content_ids: [item.id],
				content_name: item.name,
				content_type: 'product',
				value: val,
				currency: 'BDT',
				num_items: qty
			},
			{ eventID: evId }
		);
	}
	if (cfg.ttEnabled && window.ttq) {
		window.ttq.track('AddToCart', {
			content_id: item.id,
			content_name: item.name,
			quantity: qty,
			value: val,
			currency: 'BDT'
		});
	}
	if (cfg.ecommerceDataLayer && window.dataLayer) {
		window.dataLayer.push({
			event: 'add_to_cart',
			ecommerce: {
				currency: 'BDT',
				value: val,
				items: [
					{
						item_id: item.id,
						item_name: item.name,
						item_brand: item.restaurantName || 'KAZI',
						price: item.price,
						quantity: qty
					}
				]
			}
		});
	}
	sendServerEvent({
		event_name: 'AddToCart',
		event_id: evId,
		content_ids: [item.id],
		content_name: item.name,
		value: val,
		num_items: qty
	});
}

function trackInitiateCheckout(params: {
	items: Array<{ id: string; name: string; price: number; quantity: number }>;
	total: number;
}) {
	if (typeof window === 'undefined' || params.items.length === 0) return;
	sendFirstPartyAnalytics('INITIATE_CHECKOUT', '/cart', 'Checkout');
	const evId = generateEventId('ic');
	const ids = params.items.map((i) => i.id);
	const numItems = params.items.reduce((s, i) => s + i.quantity, 0);

	if (cfg.fbEnabled && window.fbq) {
		window.fbq(
			'track',
			'InitiateCheckout',
			{
				content_ids: ids,
				content_type: 'product',
				value: params.total,
				currency: 'BDT',
				num_items: numItems
			},
			{ eventID: evId }
		);
	}
	if (cfg.ttEnabled && window.ttq) {
		window.ttq.track('InitiateCheckout', {
			value: params.total,
			currency: 'BDT'
		});
	}
	if (cfg.ecommerceDataLayer && window.dataLayer) {
		window.dataLayer.push({
			event: 'begin_checkout',
			ecommerce: {
				currency: 'BDT',
				value: params.total,
				items: params.items.map((i) => ({
					item_id: i.id,
					item_name: i.name,
					price: i.price,
					quantity: i.quantity
				}))
			}
		});
	}
	sendServerEvent({
		event_name: 'InitiateCheckout',
		event_id: evId,
		content_ids: ids,
		value: params.total,
		num_items: numItems
	});
}

function trackPurchase(params: {
	orderId: string;
	orderNumber?: string;
	total: number;
	items: Array<{ id: string; name: string; price: number; quantity: number }>;
	email?: string;
	phone?: string;
}) {
	if (typeof window === 'undefined') return;
	sendFirstPartyAnalytics('PURCHASE', undefined, params.orderNumber || params.orderId);
	if (!cfg.fbTrackPurchase) return;
	const evId = `purchase_${params.orderId}`;
	const ids = params.items.map((i) => i.id);
	const numItems = params.items.reduce((s, i) => s + i.quantity, 0);

	if (cfg.fbEnabled && window.fbq) {
		window.fbq(
			'track',
			'Purchase',
			{
				content_ids: ids,
				content_type: 'product',
				value: params.total,
				currency: 'BDT',
				num_items: numItems,
				order_id: params.orderNumber || params.orderId
			},
			{ eventID: evId }
		);
	}
	if (cfg.ttEnabled && window.ttq) {
		window.ttq.track('CompletePayment', {
			value: params.total,
			currency: 'BDT',
			content_type: 'product'
		});
	}
	if (cfg.ecommerceDataLayer && window.dataLayer) {
		window.dataLayer.push({
			event: 'purchase',
			ecommerce: {
				transaction_id: params.orderNumber || params.orderId,
				currency: 'BDT',
				value: params.total,
				items: params.items.map((i) => ({
					item_id: i.id,
					item_name: i.name,
					price: i.price,
					quantity: i.quantity
				}))
			}
		});
	}
	sendServerEvent({
		event_name: 'Purchase',
		event_id: evId,
		content_ids: ids,
		content_name: params.orderNumber || params.orderId,
		value: params.total,
		num_items: numItems,
		email: params.email,
		phone: params.phone
	});
}

function trackSearch(searchString: string) {
	if (typeof window === 'undefined' || !searchString.trim()) return;
	const q = searchString.trim();
	const evId = generateEventId('search');

	if (cfg.fbEnabled && window.fbq) {
		window.fbq('track', 'Search', { search_string: q }, { eventID: evId });
	}
	if (cfg.ttEnabled && window.ttq) {
		window.ttq.track('Search', { query: q });
	}
	if (cfg.ecommerceDataLayer && window.dataLayer) {
		window.dataLayer.push({ event: 'search', search_term: q });
	}
	sendServerEvent({
		event_name: 'Search',
		event_id: evId,
		search_string: q
	});
}

export const pixel = {
	init,
	trackPageView,
	trackViewContent,
	trackAddToCart,
	trackInitiateCheckout,
	trackPurchase,
	trackSearch
};
