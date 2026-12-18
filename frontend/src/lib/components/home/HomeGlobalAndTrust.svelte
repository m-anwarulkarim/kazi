<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { serviceIcon } from '$lib/data/service-icons';
	import { resolveServiceImage } from '$lib/data/service-images';
	import ServicesMarquee from '$lib/components/home/services-marquee.svelte';
	import {
		ArrowRight,
		Clock,
		ShieldCheck,
		Sparkles,
		Store,
		Bike,
		Briefcase,
		Globe
	} from 'lucide-svelte';

	export interface GlobalServiceItem {
		id: string;
		slug: string;
		title: string;
		title_bn: string;
		subtitle: string;
		subtitle_bn: string;
		icon: string;
		href: string;
		href_global: string;
		badge: string;
		badge_bn: string;
		image_url?: string;
		global_desc: string;
		global_desc_bn: string;
		availability_mode?: 'live' | 'coming_soon' | 'maintenance';
	}

	interface Props {
		mode: 'global' | 'trust';
		isBn?: boolean;
		globalServices?: GlobalServiceItem[];
		title?: string;
		subtitle?: string;
	}

	let {
		mode,
		isBn = false,
		globalServices = [],
		title = '',
		subtitle = ''
	}: Props = $props();

	const getIcon = serviceIcon;
</script>

