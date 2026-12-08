<script lang="ts">
	import {
		Car,
		Package,
		Bike,
		Clock,
		Utensils,
		Users2,
		Zap,
		ShoppingBasket,
		Wallet,
		Trophy,
		Sparkles,
		Crown,
		HeartPulse,
		Search,
		Bot,
		Heart,
		Gift,
		Headphones,
		Briefcase,
		UtensilsCrossed,
		ShieldCheck,
		Store,
		ChevronLeft,
		ChevronRight
	} from 'lucide-svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

	interface Props {
		open: boolean;
		onClose: () => void;
	}

	interface DynamicService {
		id: string;
		slug: string;
		title: string;
		title_bn?: string;
		subtitle?: string;
		subtitle_bn?: string;
		icon: string;
		href: string;
		badge?: string;
		badge_bn?: string;
		parent_id?: string | null;
	}

	const ICON_MAP: Record<string, any> = {
		Car, Package, Bike, Clock, Utensils, Users2, Zap, ShoppingBasket, Wallet,
		Trophy, Sparkles, Crown, HeartPulse, Search, Bot, Heart, Gift, Headphones,
		Briefcase, UtensilsCrossed, ShieldCheck, Store
	};

	let { open, onClose }: Props = $props();

	let isBn = $derived(i18n.locale === 'bn');
	let dynamicServices = $state<DynamicService[]>([]);
	let lastServiceKey = '';
	let sliderEl = $state<HTMLDivElement | null>(null);

	function slideServices(dir: -1 | 1) {
		if (!sliderEl) return;
		const step = Math.max(240, Math.round(sliderEl.clientWidth * 0.65));
		sliderEl.scrollBy({ left: dir * step, behavior: 'smooth' });
	}

	function handleSliderWheel(e: WheelEvent) {
		if (!sliderEl || Math.abs(e.deltaY) <= Math.abs(e.deltaX)) return;
		if (sliderEl.scrollWidth > sliderEl.clientWidth) {
			e.preventDefault();
			sliderEl.scrollLeft += e.deltaY;
		}
	}

	$effect(() => {
		if (!open) return;
		const cc = (country.code || 'BD').toUpperCase();
		const city = userLocation.areaName || '';
		const key = `${cc}_${city}`;
		if (key === lastServiceKey && dynamicServices.length > 0) return;
		lastServiceKey = key;
		const params = new URLSearchParams();
		if (cc) params.set('country', cc);
		if (city) params.set('city', city);
		api.get<DynamicService[]>(`/services/items?${params.toString()}`)
			.then((res) => {
				if (res.success && Array.isArray(res.data)) {
					dynamicServices = res.data;
				}
			})
			.catch(() => {});
	});

	function getServiceIcon(name: string) {
		return ICON_MAP[name] || Store;
	}
</script>

