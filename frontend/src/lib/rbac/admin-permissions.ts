import type { PermissionAction } from './matcher';

export interface AdminPermissionModule {
	key: string;
	label: string;
	group: string;
	actions: PermissionAction[];
	routePrefixes: string[];
}

export const ADMIN_PERMISSION_MODULES: AdminPermissionModule[] = [
	{
		key: 'dashboard',
		label: 'Overview & Activity',
		group: 'Core',
		actions: ['view'],
		routePrefixes: ['/admin', '/admin/my-activity', '/admin/activity', '/admin/visitors', '/admin/bot-activity']
	},
	{
		key: 'orders',
		label: 'Orders & Bookings',
		group: 'Core',
		actions: ['view', 'create', 'edit', 'delete', 'approve'],
		routePrefixes: ['/admin/orders', '/admin/group-orders', '/admin/bookings']
	},
	{
		key: 'riders',
		label: 'Riders, Fleet & Zones',
		group: 'Operations',
		actions: ['view', 'create', 'edit', 'delete', 'approve'],
		routePrefixes: [
			'/admin/riders',
			'/admin/rider-applications',
			'/admin/fleet',
			'/admin/zones',
			'/admin/shifts',
			'/admin/rider-incentives',
			'/admin/ride-penalties'
		]
	},
	{
		key: 'operations',
		label: 'Dispatch, Courier & Shipping',
		group: 'Operations',
		actions: ['view', 'create', 'edit', 'delete', 'approve'],
		routePrefixes: [
			'/admin/dispatch',
			'/admin/smart-triggers',
			'/admin/courier-hub',
			'/admin/kids-rides',
			'/admin/global-shipping',
			'/admin/call-center',
			'/admin/verticals'
		]
	},
	{
		key: 'merchants',
		label: 'Merchants & Stores',
		group: 'Catalog & Stores',
		actions: ['view', 'create', 'edit', 'delete', 'approve', 'manage_panel'],
		routePrefixes: [
			'/admin/stores',
			'/admin/merchant-applications',
			'/admin/merchant-changes',
			'/admin/business-types',
			'/admin/commission-rules',
			'/admin/reviews'
		]
	},
	{
		key: 'catalog',
		label: 'Products, Categories & Discovery',
		group: 'Catalog & Stores',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/admin/catalog']
	},
	{
		key: 'platform',
		label: 'Platform Setup & Countries',
		group: 'Platform',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: [
			'/admin/countries',
			'/admin/verticals-tree',
			'/admin/services',
			'/admin/home-sections',
			'/admin/feature-management'
		]
	},
	{
		key: 'promotions',
		label: 'Ads, Campaigns & Loyalty',
		group: 'Growth & Marketing',
		actions: ['view', 'create', 'edit', 'delete', 'approve'],
		routePrefixes: ['/admin/ads', '/admin/campaigns', '/admin/referrals', '/admin/loyalty']
	},
	{
		key: 'marketing',
		label: 'Content, Reels & Gallery',
		group: 'Growth & Marketing',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/admin/subscriptions', '/admin/reels', '/admin/ecosystem', '/admin/gallery', '/admin/blog-posts']
	},
	{
		key: 'users',
		label: 'Customers & KYC',
		group: 'Users & Support',
		actions: ['view', 'edit', 'delete', 'approve'],
		routePrefixes: ['/admin/customers', '/admin/kyc']
	},
	{
		key: 'support',
		label: 'Support Tickets',
		group: 'Users & Support',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/admin/support-tickets', '/admin/live-chat']
	},
	{
		key: 'refunds',
		label: 'Refund Claims',
		group: 'Users & Support',
		actions: ['view', 'create', 'edit', 'approve'],
		routePrefixes: ['/admin/refund-claims']
	},
	{
		key: 'approvals',
		label: 'Approval Workflows',
		group: 'Users & Support',
		actions: ['view', 'create', 'approve'],
		routePrefixes: ['/admin/approvals']
	},
	{
		key: 'finance',
		label: 'Finance, P&L & Cash Deposits',
		group: 'Finance & Analytics',
		actions: ['view', 'create', 'edit', 'approve'],
		routePrefixes: ['/admin/finance']
	},
	{
		key: 'analytics',
		label: 'Analytics, AI & Pricing Engine',
		group: 'Finance & Analytics',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: [
			'/admin/ai-governance',
			'/admin/analytics',
			'/admin/anomaly-alerts',
			'/admin/surge-pricing',
			'/admin/pricing-engine',
			'/admin/profitability'
		]
	},
	{
		key: 'admin.roles',
		label: 'Admin Team & Roles (RBAC)',
		group: 'System & Security',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/admin/roles']
	},
	{
		key: 'security',
		label: 'Security, IP Block & Fraud',
		group: 'System & Security',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/admin/security']
	},
	{
		key: 'admin.audit',
		label: 'Audit Logs & Archive',
		group: 'System & Security',
		actions: ['view'],
		routePrefixes: ['/admin/audit-logs', '/admin/archive']
	},
	{
		key: 'settings',
		label: 'Platform Settings & Import/Export',
		group: 'System & Security',
		actions: ['view', 'create', 'edit', 'delete'],
		routePrefixes: ['/admin/settings', '/admin/localization', '/admin/import-export', '/admin/tutorials']
	}
];

