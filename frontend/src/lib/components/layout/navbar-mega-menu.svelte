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
		Store
	} from 'lucide-svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

	interface Props {
		open: boolean;
		onClose: () => void;
	}

	let { open, onClose }: Props = $props();

	let isBn = $derived(i18n.locale === 'bn');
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
		<div class="max-w-7xl mx-auto px-6 lg:px-8 py-9">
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
							<a href="/rides" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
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
								<a href="/groups" onclick={onClose} class="flex items-center gap-3 text-sm font-semibold text-slate-800 hover:text-[#5B4DFF] dark:text-white dark:hover:text-[#00EB79] transition-colors group">
									<Users2 class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0 group-hover:scale-110 transition-transform" />
									<span>{t('group_order')}</span>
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