{#if open}
	<!-- Click-away backdrop below navbar -->
	<button
		type="button"
		aria-label="Close services menu"
		onclick={onClose}
		class="fixed inset-x-0 top-16 bottom-0 z-20 bg-black/50 backdrop-blur-[2px] cursor-default border-0"
	></button>

	<!-- Full-Width Mega Menu Panel (Dual Mode: Crisp White Light | Obsidian-Emerald Dark) -->
	<div
		class="absolute inset-x-0 top-full z-30 bg-white/98 dark:bg-[#05140E]/98 backdrop-blur-xl border-t border-slate-200 dark:border-white/10 shadow-[0_24px_60px_rgba(15,23,42,0.12)] dark:shadow-[0_24px_60px_rgba(0,0,0,0.65)] animate-in fade-in slide-in-from-top-2 duration-150"
		role="region"
		aria-label="All KAZI Services"
	>
		<div class="max-w-7xl mx-auto px-6 lg:px-8 py-9 space-y-8">
			{#if dynamicServices.length > 0}
				<div class="pb-6 border-b border-slate-200 dark:border-white/10">
					<div class="flex items-center justify-between gap-3 mb-3.5">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{t('ui_available_services_in_your_region')}
							<span class="ml-1.5 text-[10px] font-semibold text-slate-400 dark:text-slate-500">
								({dynamicServices.length})
							</span>
						</h3>
						<div class="flex items-center gap-1.5 shrink-0">
							<button
								type="button"
								onclick={() => slideServices(-1)}
								aria-label={t('ui_slide_left')}
								class="w-7 h-7 rounded-full border border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-white/[0.05] hover:border-[#5B4DFF] dark:hover:border-[#00EB79] text-slate-600 dark:text-slate-300 hover:text-[#5B4DFF] dark:hover:text-[#00EB79] flex items-center justify-center transition-colors cursor-pointer"
							>
								<ChevronLeft class="w-4 h-4" />
							</button>
							<button
								type="button"
								onclick={() => slideServices(1)}
								aria-label={t('ui_slide_right')}
								class="w-7 h-7 rounded-full border border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-white/[0.05] hover:border-[#5B4DFF] dark:hover:border-[#00EB79] text-slate-600 dark:text-slate-300 hover:text-[#5B4DFF] dark:hover:text-[#00EB79] flex items-center justify-center transition-colors cursor-pointer"
							>
								<ChevronRight class="w-4 h-4" />
							</button>
						</div>
					</div>
					<div
						bind:this={sliderEl}
						onwheel={handleSliderWheel}
						class="flex items-center gap-3 overflow-x-auto no-scrollbar scroll-smooth snap-x snap-mandatory pb-1"
					>
						{#each dynamicServices as svc (svc.id)}
							{@const Icon = getServiceIcon(svc.icon)}
							<a
								href={svc.href || `/vertical/${svc.slug}`}
								onclick={onClose}
								class="shrink-0 min-w-[165px] sm:min-w-[185px] snap-start flex items-center justify-between gap-2.5 px-3.5 py-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 dark:bg-white/[0.04] dark:hover:bg-[#00EB79]/10 border border-slate-200/70 dark:border-white/10 hover:border-[#5B4DFF]/40 dark:hover:border-[#00EB79]/40 transition-all group"
							>
								<div class="flex items-center gap-2.5 min-w-0">
									<Icon class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span class="text-xs font-bold text-slate-800 dark:text-white truncate">
										{isBn && svc.title_bn ? svc.title_bn : svc.title}
									</span>
								</div>
								{#if svc.badge}
									<span class="text-[9px] font-bold uppercase px-1.5 py-0.5 rounded-md bg-[#5B4DFF]/10 dark:bg-[#00EB79]/15 text-[#5B4DFF] dark:text-[#00EB79] shrink-0">
										{isBn && svc.badge_bn ? svc.badge_bn : svc.badge}
									</span>
								{/if}
							</a>
						{/each}
					</div>
				</div>
			{/if}
			<div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-x-8 gap-y-8">
				<!-- Column 1: Transportation -->
				<div class="space-y-4">
					<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
						{t('transportation')}
					</h3>
					<ul class="space-y-3.5">
						<li>
							<a href="/rides" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Car class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('rides')}</span>
							</a>
						</li>
						<li>
							<a href="/parcel" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Package class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('parcel_box')}</span>
							</a>
						</li>
						<li>
							<a href="/rides?vehicle=bike" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Bike class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('bike')}</span>
							</a>
						</li>
						<li>
							<a href="/scheduled-orders" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Clock class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('scheduled')}</span>
							</a>
						</li>
					</ul>
				</div>

				<!-- Column 2: Food & dining + Groceries -->
				<div class="space-y-7">
					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{t('food_dining')}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/food" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Utensils class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('food')}</span>
								</a>
							</li>
							<li>
								<a href="/group-orders" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Users2 class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('group_order')}</span>
								</a>
							</li>
							<li>
								<a href="/combine-order" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Store class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'কম্বাইন অর্ডার (২-৫ স্টোর)' : 'Combine Order'}</span>
								</a>
							</li>
							<li>
								<a href="/food/photo-to-cart" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Sparkles class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'ফটো-টু-কার্ট লিস্ট' : 'Photo-to-Cart'}</span>
								</a>
							</li>
							<li>
								<a href="/shop-for-me" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<ShoppingBasket class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{isBn ? 'Shop for Me' : 'Shop for Me'}</span>
								</a>
							</li>
						</ul>
					</div>

					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{t('groceries')}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/turbo-mart" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Zap class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('turbo_mart')}</span>
								</a>
							</li>
							<li>
								<a href="/grocery" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<ShoppingBasket class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('supermarkets')}</span>
								</a>
							</li>
						</ul>
					</div>
				</div>

				<!-- Column 3: Finance + Home services -->
				<div class="space-y-7">
					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{t('finance')}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/wallet" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Wallet class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('kazi_pay')}</span>
								</a>
							</li>
							<li>
								<a href="/rewards" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Trophy class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('rewards')}</span>
								</a>
							</li>
						</ul>
					</div>

					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{t('home_services')}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/services" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Sparkles class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('home_services_4')}</span>
								</a>
							</li>
							<li>
								<a href="/prime" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Crown class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('kazi_prime')}</span>
								</a>
							</li>
						</ul>
					</div>
				</div>

				<!-- Column 4: Health & wellness + Shopping -->
				<div class="space-y-7">
					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{t('health_wellness')}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/pharmacy" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<HeartPulse class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('pharmacy')}</span>
								</a>
							</li>
						</ul>
					</div>

					<div class="space-y-4">
						<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
							{t('shopping_ai')}
						</h3>
						<ul class="space-y-3.5">
							<li>
								<a href="/search" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Search class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('ai_smart_search')}</span>
								</a>
							</li>
							<li>
								<a href="/ai" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Bot class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('kazi_ai')}</span>
								</a>
							</li>
						</ul>
					</div>
				</div>

				<!-- Column 5: Gifts & giving -->
				<div class="space-y-4">
					<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
						{t('gifts_giving')}
					</h3>
					<ul class="space-y-3.5">
						<li>
							<a href="/sustainability" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Heart class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('for_good')}</span>
							</a>
						</li>
						<li>
							<a href="/referrals" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Gift class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('refer_earn')}</span>
							</a>
						</li>
						<li>
							<a href="/support" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Headphones class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('247_support')}</span>
							</a>
						</li>
					</ul>
				</div>

				<!-- Column 6: For partners (with vertical left divider) -->
				<div class="space-y-4 lg:border-l lg:border-slate-200 dark:lg:border-white/10 lg:pl-7">
					<h3 class="text-xs font-bold tracking-wide text-[#5B4DFF] dark:text-[#00EB79]">
						{t('for_partners')}
					</h3>
					<ul class="space-y-3.5">
						<li>
							<a href="/corporate" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Briefcase class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('kazi_for_business')}</span>
							</a>
						</li>
						<li>
							<a href="/groups" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Users2 class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('ui_family_team_groups')}</span>
							</a>
						</li>
						<li>
							<a href="/merchant/onboarding" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Store class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('become_a_merchant')}</span>
							</a>
						</li>
						<li>
							<a href="/rider/onboarding" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Bike class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('become_a_rider')}</span>
							</a>
						</li>
						<li>
							<a href="/merchant/login" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<UtensilsCrossed class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('merchant_portal')}</span>
							</a>
						</li>
						<li>
							<a href="/rider/login" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<Bike class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('rider_portal')}</span>
							</a>
						</li>
						<li>
							<a href="/admin" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
								<ShieldCheck class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
								<span>{t('admin_portal')}</span>
							</a>
						</li>
					</ul>
				</div>
			</div>
		</div>
	</div>
{/if}