export interface AdminRolePreset {
	key: string;
	label: string;
	description: string;
	tokens: string[];
}

export const ADMIN_ROLE_PRESETS: AdminRolePreset[] = [
	{
		key: 'super_admin',
		label: 'Super Admin',
		description: 'Unrestricted platform-wide access',
		tokens: ['*']
	},
	{
		key: 'country_manager',
		label: 'Country Manager',
		description: 'Full operational control inside assigned countries',
		tokens: [
			'dashboard.view',
			'orders.*',
			'riders.*',
			'merchants.*',
			'catalog.*',
			'promotions.*',
			'operations.*',
			'marketing.*',
			'users.*',
			'support.*',
			'refunds.*',
			'finance.view',
			'analytics.*'
		]
	},
	{
		key: 'operations',
		label: 'Operations & Dispatch',
		description: 'Orders, live dispatch, riders, zones, and shifts',
		tokens: [
			'dashboard.view',
			'orders.view',
			'orders.edit',
			'orders.approve',
			'riders.view',
			'riders.edit',
			'riders.approve',
			'operations.*',
			'merchants.view'
		]
	},
	{
		key: 'finance',
		label: 'Finance Manager',
		description: 'Settlements, P&L, reconciliation, cash deposits, and refund approvals',
		tokens: [
			'dashboard.view',
			'orders.view',
			'finance.*',
			'refunds.view',
			'refunds.approve',
			'merchants.view',
			'analytics.view'
		]
	},
	{
		key: 'catalog',
		label: 'Catalog & Merchandising',
		description: 'Products, categories, cuisines, filters, and store review',
		tokens: ['dashboard.view', 'catalog.*', 'merchants.view', 'merchants.edit', 'marketing.view', 'platform.view']
	},
	{
		key: 'support',
		label: 'Customer Support',
		description: 'Support tickets, refund claims, customers, and order updates',
		tokens: [
			'dashboard.view',
			'orders.view',
			'orders.edit',
			'users.view',
			'support.*',
			'refunds.view',
			'refunds.create',
			'refunds.edit'
		]
	}
];

/**
 * Resolves the required `<module>.view` permission for any `/admin/...` route path.
 * Uses longest-prefix matching so `/admin/finance/cash-deposits` or `/admin/roles/new`
 * maps cleanly to its exact module. Returns `null` for `/admin/login`.
 */
export function getAdminPermissionForPath(pathname: string): string | null {
	const p = pathname.replace(/\/+$/, '') || '/admin';
	if (p === '/admin/login') return null;

	// Special case: exact `/admin` dashboard
	if (p === '/admin') return 'dashboard.view';

	let bestMatch: { prefixLen: number; perm: string } | null = null;
	for (const mod of ADMIN_PERMISSION_MODULES) {
		for (const prefix of mod.routePrefixes) {
			if (prefix === '/admin') continue;
			if (p === prefix || p.startsWith(prefix + '/')) {
				if (!bestMatch || prefix.length > bestMatch.prefixLen) {
					bestMatch = { prefixLen: prefix.length, perm: `${mod.key}.view` };
				}
			}
		}
	}
	return bestMatch ? bestMatch.perm : 'dashboard.view';
}
