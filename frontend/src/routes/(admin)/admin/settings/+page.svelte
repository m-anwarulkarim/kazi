<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { i18n, t } from '$lib/i18n';
	import {
		Search,
		Truck,
		ShieldCheck,
		MessageSquare,
		Package,
		ShieldAlert,
		CreditCard,
		Mail,
		LogIn,
		Share2,
		Globe,
		Music2,
		Tag,
		Layers,
		Gift,
		MessageCircle,
		DollarSign,
		FileText,
		Sliders,
		Wrench,
		BookOpen,
		Receipt,
		Award,
		PhoneCall,
		RefreshCw,
		CheckCircle2,
		Palette
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	let searchQuery = $state('');
	let activeCategory = $state('all');
	let configuredGroups = $state<Set<string>>(new Set());

	let categoryTabs = $derived([
		{ id: 'all', label: t('all_25') },
		{ id: 'logistics', label: t('logistics') },
		{ id: 'payment', label: t('admin_col_payment') },
		{ id: 'marketing', label: t('marketing_tracking') },
		{ id: 'notification', label: t('sms_email') },
		{ id: 'store', label: t('store_orders') },
		{ id: 'general', label: t('general_security') }
	]);

	onMount(async () => {
		try {
			const [sysRes, emailRes, serpRes] = await Promise.all([
				api.get<Array<{ key: string; setting_group: string }>>('/admin/system-settings'),
				api.get<{ is_configured?: boolean; enabled?: boolean }>('/admin/email/settings'),
				api.get<{ has_api_key?: boolean; enable_shopping?: boolean; enable_amazon?: boolean }>('/admin/sourcing/serpapi/status').catch(() => ({ success: false, data: null }))
			]);
			const set = new Set<string>();
			if (sysRes.success && Array.isArray(sysRes.data)) {
				for (const row of sysRes.data) {
					if (row.setting_group && row.setting_group !== 'general') set.add(row.setting_group);
					if (row.key?.startsWith('courier:')) set.add('courier');
				}
			}
			if (emailRes.success && emailRes.data?.is_configured) {
				set.add('email');
			}
			if (serpRes.success && serpRes.data?.has_api_key && (serpRes.data.enable_shopping || serpRes.data.enable_amazon)) {
				set.add('serpapi');
			}
			configuredGroups = set;
		} catch {
			// non-fatal
		}
	});

	interface SettingOption {
		id: string;
		title: string;
		href: string;
		icon: any;
		iconBg: string;
		cardBg: string;
		borderColor: string;
		category: string;
		desc_bn: string;
		desc_en: string;
	}

	const settingsList: SettingOption[] = [
		// Row 1
		{
			id: 'branding',
			title: 'Logo & Branding',
			href: '/admin/settings/branding',
			icon: Palette,
			iconBg: 'bg-[#5B4DFF]',
			cardBg: 'bg-[#F5F3FF]',
			borderColor: 'border-[#DDD6FE]',
			category: 'general',
			desc_bn: 'Upload custom Admin Panel logo, brand name, and subtitle',
			desc_en: 'Upload custom Admin Panel logo, brand name, and subtitle'
		},
		{
			id: 'delivery-charge',
			title: 'Delivery Charge',
			href: '/admin/settings/delivery-charge',
			icon: Truck,
			iconBg: 'bg-[#2563EB]',
			cardBg: 'bg-[#F0F7FF]',
			borderColor: 'border-[#DCEBFF]',
			category: 'logistics',
			desc_bn: 'Delivery charge slabs, per-km rates, and area configuration',
			desc_en: 'Delivery charge slabs, per-km rates, and coverage area setup'
		},
		{
			id: 'advance-payment',
			title: 'Advance Payment',
			href: '/admin/settings/advance-payment',
			icon: ShieldCheck,
			iconBg: 'bg-[#059669]',
			cardBg: 'bg-[#F0FDF4]',
			borderColor: 'border-[#DCFCE7]',
			category: 'payment',
			desc_bn: 'Partial or full advance payment rules and configuration',
			desc_en: 'Partial or full advance payment rules and configuration'
		},
		{
			id: 'sms',
			title: 'SMS',
			href: '/admin/settings/sms',
			icon: MessageSquare,
			iconBg: 'bg-[#EA580C]',
			cardBg: 'bg-[#FFF7ED]',
			borderColor: 'border-[#FFEDD5]',
			category: 'notification',
			desc_bn: 'SMS gateway integration, OTP, and notification templates',
			desc_en: 'SMS gateway integration, OTP, and notification templates'
		},

		// Row 2
		{
			id: 'courier',
			title: 'Courier',
			href: '/admin/settings/courier',
			icon: Package,
			iconBg: 'bg-[#7C3AED]',
			cardBg: 'bg-[#FAF5FF]',
			borderColor: 'border-[#F3E8FF]',
			category: 'logistics',
			desc_bn: 'Steadfast, Pathao, and RedX courier API and tracking',
			desc_en: 'Steadfast, Pathao, RedX courier API and tracking'
		},
		{
			id: 'fraud-check',
			title: 'Fraud Check API',
			href: '/admin/settings/fraud-check',
			icon: ShieldAlert,
			iconBg: 'bg-[#0284C7]',
			cardBg: 'bg-[#F0F9FF]',
			borderColor: 'border-[#E0F2FE]',
			category: 'security',
			desc_bn: 'Fake customer and return risk detection algorithm',
			desc_en: 'Fake customer and high return risk detection algorithm'
		},
		{
			id: 'payment-methods',
			title: 'Payment Methods',
			href: '/admin/settings/payment-methods',
			icon: CreditCard,
			iconBg: 'bg-[#0D9488]',
			cardBg: 'bg-[#F0FDF4]',
			borderColor: 'border-[#DCFCE7]',
			category: 'payment',
			desc_bn: 'bKash, Nagad, Rocket, card, and cash on delivery gateways',
			desc_en: 'bKash, Nagad, Rocket, card, and Cash on Delivery gateways'
		},
		{
			id: 'finance',
			title: 'Payout & Finance Controls',
			href: '/admin/settings/finance',
			icon: DollarSign,
			iconBg: 'bg-[#10B981]',
			cardBg: 'bg-[#ECFDF5]',
			borderColor: 'border-[#A7F3D0]',
			category: 'payment',
			desc_bn: 'Withdrawal safety hold, settlement cycle, processing fee, and reserve',
			desc_en: 'Payout safety hold, settlement cycles, fees, and dispute reserves'
		},

		// Row 3
		{
			id: 'email',
			title: 'Email Settings',
			href: '/admin/settings/email',
			icon: Mail,
			iconBg: 'bg-[#0284C7]',
			cardBg: 'bg-[#F0F9FF]',
			borderColor: 'border-[#E0F2FE]',
			category: 'notification',
			desc_bn: 'SMTP server, sender name, and automated invoice emails',
			desc_en: 'SMTP server, sender identity, and automated invoice emails'
		},
		{
			id: 'social-login',
			title: 'Social Login',
			href: '/admin/settings/social-login',
			icon: LogIn,
			iconBg: 'bg-[#DC2626]',
			cardBg: 'bg-[#FEF2F2]',
			borderColor: 'border-[#FEE2E2]',
			category: 'auth',
			desc_bn: 'Google and Facebook 1-click social login integration',
			desc_en: 'Google and Facebook 1-click social login integration'
		},
		{
			id: 'facebook-pixel',
			title: 'Facebook Pixel',
			href: '/admin/settings/facebook-pixel',
			icon: Share2,
			iconBg: 'bg-[#2563EB]',
			cardBg: 'bg-[#EFF6FF]',
			borderColor: 'border-[#DBEAFE]',
			category: 'marketing',
			desc_bn: 'Meta Pixel ID and Conversions API (CAPI) tracking',
			desc_en: 'Meta Pixel ID and Conversions API (CAPI) tracking'
		},

		// Row 4
		{
			id: 'facebook-domain',
			title: 'Facebook Domain Verification',
			href: '/admin/settings/facebook-domain',
			icon: Globe,
			iconBg: 'bg-[#2563EB]',
			cardBg: 'bg-[#EFF6FF]',
			borderColor: 'border-[#DBEAFE]',
			category: 'marketing',
			desc_bn: 'Meta Business Manager DNS and meta tag verification',
			desc_en: 'Meta Business Manager DNS and meta-tag domain verification'
		},
		{
			id: 'tiktok-pixel',
			title: 'TikTok Pixel',
			href: '/admin/settings/tiktok-pixel',
			icon: Music2,
			iconBg: 'bg-[#0F172A]',
			cardBg: 'bg-[#F8FAFC]',
			borderColor: 'border-[#F1F5F9]',
			category: 'marketing',
			desc_bn: 'TikTok Events Manager pixel tracking and analytics',
			desc_en: 'TikTok Events Manager pixel tracking and analytics'
		},
		{
			id: 'tag-manager',
			title: 'Tag Manager, Analytics and Data Layer',
			href: '/admin/settings/tag-manager',
			icon: Tag,
			iconBg: 'bg-[#2563EB]',
			cardBg: 'bg-[#EFF6FF]',
			borderColor: 'border-[#DBEAFE]',
			category: 'marketing',
			desc_bn: 'Google Tag Manager (GTM), GA4, and e-commerce data layer',
			desc_en: 'Google Tag Manager (GTM), GA4, and eCommerce data layers'
		},

		// Row 5
		{
			id: 'facebook-catalog',
			title: 'Facebook Catalog',
			href: '/admin/settings/facebook-catalog',
			icon: Layers,
			iconBg: 'bg-[#2563EB]',
			cardBg: 'bg-[#EFF6FF]',
			borderColor: 'border-[#DBEAFE]',
			category: 'marketing',
			desc_bn: 'Dynamic product catalog XML and Facebook Shop sync',
			desc_en: 'Dynamic product catalog XML feed and Facebook Shop sync'
		},
		{
			id: 'offers',
			title: 'Manage Offer',
			href: '/admin/settings/offers',
			icon: Gift,
			iconBg: 'bg-[#EA580C]',
			cardBg: 'bg-[#FFF7ED]',
			borderColor: 'border-[#FFEDD5]',
			category: 'marketing',
			desc_bn: 'Promo codes, flash deals, and cart voucher discounts',
			desc_en: 'Promo codes, flash deals, and cart voucher discounts'
		},
		{
			id: 'chat',
			title: 'Chat Manage',
			href: '/admin/settings/chat',
			icon: MessageCircle,
			iconBg: 'bg-[#0284C7]',
			cardBg: 'bg-[#F0F9FF]',
			borderColor: 'border-[#E0F2FE]',
			category: 'support',
			desc_bn: 'WhatsApp floating widget and Messenger chat plugin',
			desc_en: 'WhatsApp floating widget and Messenger live chat plugin'
		},

		// Row 6
		{
			id: 'currency',
			title: 'Shop Currency & Country',
			href: '/admin/settings/currency',
			icon: DollarSign,
			iconBg: 'bg-[#EA580C]',
			cardBg: 'bg-[#FFF7ED]',
			borderColor: 'border-[#FFEDD5]',
			category: 'general',
			desc_bn: 'Default currency (BDT ৳), formatting, and international rates',
			desc_en: 'Default currency (BDT ৳), formatting, and international rates'
		},
		{
			id: 'domains',
			title: 'Domain Manage',
			href: '/admin/settings/domains',
			icon: Globe,
			iconBg: 'bg-[#D97706]',
			cardBg: 'bg-[#FFFBEB]',
			borderColor: 'border-[#FEF3C7]',
			category: 'general',
			desc_bn: 'Custom domain CNAME and Cloudflare Edge SSL',
			desc_en: 'Custom domain CNAME mapping and Cloudflare Edge SSL'
		},
		{
			id: 'order-settings',
			title: 'Order Setting',
			href: '/admin/settings/order-settings',
			icon: FileText,
			iconBg: 'bg-[#16A34A]',
			cardBg: 'bg-[#F0FDF4]',
			borderColor: 'border-[#DCFCE7]',
			category: 'store',
			desc_bn: 'Auto order confirmation, minimum order value, and stock policy',
			desc_en: 'Auto order confirmation, minimum order value, and stock policy'
		},

		// Row 7
		{
			id: 'products',
			title: 'Product Setting',
			href: '/admin/settings/products',
			icon: Sliders,
			iconBg: 'bg-[#059669]',
			cardBg: 'bg-[#F0FDF4]',
			borderColor: 'border-[#DCFCE7]',
			category: 'store',
			desc_bn: 'Low-stock alerts, product variants, and review policy',
			desc_en: 'Low-stock alerts, product variants, and customer review policy'
		},
		{
			id: 'search-console',
			title: 'Google Search Console',
			href: '/admin/settings/search-console',
			icon: Wrench,
			iconBg: 'bg-[#2563EB]',
			cardBg: 'bg-[#EFF6FF]',
			borderColor: 'border-[#DBEAFE]',
			category: 'seo',
			desc_bn: 'Google site verification and XML sitemap indexing',
			desc_en: 'Google site verification and XML sitemap auto-indexing'
		},
		{
			id: 'blog',
			title: 'Blog Settings',
			href: '/admin/settings/blog',
			icon: BookOpen,
			iconBg: 'bg-[#1D4ED8]',
			cardBg: 'bg-[#EFF6FF]',
			borderColor: 'border-[#DBEAFE]',
			category: 'cms',
			desc_bn: 'Blog and article posts, categories, and SEO metadata',
			desc_en: 'Blog & editorial articles, categories, and SEO metadata'
		},

		// Row 8
		{
			id: 'invoices',
			title: 'Invoice Settings',
			href: '/admin/settings/invoices',
			icon: Receipt,
			iconBg: 'bg-[#2563EB]',
			cardBg: 'bg-[#EFF6FF]',
			borderColor: 'border-[#DBEAFE]',
			category: 'general',
			desc_bn: 'Invoice templates, thermal printer (80mm), and VAT challan',
			desc_en: 'Invoice layout, thermal printer (80mm), and VAT receipts'
		},
		{
			id: 'reward-points',
			title: 'Reward Point',
			href: '/admin/settings/reward-points',
			icon: Award,
			iconBg: 'bg-[#E11D48]',
			cardBg: 'bg-[#FFF1F2]',
			borderColor: 'border-[#FFE4E6]',
			category: 'marketing',
			desc_bn: 'Customer loyalty reward points earn and redeem rules',
			desc_en: 'Customer loyalty reward points earning and redemption rules'
		},
		{
			id: 'epbx',
			title: 'ePBX Auto Call',
			href: '/admin/settings/epbx',
			icon: PhoneCall,
			iconBg: 'bg-[#2563EB]',
			cardBg: 'bg-[#EFF6FF]',
			borderColor: 'border-[#DBEAFE]',
			category: 'support',
			desc_bn: 'Automated IVR voice calls, drop call alerts, and VoIP',
			desc_en: 'Automated IVR voice calls, missed-call alerts, and VoIP'
		},

		// Row 9
		{
			id: 'bizmation',
			title: 'Bizmation Sync',
			href: '/admin/settings/bizmation',
			icon: RefreshCw,
			iconBg: 'bg-[#0D9488]',
			cardBg: 'bg-[#F0FDFA]',
			borderColor: 'border-[#CCFBF1]',
			category: 'integration',
			desc_bn: 'Business automation ERP, cloud accounting, and inventory sync',
			desc_en: 'Business automation ERP, cloud accounting, and inventory sync'
		},
		{
			id: 'serpapi',
			title: 'SerpApi Sourcing',
			href: '/admin/settings/serpapi',
			icon: Globe,
			iconBg: 'bg-[#5B4DFF]',
			cardBg: 'bg-[#F5F3FF]',
			borderColor: 'border-[#DDD6FE]',
			category: 'integration',
			desc_bn: 'Google Shopping & Amazon live product sourcing API (synced with Tier-2)',
			desc_en: 'Google Shopping & Amazon live product sourcing API (synced with Tier-2)'
		}
	];

	// Filter settings reactively based on live search & category tab
	const filteredSettings = $derived(() => {
		let list = settingsList;
		if (activeCategory !== 'all') {
			if (activeCategory === 'general') {
				list = list.filter((s) => ['general', 'security', 'auth', 'support', 'seo', 'cms', 'integration'].includes(s.category));
			} else {
				list = list.filter((s) => s.category === activeCategory);
			}
		}
		if (!searchQuery.trim()) return list;
		const q = searchQuery.toLowerCase().trim();
		return list.filter(
			(s) =>
				s.title.toLowerCase().includes(q) ||
				s.desc_bn.toLowerCase().includes(q) ||
				s.desc_en.toLowerCase().includes(q) ||
				s.id.toLowerCase().includes(q)
		);
	});
</script>

<svelte:head>
	<title>{t('admin_title_settings')} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6">
	<!-- Top Search Bar & Status Counter -->
	<div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
		<div class="w-full max-w-sm sm:max-w-md">
			<div class="relative flex items-center">
				<input
					type="text"
					bind:value={searchQuery}
					placeholder={t('admin_settings_search_ph')}
					class="w-full pl-4 pr-12 py-2.5 text-xs sm:text-sm rounded-2xl bg-white/90 border border-violet-100 shadow-2xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF] placeholder:text-slate-400 transition-all"
				/>
				<div class="absolute right-1 top-1 bottom-1 flex items-center">
					<button
						type="button"
						aria-label={t('admin_settings_search_ph')}
						class="w-9 h-full rounded-xl bg-violet-100/70 text-[#5B4DFF] flex items-center justify-center hover:bg-violet-200/80 transition-colors"
					>
						<Search class="w-4 h-4" />
					</button>
				</div>
			</div>
		</div>
		<div class="flex items-center gap-2 text-xs text-slate-600 bg-white px-3.5 py-2 rounded-2xl border border-slate-200/80 self-start shadow-2xs">
			<CheckCircle2 class="w-4 h-4 text-emerald-500" />
			<span>
				{t('ui_total_settings_modules', { p0: settingsList.length })}
				<b class="text-emerald-600">{configuredGroups.size}</b>
				{t('custom_configured')}
			</span>
		</div>
	</div>

	<!-- Category Filter Tabs -->
	<div class="flex items-center gap-1.5 overflow-x-auto pb-1">
		{#each categoryTabs as tab}
			<button
				type="button"
				onclick={() => (activeCategory = tab.id)}
				class="px-3.5 py-1.5 rounded-xl text-xs font-bold whitespace-nowrap transition-all cursor-pointer {activeCategory === tab.id ? 'bg-[#5B4DFF] text-white shadow-xs' : 'bg-white text-slate-600 border border-slate-200 hover:bg-slate-50'}"
			>
				{tab.label}
			</button>
		{/each}
	</div>

	<!-- 3-Column Settings Grid -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 lg:gap-5">
		{#if filteredSettings().length === 0}
			<div class="col-span-full py-16 text-center bg-white rounded-3xl border border-slate-200/80">
				<div class="w-12 h-12 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto mb-3">
					<Search class="w-6 h-6" />
				</div>
				<h3 class="text-sm font-bold text-slate-800">{t('admin_settings_no_results')}</h3>
				<p class="text-xs text-slate-400 mt-1">{t('admin_settings_try_another')}</p>
			</div>
		{:else}
			{#each filteredSettings() as item (item.id)}
				{@const isConfigured = configuredGroups.has(item.id)}
				<a
					href={item.href}
					class="{item.cardBg} border {item.borderColor} rounded-3xl p-4 sm:p-5 flex items-start gap-4 hover:shadow-sm hover:scale-[1.01] transition-all group block select-none"
				>
					<!-- Circular Icon Badge -->
					<div
						class="w-11 h-11 sm:w-12 sm:h-12 rounded-full {item.iconBg} flex items-center justify-center text-white shrink-0 shadow-xs group-hover:scale-105 transition-transform mt-0.5"
					>
						{#if item.id === 'social-login'}
							<span class="font-bold text-base sm:text-lg">G</span>
						{:else}
							<item.icon class="w-5 h-5" />
						{/if}
					</div>

					<!-- Title, Description & Manage Link -->
					<div class="min-w-0 flex-1">
						<div class="flex items-center justify-between gap-2">
							<h3 class="text-xs sm:text-sm font-black text-slate-900 tracking-tight truncate">
								{item.title}
							</h3>
							{#if isConfigured}
								<Badge class="bg-emerald-100 text-emerald-700 border-emerald-200 text-[9px] px-1.5 py-0 shrink-0">
									{t('active')}
								</Badge>
							{/if}
						</div>
						<p class="text-[11px] text-slate-500 mt-0.5 line-clamp-2 leading-relaxed">
							{isBn ? item.desc_bn : item.desc_en}
						</p>
						<div
							class="text-[11px] font-bold text-slate-600 group-hover:text-[#5B4DFF] flex items-center gap-1 mt-1.5 transition-colors"
						>
							<span>{t('admin_settings_manage')}</span>
							<span class="group-hover:translate-x-0.5 transition-transform">&rarr;</span>
						</div>
					</div>
				</a>
			{/each}
		{/if}
	</div>
</div>