{#if mode === 'global' && globalServices.length > 0}
	{#snippet globalCard(svc: GlobalServiceItem, real: boolean)}
		{@const IconComp = getIcon(svc.icon)}
		{@const badgeText = isBn ? (svc.badge_bn || svc.badge) : svc.badge}
		{@const cardImg = resolveServiceImage(svc.slug, svc.image_url)}
		{@const isUnavailable = svc.availability_mode === 'coming_soon' || svc.availability_mode === 'maintenance'}
		{#if isUnavailable}
			<div
				aria-disabled="true"
				aria-hidden={real ? undefined : 'true'}
				class="group relative overflow-hidden p-2.5 sm:p-5 lg:p-6 rounded-2xl sm:rounded-3xl bg-slate-900/90 dark:bg-white/[0.04] border border-slate-200/80 dark:border-white/10 shadow-sm backdrop-blur-sm opacity-75 grayscale-[35%] cursor-not-allowed select-none flex flex-col justify-between min-h-[9.5rem] sm:min-h-[11rem] lg:min-h-[200px]"
			>
				{#if cardImg}
					<img src={cardImg} alt={isBn ? (svc.title_bn || svc.title) : svc.title} loading="lazy" decoding="async" class="absolute inset-0 w-full h-full object-cover" />
					<div class="absolute inset-0 bg-gradient-to-b from-slate-950/45 via-slate-950/65 to-slate-950/95"></div>
				{/if}
				<div class="relative z-10 flex items-start justify-between gap-3">
					<div class="w-8 h-8 sm:w-11 sm:h-11 rounded-xl sm:rounded-2xl bg-cyan-400/15 backdrop-blur-md border border-cyan-400/30 text-cyan-300 flex items-center justify-center">
						<IconComp class="w-4 h-4 sm:w-5 sm:h-5" />
					</div>
					<span class="px-2 py-0.5 rounded-full text-[9px] font-black bg-amber-400/90 text-slate-950">
						{badgeText || (svc.availability_mode === 'maintenance' ? 'Maintenance' : 'Coming Soon')}
					</span>
				</div>
				<div class="relative z-10 mt-4 sm:mt-6">
					<h3 class="text-[0.8125rem] sm:text-base lg:text-lg leading-tight font-extrabold text-white">
						{isBn ? (svc.title_bn || svc.title) : svc.title}
					</h3>
					<p class="hidden sm:block text-xs text-white/75 mt-1.5 leading-relaxed">
						{isBn ? (svc.global_desc_bn || svc.global_desc || svc.subtitle_bn || svc.subtitle) : (svc.global_desc || svc.subtitle)}
					</p>
				</div>
			</div>
		{:else}
			<a
				href={svc.href_global || svc.href}
				tabindex={real ? undefined : -1}
				aria-hidden={real ? undefined : 'true'}
				class="group relative overflow-hidden p-2.5 sm:p-5 lg:p-6 rounded-2xl sm:rounded-3xl bg-slate-900/90 dark:bg-white/[0.04] dark:hover:bg-white/[0.08] border border-slate-200/80 hover:border-sky-400/70 dark:border-white/10 dark:hover:border-cyan-400/40 shadow-sm hover:shadow-lg backdrop-blur-sm transition-all duration-200 hover:-translate-y-1 flex flex-col justify-between min-h-[9.5rem] sm:min-h-[11rem] lg:min-h-[200px]"
			>
				{#if cardImg}
					<img src={cardImg} alt={isBn ? (svc.title_bn || svc.title) : svc.title} loading="lazy" decoding="async" class="absolute inset-0 w-full h-full object-cover transition-transform duration-500 group-hover:scale-105" />
					<div class="absolute inset-0 bg-gradient-to-b from-slate-950/35 via-slate-950/55 to-slate-950/95"></div>
				{/if}
				<div class="relative z-10 flex items-start justify-between gap-3">
					<div class="w-8 h-8 sm:w-11 sm:h-11 rounded-xl sm:rounded-2xl bg-cyan-400/15 backdrop-blur-md border border-cyan-400/30 text-cyan-300 group-hover:bg-cyan-400 group-hover:text-slate-900 flex items-center justify-center transition-colors">
						<IconComp class="w-4 h-4 sm:w-5 sm:h-5" />
					</div>
					<div class="hidden sm:flex items-center gap-1.5">
						<span class="px-2 py-0.5 rounded-full text-[9px] font-bold bg-slate-950/65 backdrop-blur-md text-cyan-300 border border-cyan-400/30">
							<Globe class="w-2.5 h-2.5 inline -mt-0.5 mr-0.5" />{t('ui_global')}
						</span>
						{#if badgeText}
							<span class="px-2 py-0.5 rounded-full text-[9px] font-bold bg-slate-950/65 backdrop-blur-md text-white/85 border border-white/20">
								{badgeText}
							</span>
						{/if}
					</div>
				</div>
				<div class="relative z-10 mt-4 sm:mt-6">
					<div class="flex items-center justify-between gap-2">
						<h3 class="text-[0.8125rem] sm:text-base lg:text-lg leading-tight font-extrabold text-white group-hover:text-cyan-400 transition-colors">
							{isBn ? (svc.title_bn || svc.title) : svc.title}
						</h3>
						<ArrowRight class="hidden sm:block w-4 h-4 shrink-0 text-white/60 group-hover:text-cyan-400 group-hover:translate-x-1 transition-all" />
					</div>
					<p class="hidden sm:block text-xs text-white/75 mt-1.5 leading-relaxed">
						{isBn ? (svc.global_desc_bn || svc.global_desc || svc.subtitle_bn || svc.subtitle) : (svc.global_desc || svc.subtitle)}
					</p>
				</div>
			</a>
		{/if}
	{/snippet}

	<section class="relative overflow-hidden border-y border-slate-200/80 dark:border-white/10">
		<div class="absolute inset-0 bg-gradient-to-br from-slate-50 via-[#F4F7FF] to-sky-50/70 dark:from-[#030D08] dark:via-[#051812] dark:to-[#071E14]"></div>
		<div class="absolute inset-0 bg-[url('/images/grid-pattern.svg')] opacity-[0.03] dark:opacity-[0.04]"></div>

		<div class="relative max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-16 sm:pt-20">
			<div class="flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-10">
				<div>
					<div class="flex items-center gap-2 mb-2">
						<Globe class="w-5 h-5 text-sky-600 dark:text-cyan-400" />
						<p class="text-xs font-bold uppercase tracking-[0.22em] text-sky-600 dark:text-cyan-400">{t('ui_global_services')}</p>
					</div>
					<h2 class="text-3xl sm:text-4xl font-black tracking-tight text-slate-900 dark:text-white">{title}</h2>
					<p class="text-sm text-slate-600 dark:text-white/60 mt-2 max-w-lg">{subtitle}</p>
				</div>
				<a href="/services?mode=global" class="inline-flex items-center gap-2 text-xs font-bold text-sky-600 hover:text-sky-700 dark:text-cyan-400 dark:hover:text-cyan-300 transition-colors self-start sm:self-auto">
					<span>{t('ui_view_all_global_services')}</span>
					<ArrowRight class="w-3.5 h-3.5" />
				</a>
			</div>
		</div>
		<div class="relative pb-16 sm:pb-20">
			<ServicesMarquee services={globalServices} label={t('ui_global_services')} pauseLabel={t('ui_pause_2')} playLabel={t('ui_play_2')} card={globalCard} />
		</div>
	</section>
{:else if mode === 'trust'}
	<section class="border-t border-slate-200/80 dark:border-white/10 bg-white dark:bg-[#061812]">
		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16 sm:py-20 space-y-14">
			<div class="grid grid-cols-1 md:grid-cols-3 gap-6">
				<div class="p-6 rounded-2xl bg-[#F8F9FD] border border-slate-200/80 dark:bg-white/[0.03] dark:border-white/10 space-y-2">
					<Clock class="w-6 h-6 text-[#5B4DFF] dark:text-[#00EB79]" />
					<h3 class="text-base font-bold text-slate-900 dark:text-white">{t('lightning_fast')}</h3>
					<p class="text-xs text-slate-500 dark:text-white/60 leading-relaxed">{t('15minute_turbo_mart_groceries_and_30minute_hot_foo')}</p>
				</div>
				<div class="p-6 rounded-2xl bg-[#F8F9FD] border border-slate-200/80 dark:bg-white/[0.03] dark:border-white/10 space-y-2">
					<ShieldCheck class="w-6 h-6 text-[#5B4DFF] dark:text-[#00EB79]" />
					<h3 class="text-base font-bold text-slate-900 dark:text-white">{t('live_gps_sos_safety')}</h3>
					<p class="text-xs text-slate-500 dark:text-white/60 leading-relaxed">{t('realtime_route_tracking_verified_captains_and_247')}</p>
				</div>
				<div class="p-6 rounded-2xl bg-[#F8F9FD] border border-slate-200/80 dark:bg-white/[0.03] dark:border-white/10 space-y-2">
					<Sparkles class="w-6 h-6 text-[#5B4DFF] dark:text-[#00EB79]" />
					<h3 class="text-base font-bold text-slate-900 dark:text-white">{t('aipowered_experience')}</h3>
					<p class="text-xs text-slate-500 dark:text-white/60 leading-relaxed">{t('search_with_voice_plan_meals_and_get_instant_smart')}</p>
				</div>
			</div>

			<div class="rounded-3xl bg-gradient-to-r from-[#5B4DFF] via-indigo-600 to-violet-600 dark:from-[#0A2B1F] dark:via-[#0B3627] dark:to-[#08241A] border border-indigo-500/20 dark:border-[#00EB79]/20 p-7 sm:p-10 flex flex-col lg:flex-row lg:items-center justify-between gap-6 shadow-lg">
				<div class="max-w-xl">
					<p class="text-[11px] font-bold uppercase tracking-[0.2em] text-white/80 dark:text-[#00EB79] mb-2">{t('grow_with_kazi')}</p>
					<h3 class="text-2xl sm:text-3xl font-black text-white">{t('partner_as_a_merchant_rider_or_enterprise')}</h3>
				</div>
				<div class="flex flex-wrap gap-3">
					<a href="/merchant/login" class="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-white hover:bg-slate-100 text-[#5B4DFF] dark:bg-[#00EB79] dark:hover:bg-[#00d46d] dark:text-[#04110D] text-xs font-black transition-colors shadow-xs">
						<Store class="w-4 h-4" />
						<span>{t('merchant_portal')}</span>
					</a>
					<a href="/rider/login" class="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-white/15 hover:bg-white/25 text-white border border-white/25 dark:bg-white/10 dark:hover:bg-white/20 dark:border-white/15 text-xs font-bold transition-colors">
						<Bike class="w-4 h-4 text-white dark:text-[#00EB79]" />
						<span>{t('become_a_rider_21')}</span>
					</a>
					<a href="/corporate" class="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-white/15 hover:bg-white/25 text-white border border-white/25 dark:bg-white/10 dark:hover:bg-white/20 dark:border-white/15 text-xs font-bold transition-colors">
						<Briefcase class="w-4 h-4 text-white dark:text-[#00EB79]" />
						<span>{t('kazi_business')}</span>
					</a>
				</div>
			</div>
		</div>
	</section>
{/if}
