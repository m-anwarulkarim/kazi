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
		CheckCircle2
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
			const [sysRes, emailRes] = await Promise.all([
				api.get<Array<{ key: string; setting_group: string }>>('/admin/system-settings'),
				api.get<{ is_configured?: boolean; enabled?: boolean }>('/admin/email/settings')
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
			id: 'delivery-charge',
			title: 'Delivery Charge',
			href: '/admin/settings/delivery-charge',
			icon: Truck,
			iconBg: 'bg-[#2563EB]',
			cardBg: 'bg-[#F0F7FF]',
			borderColor: 'border-[#DCEBFF]',
			category: 'logistics',
			desc_bn: 'ডেলিভারি চার্জ স্ল্যাব, প্রতি কিমি রেট ও এরিয়া নির্ধারণ',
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
			desc_bn: 'আংশিক বা সম্পূর্ণ অগ্রিম পেমেন্ট রুলস ও কনফিগারেশন',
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
			desc_bn: 'এসএমএস গেটওয়ে ইন্টিগ্রেশন, ওটিপি ও নোটিফিকেশন টেমপ্লেট',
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
			desc_bn: 'Steadfast, Pathao, RedX কুরিয়ার API ও ট্র্যাকিং',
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
			desc_bn: 'ফেক কাস্টমার ও রিটার্ন রিস্ক ডিটেকশন অ্যালগরিদম',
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
			desc_bn: 'বিকাশ, নগদ, রকেট, কার্ড ও ক্যাশ অন ডেলিভারি গেটওয়ে',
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
			desc_bn: 'উইথড্রয়াল সেফটি হোল্ড, সেটেলমেন্ট চক্র, প্রসেসিং ফি ও রিজার্ভ',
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
			desc_bn: 'SMTP সার্ভার, সেন্ডার নাম ও স্বয়ংক্রিয় ইনভয়েস মেইলিং',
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
			desc_bn: 'Google ও Facebook ১-ক্লিক সোশাল লগইন ইন্টিগ্রেশন',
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
			desc_bn: 'মেটা পিক্সেল আইডি ও Conversions API (CAPI) ট্র্যাকিং',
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
			desc_bn: 'মেটা বিজনেস ম্যানেজার ডিএনএস ও মেটা ট্যাগ ভেরিফিকেশন',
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
			desc_bn: 'টিকটক ইভেন্টস ম্যানেজার পিক্সেল ট্র্যাকিং ও অ্যানালিটিক্স',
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
			desc_bn: 'Google Tag Manager (GTM), GA4 ও ই-কমার্স ডেটা লেয়ার',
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
			desc_bn: 'ডায়নামিক প্রোডাক্ট ক্যাটালগ এক্সএমএল ও ফেসবুক শপ সিঙ্ক',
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
			desc_bn: 'প্রোমো কোড, ফ্ল্যাশ ডিল ও কার্ট ভাউচার ডিসকাউন্ট',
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
			desc_bn: 'হোয়াটসঅ্যাপ ফ্লোটিং উইজেট ও মেসেঞ্জার চ্যাট প্লাগইন',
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
			desc_bn: 'ডিফল্ট কারেন্সি (BDT ৳), ফরম্যাটিং ও আন্তর্জাতিক রেট',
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
			desc_bn: 'কাস্টম ডোমেইন সিএনএএম ও ক্লাউডফ্লেয়ার এজ এসএসএল',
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
			desc_bn: 'অটো অর্ডার কনফার্মেশন, মিনিমাম অর্ডার ভ্যালু ও স্টক পলিসি',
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
			desc_bn: 'লো-স্টক অ্যালার্ট, প্রোডাক্ট ভ্যারিয়েন্ট ও রিভিউ পলিসি',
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
			desc_bn: 'গুগল সাইট ভেরিফিকেশন ও এক্সএমএল সাইটম্যাপ ইনডেক্সিং',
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
			desc_bn: 'ব্লগ ও আর্টিকেল পোস্ট, ক্যাটাগরি ও এসইও মেটাডাটা',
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
			desc_bn: 'ইনভয়েস টেমপ্লেট, থার্মাল প্রিন্টার (80mm) ও ভ্যাট চালান',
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
			desc_bn: 'কাস্টমার লয়্যালটি রিওয়ার্ড পয়েন্ট আর্ন ও রিডিম রুলস',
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
			desc_bn: 'অটোমেটিক আইভিআর ভয়েস কল, ড্রপ কল অ্যালার্ট ও ভিওআইপি',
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
			desc_bn: 'বিজনেস অটোমেশন ERP, ক্লাউড অ্যাকাউন্টিং ও ইনভেন্টরি সিঙ্ক',
			desc_en: 'Business automation ERP, cloud accounting, and inventory sync'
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
				{isBn ? `মোট ${settingsList.length}টি সেটিংস মডিউল · ` : `Total ${settingsList.length} settings modules · `}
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