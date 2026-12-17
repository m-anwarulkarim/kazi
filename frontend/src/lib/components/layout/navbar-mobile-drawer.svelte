<script lang="ts">
	import { auth } from '$lib/stores/auth.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import PublicThemeSwitcher from '$lib/components/shared/public-theme-switcher.svelte';
	import CountrySwitcher from '$lib/components/shared/country-switcher.svelte';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import {
		Bike,
		Briefcase,
		Car,
		Flame,
		Gift,
		Globe,
		Headphones,
		HeartPulse,
		MapPin,
		Package,
		Receipt,
		Search,
		Sparkles,
		Store,
		Trophy,
		Wallet,
		X,
		Zap
	} from 'lucide-svelte';

	interface Props {
		open: boolean;
		onClose: () => void;
		onOpenLocation: () => void;
		onToggleLanguage: () => void;
	}

	let { open, onClose, onOpenLocation, onToggleLanguage }: Props = $props();
</script>

{#if open}
	<div
		class="lg:hidden fixed inset-0 z-50 bg-black/55 backdrop-blur-xs animate-in fade-in duration-200"
		onclick={onClose}
		aria-hidden="true"
	></div>

	<aside
		class="lg:hidden fixed top-0 bottom-0 right-0 z-50 w-80 max-w-[85vw] bg-white dark:bg-[#071913] text-slate-900 dark:text-white shadow-2xl flex flex-col border-l border-slate-200 dark:border-white/10 animate-in slide-in-from-right duration-200"
		aria-label="Mobile Navigation Drawer"
	>
		<!-- Drawer Header -->
		<div class="px-4 pt-4 pb-3 border-b border-slate-200/80 dark:border-white/10 space-y-3 shrink-0">
			<div class="flex items-center justify-between gap-2">
				<a href="/" onclick={onClose} class="flex items-center gap-2 shrink-0">
					<div class="w-8 h-8 rounded-xl bg-[#5B4DFF] dark:bg-[#00EB79] text-white dark:text-[#071913] flex items-center justify-center shrink-0">
						<Flame class="w-4 h-4 stroke-[2.5]" />
					</div>
					<span class="text-lg font-black tracking-tight text-[#5B4DFF] dark:text-[#00EB79]">KAZI</span>
				</a>
				<button
					type="button"
					onclick={onClose}
					class="w-8.5 h-8.5 rounded-xl text-slate-500 hover:text-slate-900 hover:bg-slate-100 dark:text-white/70 dark:hover:text-white dark:hover:bg-white/10 flex items-center justify-center cursor-pointer transition-colors shrink-0"
					aria-label="Close menu"
				>
					<X class="w-5 h-5" />
				</button>
			</div>

			<div class="flex flex-wrap items-center justify-between gap-2">
				<button
					type="button"
					onclick={onToggleLanguage}
					class="px-2.5 h-8.5 rounded-xl bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/15 text-slate-800 dark:text-[#00EB79] text-xs font-bold flex items-center gap-1.5 cursor-pointer transition-colors shrink-0"
					title={i18n.isBangla ? 'Switch to English' : 'Switch to Bangla'}
				>
					<Globe class="w-3.5 h-3.5 text-slate-600 dark:text-slate-300" />
					<span>{i18n.isBangla ? 'English' : 'বাংলা (BN)'}</span>
				</button>
				<PublicThemeSwitcher variant="row" />
			</div>
		</div>

		<!-- User / Auth Card -->
		<div class="p-4 border-b border-slate-200/80 dark:border-white/10 bg-slate-50/80 dark:bg-white/[0.03]">
			{#if auth.isLoggedIn}
				<div class="flex items-center justify-between gap-3">
					<div class="flex items-center gap-3 min-w-0">
						<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/15 dark:bg-[#0B3828] text-[#5B4DFF] dark:text-[#00EB79] font-black flex items-center justify-center text-sm shrink-0">
							{auth.user?.full_name?.charAt(0) || 'K'}
						</div>
						<div class="min-w-0">
							<p class="text-sm font-bold text-slate-900 dark:text-white truncate">{auth.user?.full_name || t('profile')}</p>
							<p class="text-xs text-slate-500 dark:text-white/60 truncate">{auth.user?.phone || ''}</p>
						</div>
					</div>
					<a href="/profile" onclick={onClose} class="px-3 py-1.5 rounded-lg bg-[#5B4DFF]/10 dark:bg-[#0B3828] text-[#5B4DFF] dark:text-[#00EB79] text-xs font-bold shrink-0">
						{t('profile')}
					</a>
				</div>
			{:else}
				<div class="flex items-center justify-between gap-3">
					<div>
						<p class="text-xs font-bold text-slate-900 dark:text-white">{t('welcome_kazi')}</p>
						<p class="text-[11px] text-slate-500 dark:text-white/60 mt-0.5">{t('login_to_order')}</p>
					</div>
					<a href="/auth/login" onclick={onClose} class="px-4 py-2 rounded-xl bg-[#5B4DFF] dark:bg-white text-white dark:text-[#071913] text-xs font-bold shrink-0">
						{t('sign_in')}
					</a>
				</div>
			{/if}
		</div>

		<!-- Scrollable Mobile Links -->
		<div class="flex-1 overflow-y-auto p-4 space-y-5">
			<div class="flex items-center justify-between gap-2 px-3 py-2 rounded-xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10">
				<span class="text-xs font-bold text-slate-700 dark:text-white/80 flex items-center gap-1.5">
					<Globe class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-[#00EB79]" />
					{t('ui_country_currency')}
				</span>
				<CountrySwitcher />
			</div>

			<button
				type="button"
				onclick={() => {
					onClose();
					onOpenLocation();
				}}
				class="w-full p-3 rounded-xl bg-slate-50 hover:bg-slate-100 border border-slate-200 dark:bg-white/5 dark:hover:bg-white/10 dark:border-white/10 flex items-center justify-between gap-2 text-left cursor-pointer"
			>
				<div class="flex items-center gap-2.5 min-w-0">
					<MapPin class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
					<div class="min-w-0">
						<p class="text-[10px] text-slate-500 dark:text-white/50">{t('delivery_address')}</p>
						<p class="text-xs font-bold text-slate-900 dark:text-white truncate">{userLocation.areaName || getCountryPlaceholders(country.code, country.current).area}</p>
					</div>
				</div>
				<span class="text-[11px] font-bold text-[#5B4DFF] dark:text-[#00EB79] shrink-0">{t('change')}</span>
			</button>

			<button
				type="button"
				onclick={() => {
					onClose();
					searchModal.open();
				}}
				class="w-full p-2.5 rounded-xl bg-slate-50 hover:bg-slate-100 border border-slate-200 dark:bg-white/5 dark:hover:bg-white/10 dark:border-white/10 flex items-center gap-2.5 text-left text-xs font-semibold text-slate-700 dark:text-white/80 cursor-pointer transition-colors"
			>
				<Search class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
				<span>{t('search')}...</span>
			</button>

			<div class="space-y-2.5">
				<h4 class="text-[11px] font-bold uppercase tracking-wider text-[#5B4DFF] dark:text-[#00EB79]">{t('services')}</h4>
				<div class="grid grid-cols-2 gap-2">
					<a href="/rides" onclick={onClose} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold"><Car class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" /><span>{t('rides')}</span></a>
					<a href="/food" onclick={onClose} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold"><Store class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" /><span>{t('food')}</span></a>
					<a href="/turbo-mart" onclick={onClose} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold"><Zap class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" /><span>{t('turbo_mart')}</span></a>
					<a href="/parcel" onclick={onClose} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold"><Package class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" /><span>{t('parcel')}</span></a>
					<a href="/pharmacy" onclick={onClose} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold"><HeartPulse class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" /><span>{t('pharmacy')}</span></a>
					<a href="/services" onclick={onClose} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold"><Sparkles class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" /><span>{t('services')}</span></a>
				</div>
			</div>

			<div class="space-y-1.5">
				<h4 class="text-[11px] font-bold uppercase tracking-wider text-[#5B4DFF] dark:text-[#00EB79] pb-1">{t('account_rewards')}</h4>
				<a href="/wallet" onclick={onClose} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90"><Wallet class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('kazi_pay')}</span></a>
				<a href="/orders" onclick={onClose} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90"><Receipt class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('my_orders')}</span></a>
				<a href="/rewards/games" onclick={onClose} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90"><Trophy class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('rewards')}</span></a>
				<a href="/referrals" onclick={onClose} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90"><Gift class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('refer_earn')}</span></a>
				<a href="/support" onclick={onClose} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90"><Headphones class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('247_support')}</span></a>
			</div>

			<div class="space-y-1.5 pt-2 border-t border-slate-200 dark:border-white/10">
				<h4 class="text-[11px] font-bold uppercase tracking-wider text-[#5B4DFF] dark:text-[#00EB79] pb-1">{t('for_partners_5')}</h4>
				<a href="/corporate" onclick={onClose} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90"><Briefcase class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>KAZI for Business</span></a>
				<a href="/merchant/login" onclick={onClose} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90"><Store class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('merchant_portal')}</span></a>
				<a href="/rider/login" onclick={onClose} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90"><Bike class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('rider_portal')}</span></a>
			</div>
		</div>
	</aside>
{/if}
