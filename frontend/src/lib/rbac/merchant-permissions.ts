import type { PermissionAction } from './matcher';

export interface MerchantPermissionModule {
	key: string;
	label: string;
	group: string;
	actions: PermissionAction[];
	routePrefixes: string[];
	verticals?: ('food' | 'pharmacy' | 'grocery' | 'retail')[]; // omit = all verticals
}

export const MERCHANT_PERMISSION_MODULES: MerchantPermissionModule[] = [
	{
		key: 'dashboard',
		label: 'Live Dashboard',
		group: 'Live Operations',
		actions: ['view'],
		routePrefixes: ['/merchant']
	},
	{
		key: 'kds',
		label: 'Kitchen Display (KDS)',
		group: 'Live Operations',
		actions: ['view', 'edit'],
		routePrefixes: ['/merchant/kds'],
		verticals: ['food']
	},
	{
		key: 'orders',
		label: 'Orders & Order History',
		group: 'Live Operations',
		actions: ['view', 'edit', 'approve'],
		routePrefixes: ['/merchant/orders']
	},
	{
		key: 'deliveries',
		label: 'Deliveries & Book Rider',
		group: 'Live Operations',
		actions: ['view', 'create', 'edit'],
		routePrefixes: ['/merchant/deliveries', '/merchant/book-rider', '/merchant/rider-booking']
	},
	{
		key: 'prescription_vault',
		label: 'Prescription Vault (RX)',
		group: 'Live Operations',
		actions: ['view', 'create', 'edit', 'approve'],
		routePrefixes: ['/merchant/prescription-vault'],
		verticals: ['pharmacy']
	},
	{
		key: 'menu',
		label: 'Menu & Catalog',
		group: 'Catalog & Stock',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/merchant/menu']
	},
	{
		key: 'inventory',
		label: 'Inventory & Stock',
		group: 'Catalog & Stock',
		actions: ['view', 'create', 'edit'],
		routePrefixes: ['/merchant/inventory']
	},
	{
		key: 'reservations',
		label: 'Dine-In & Table QR',
		group: 'Dine-In',
		actions: ['view', 'create', 'edit', 'approve'],
		routePrefixes: ['/merchant/reservations'],
		verticals: ['food']
	},
	{
		key: 'floor_live',
		label: 'Live Floor Monitor',
		group: 'Dine-In',
		actions: ['view', 'edit'],
		routePrefixes: ['/merchant/floor-live'],
		verticals: ['food']
	},
	{
		key: 'floor_plan',
		label: 'Floor Plan & Tables',
		group: 'Dine-In',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/merchant/floor-plan'],
		verticals: ['food']
	},
	{
		key: 'returns',
		label: 'Returns & Refunds',
		group: 'Live Operations',
		actions: ['view', 'edit', 'approve'],
		routePrefixes: ['/merchant/returns']
	},
	{
		key: 'subscriptions',
		label: 'Subscription Boxes',
		group: 'Live Operations',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/merchant/subscriptions']
	},
	{
		key: 'reels',
		label: 'Reels & Live Video',
		group: 'Marketing & AI',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/merchant/reels']
	},
	{
		key: 'ads',
		label: 'Sponsored Ads',
		group: 'Marketing & AI',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/merchant/ads']
	},
	{
		key: 'pricing_ai',
		label: 'AI Pricing & Waste',
		group: 'Marketing & AI',
		actions: ['view', 'edit'],
		routePrefixes: ['/merchant/pricing-ai']
	},
	{
		key: 'copilot',
		label: 'AI Copilot',
		group: 'Marketing & AI',
		actions: ['view', 'create'],
		routePrefixes: ['/merchant/ai-copilot', '/merchant/copilot']
	},
	{
		key: 'promotions',
		label: 'Promotions & Offers',
		group: 'Marketing & AI',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/merchant/promotions']
	},
	{
		key: 'analytics',
		label: 'Analytics & Reports',
		group: 'Finance & Analytics',
		actions: ['view'],
		routePrefixes: ['/merchant/analytics']
	},
	{
		key: 'payouts',
		label: 'Payouts & Balance',
		group: 'Finance & Analytics',
		actions: ['view', 'create'],
		routePrefixes: ['/merchant/payouts']
	},
	{
		key: 'reviews',
		label: 'Customer Reviews',
		group: 'Store Management',
		actions: ['view', 'edit'],
		routePrefixes: ['/merchant/reviews']
	},
	{
		key: 'staff',
		label: 'Staff & Permissions',
		group: 'Store Management',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/merchant/staff']
	},
	{
		key: 'import_export',
		label: 'Import & Export',
		group: 'Store Management',
		actions: ['view', 'create'],
		routePrefixes: ['/merchant/import-export']
	},
	{
		key: 'global_shipping',
		label: 'Global Shipping',
		group: 'Store Management',
		actions: ['view', 'edit'],
		routePrefixes: ['/merchant/global-shipping']
	},
	{
		key: 'settings',
		label: 'Store Settings',
		group: 'Store Management',
		actions: ['view', 'edit'],
		routePrefixes: ['/merchant/settings']
	},
	{
		key: 'support',
		label: 'Partner Support',
		group: 'Store Management',
		actions: ['view', 'create'],
		routePrefixes: ['/merchant/support']
	},
	{
		key: 'tutorials',
		label: 'Video Academy',
		group: 'Store Management',
		actions: ['view'],
		routePrefixes: ['/merchant/tutorials', '/merchant/academy']
	},
	{
		key: 'onboarding',
		label: 'Onboarding Profile',
		group: 'Store Management',
		actions: ['view', 'edit'],
		routePrefixes: ['/merchant/onboarding']
	}
];

export interface MerchantRolePreset {
	role: string;
	label: string;
	description: string;
	permissions: string[];
}

export function detectMerchantVertical(
	businessType?: string | null,
	serviceSlugs?: string[] | null
): 'food' | 'pharmacy' | 'grocery' | 'retail' {
	const slugs = [businessType || '', ...(serviceSlugs || [])].map((s) => s.toLowerCase());
	if (slugs.some((s) => s.includes('pharm') || s.includes('health') || s.includes('med'))) {
		return 'pharmacy';
	}
	if (slugs.some((s) => s.includes('groc') || s.includes('mart') || s.includes('super'))) {
		return 'grocery';
	}
	if (slugs.some((s) => s.includes('retail') || s.includes('fashion') || s.includes('electr') || s.includes('shop'))) {
		return 'retail';
	}
	return 'food';
}

export function getMerchantRolePresets(
	businessType?: string | null,
	serviceSlugs?: string[] | null
): MerchantRolePreset[] {
	const vertical = detectMerchantVertical(businessType, serviceSlugs);

	const managerBase: MerchantRolePreset = {
		role: 'manager',
		label: 'Store Manager',
		description: 'Full day-to-day operations, catalog, inventory, marketing, and staff oversight',
		permissions: [
			'dashboard.view',
			'orders.*',
			'deliveries.*',
			'menu.*',
			'inventory.*',
			'returns.*',
			'promotions.*',
			'ads.*',
			'analytics.view',
			'payouts.view',
			'reviews.*',
			'staff.view',
			'staff.create',
			'staff.edit',
			'import_export.*',
			'settings.view',
			'support.*',
			'tutorials.view',
			...(vertical === 'food' ? ['kds.*', 'reservations.*', 'floor_live.*', 'floor_plan.*'] : []),
			...(vertical === 'pharmacy' ? ['prescription_vault.*'] : [])
		]
	};

	const cashierBase: MerchantRolePreset = {
		role: 'cashier',
		label: 'Cashier',
		description: 'Order processing, billing, rider dispatch, returns, and payout overview',
		permissions: [
			'dashboard.view',
			'orders.view',
			'orders.edit',
			'deliveries.view',
			'deliveries.create',
			'menu.view',
			'inventory.view',
			'returns.view',
			'payouts.view',
			'support.view',
			'tutorials.view',
			...(vertical === 'food' ? ['kds.view'] : [])
		]
	};

	if (vertical === 'pharmacy') {
		return [
			managerBase,
			{
				role: 'pharmacist',
				label: 'Pharmacist',
				description: 'Verify & approve prescriptions, manage medicine catalog, stock, and orders',
				permissions: [
					'dashboard.view',
					'orders.view',
					'orders.edit',
					'orders.approve',
					'prescription_vault.*',
					'menu.*',
					'inventory.*',
					'returns.view',
					'returns.approve',
					'support.view',
					'tutorials.view'
				]
			},
			{
				role: 'dispense',
				label: 'Dispense Staff',
				description: 'Prepare prescriptions, pack medicine orders, and update stock levels',
				permissions: [
					'dashboard.view',
					'orders.view',
					'orders.edit',
					'prescription_vault.view',
					'prescription_vault.edit',
					'menu.view',
					'inventory.view',
					'inventory.edit',
					'support.view',
					'tutorials.view'
				]
			},
			cashierBase
		];
	}

	if (vertical === 'grocery' || vertical === 'retail') {
		return [
			managerBase,
			cashierBase,
			{
				role: 'packer',
				label: 'Packer / Inventory Staff',
				description: 'Pick & pack incoming orders, dispatch riders, and update stock counts',
				permissions: [
					'dashboard.view',
					'orders.view',
					'orders.edit',
					'deliveries.view',
					'deliveries.create',
					'menu.view',
					'inventory.view',
					'inventory.edit',
					'support.view',
					'tutorials.view'
				]
			},
			{
				role: 'staff',
				label: 'General Staff',
				description: 'Read-only access to orders, catalog, and support',
				permissions: ['dashboard.view', 'orders.view', 'menu.view', 'support.view', 'tutorials.view']
			}
		];
	}

	// Default: Food / Restaurant
	return [
		managerBase,
		cashierBase,
		{
			role: 'kitchen',
			label: 'Kitchen / Prep Staff',
			description: 'Live KDS board, prep-time updates, active orders, and stock availability',
			permissions: [
				'dashboard.view',
				'kds.view',
				'kds.edit',
				'orders.view',
				'orders.edit',
				'menu.view',
				'inventory.view',
				'support.view',
				'tutorials.view'
			]
		},
		{
			role: 'waiter',
			label: 'Floor / Waiter Staff',
			description: 'Table reservations, live floor monitor, and dine-in orders',
			permissions: [
				'dashboard.view',
				'orders.view',
				'orders.edit',
				'reservations.view',
				'reservations.edit',
				'floor_live.view',
				'floor_live.edit',
				'menu.view',
				'tutorials.view'
			]
		}
	];
}

export function getMerchantPermissionForPath(pathname: string): string | null {
	const p = pathname.replace(/\/+$/, '') || '/merchant';
	if (p === '/merchant/login' || p.startsWith('/merchant/register')) return null;
	if (p === '/merchant') return 'dashboard.view';

	let bestMatch: { prefixLen: number; perm: string } | null = null;
	for (const mod of MERCHANT_PERMISSION_MODULES) {
		for (const prefix of mod.routePrefixes) {
			if (prefix === '/merchant') continue;
			if (p === prefix || p.startsWith(prefix + '/')) {
				if (!bestMatch || prefix.length > bestMatch.prefixLen) {
					bestMatch = { prefixLen: prefix.length, perm: `${mod.key}.view` };
				}
			}
		}
	}
	return bestMatch ? bestMatch.perm : null;
}
