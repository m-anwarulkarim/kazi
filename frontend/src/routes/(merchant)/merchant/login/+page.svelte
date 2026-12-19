<script lang="ts">
	import { goto } from '$app/navigation';
	import { portalTheme } from "$lib/stores/portal-theme.svelte";
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import LanguageSwitcher from '$lib/components/layout/language-switcher.svelte';
	import CountrySwitcher from '$lib/components/shared/country-switcher.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { looksLikeEmail, normalizePhone, normalizePhoneForCountry } from '$lib/auth/phone';
	import {
		describeAuthFailure,
		missingCredentialsFeedback,
		portalAccessFeedback,
		toastAuthFeedback,
		wrongPortalFeedback
	} from '$lib/auth/login-feedback';
	import {
		Store,
		Lock,
		Eye,
		EyeOff,
		Flame,
		Loader2,
		Shield,
		Bike,
		User,
		Sparkles,
		Clock,
		CheckCircle2,
		ArrowRight
	} from 'lucide-svelte';

	// Glass is the dark portal theme; Light and Aurora get the light login.
	const dark = $derived(portalTheme.isGlass);

	let loginInput = $state('');
	let loginPassword = $state('');
	let showPassword = $state(false);

	const isBn = $derived(i18n.isBangla);
	let redirectTo = $derived(page.url.searchParams.get('redirect') || '/merchant');

	onMount(() => {
		if (auth.isLoggedIn && auth.isMerchant) {
			goto(redirectTo);
		}
	});

	async function handleMerchantLogin() {
		const hasId = loginInput.trim() !== '';
		const hasPass = loginPassword.trim() !== '';
		if (!hasId || !hasPass) {
			toastAuthFeedback(
				toast,
				missingCredentialsFeedback(
					i18n.isBangla,
					!hasId && !hasPass ? 'both' : !hasId ? 'identifier' : 'password'
				),
				goto
			);
			return;
		}

		const rawId = loginInput.trim();
		const normalizedId = rawId.includes('@') && looksLikeEmail(rawId)
			? rawId
			: normalizePhoneForCountry(rawId, country.code) ?? normalizePhone(rawId) ?? rawId;
		const result = await auth.login(normalizedId, loginPassword.trim());
		if (!result.success) {
			toastAuthFeedback(
				toast,
				describeAuthFailure(
					{ status: result.status, code: result.code, message: result.error },
					i18n.isBangla
				),
				goto
			);
			return;
		}

		if (!auth.isMerchant) {
			const role = auth.role;
			if (role === 'customer') {
				toast.info(
					t('signed_in_successfully_please_complete_your_mercha')
				);
				goto('/merchant/onboarding');
				return;
			}
			// Immediately sign out so non-merchant accounts are not kept authenticated in the merchant portal
			auth.logout();
			if ((role as string) !== 'customer') {
				toastAuthFeedback(toast, wrongPortalFeedback('merchant', role, i18n.isBangla), goto);
				return;
			}
			toastAuthFeedback(toast, portalAccessFeedback('merchant', i18n.isBangla), goto);
			return;
		}
		toast.success(t('welcome_to_your_merchant_dashboard'));
		goto(redirectTo);
	}
</script>

<svelte:head>
	<title>{t('kazi_merchant_partner_restaurant_kitchen_login')}</title>
</svelte:head>

<div data-keep-dark={dark ? '' : undefined}
  class:dark={dark} class="min-h-screen bg-[#F4F6FB] dark:bg-[#0d0914] text-slate-900 dark:text-white flex flex-col justify-between relative overflow-hidden select-none">
	<!-- Holographic Warm Glow Background -->
	<div class="absolute -top-40 -left-40 w-96 h-96 rounded-full bg-amber-500/15 blur-[130px] pointer-events-none"></div>
	<div class="absolute top-1/3 -right-40 w-96 h-96 rounded-full bg-violet-600/20 blur-[140px] pointer-events-none"></div>
	<div class="absolute -bottom-40 left-1/3 w-96 h-96 rounded-full bg-rose-500/15 blur-[130px] pointer-events-none"></div>

	<!-- Background Grid Pattern -->
	<div class="absolute inset-0 bg-[linear-gradient(to_right,#ffffff06_1px,transparent_1px),linear-gradient(to_bottom,#ffffff06_1px,transparent_1px)] bg-[size:32px_32px] pointer-events-none"></div>

	<!-- Top Header Nav -->
	<header class="relative z-10 w-full max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3.5 sm:py-5 flex items-center justify-between gap-2 sm:gap-4">
		<a href="/" class="flex items-center gap-2.5 sm:gap-3 group min-w-0">
			<div class="w-9 h-9 sm:w-10 sm:h-10 rounded-xl sm:rounded-2xl bg-gradient-to-br from-amber-500 via-orange-600 to-rose-600 flex items-center justify-center text-white shadow-lg shadow-orange-500/25 group-hover:scale-105 transition-transform shrink-0">
				<Store class="w-4 h-4 sm:w-5 sm:h-5" />
			</div>
			<div class="min-w-0">
				<div class="font-black text-sm sm:text-base text-slate-900 dark:text-white tracking-tight flex items-center gap-1.5 min-w-0">
					<span class="whitespace-nowrap">KAZI<span class="hidden sm:inline"> SUPERAPP</span></span>
					<span class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-orange-100 dark:bg-orange-500/20 text-orange-700 dark:text-orange-300 border border-orange-200 dark:border-orange-500/30 font-black shrink-0">MERCHANT</span>
				</div>
				<div class="hidden sm:block text-[11px] text-muted-foreground truncate">
					{t('restaurant_live_kitchen_partner')}
				</div>
			</div>
		</a>

		<div class="flex items-center gap-1.5 sm:gap-2.5 shrink-0">
			<LanguageSwitcher
				variant="compact"
				class="!h-8.5 !px-2.5 !rounded-full !bg-background/[0.08] !border-slate-300 dark:!border-white/15 !text-slate-800 dark:!text-white hover:!bg-background/[0.15] hover:!text-amber-700 dark:hover:!text-amber-300 shadow-sm shrink-0"
			/>
			<a
				href="/"
				class="h-8.5 px-2.5 sm:px-3.5 rounded-full bg-background/[0.06] hover:bg-background/[0.1] border border-slate-200 dark:border-white/10 text-xs text-muted-foreground font-semibold transition-all flex items-center gap-1.5 whitespace-nowrap shrink-0"
			>
				<User class="w-3.5 h-3.5 text-amber-600 dark:text-amber-400 shrink-0" />
				<span class="sm:hidden">Site</span>
				<span class="hidden sm:inline">{t('back_to_main_site')}</span>
			</a>
		</div>
	</header>

	<!-- Main Full-Screen Split Canvas -->
	<main class="relative z-10 w-full max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-10 flex-1 flex items-center">
		<div class="w-full grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-center">
			<!-- Left Showcase Panel -->
			<section class="lg:col-span-6 space-y-6 order-2 lg:order-1">
				<div class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-orange-100 dark:bg-orange-500/15 border border-orange-200 dark:border-orange-500/30 text-orange-700 dark:text-orange-300 text-xs font-bold">
					<Sparkles class="w-3.5 h-3.5 text-amber-600 dark:text-amber-400" />
					<span>{t('ui_partner_command_center')}</span>
				</div>

				<div class="space-y-3">
					<h2 class="text-3xl sm:text-4xl font-black tracking-tight text-slate-900 dark:text-white leading-[1.15]">
						{t('ui_run_live_orders_store_payouts_from_one_hub')}
					</h2>
					<p class="text-sm sm:text-base text-muted-foreground/90 leading-relaxed max-w-xl">
						{t('ui_built_for_food_grocery_turbo_mart_pharmacy')}
					</p>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
					<div class="p-4 rounded-2xl bg-background/[0.04] border border-slate-200 dark:border-white/10 space-y-1.5">
						<Clock class="w-5 h-5 text-amber-600 dark:text-amber-400" />
						<div class="text-xs font-bold text-slate-900 dark:text-white">{t('realtime_kitchen_kds')}</div>
						<p class="text-[11px] text-muted-foreground leading-snug">
							{t('ui_instant_order_alerts_prep_time_tracking')}
						</p>
					</div>
					<div class="p-4 rounded-2xl bg-background/[0.04] border border-slate-200 dark:border-white/10 space-y-1.5">
						<CheckCircle2 class="w-5 h-5 text-emerald-600 dark:text-emerald-400" />
						<div class="text-xs font-bold text-slate-900 dark:text-white">{t('daily_auto_payout')}</div>
						<p class="text-[11px] text-muted-foreground leading-snug">
							{t('ui_transparent_ledger_fast_settlements')}
						</p>
					</div>
					<div class="p-4 rounded-2xl bg-background/[0.04] border border-slate-200 dark:border-white/10 space-y-1.5">
						<Flame class="w-5 h-5 text-rose-600 dark:text-rose-400" />
						<div class="text-xs font-bold text-slate-900 dark:text-white">{t('ui_smart_growth_ads')}</div>
						<p class="text-[11px] text-muted-foreground leading-snug">
							{t('ui_boost_orders_with_promos_featured_spots')}
						</p>
					</div>
				</div>

				<!-- New Merchant Registration Callout -->
				<div class="p-4 sm:p-5 rounded-2xl bg-gradient-to-br from-amber-500/15 via-orange-500/10 to-transparent border border-amber-200 dark:border-amber-500/30">
					<div class="flex items-center justify-between gap-4">
						<div class="flex items-center gap-3 min-w-0">
							<div class="w-11 h-11 rounded-xl bg-amber-100 dark:bg-amber-500/20 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0">
								<Store class="w-5 h-5" />
							</div>
							<div class="min-w-0">
								<div class="text-sm font-bold text-slate-900 dark:text-white tracking-tight">
									{t('want_to_become_a_partner_merchant')}
								</div>
								<div class="text-xs text-muted-foreground/80">
									{t('list_your_restaurant_or_store_on_kazi_to_grow_your')}
								</div>
							</div>
						</div>
						<a
							href="/merchant/register"
							class="px-4 py-2.5 rounded-xl bg-amber-500 hover:bg-amber-600 text-white text-xs font-bold transition-all shadow-md shadow-amber-500/20 shrink-0 flex items-center gap-1.5"
						>
							<span>{t('sign_up')}</span>
							<ArrowRight class="w-3.5 h-3.5" />
						</a>
					</div>
				</div>
			</section>

			<!-- Right Login Card -->
			<section class="lg:col-span-6 order-1 lg:order-2 w-full max-w-md mx-auto lg:ml-auto lg:mr-0">
				<div class="bg-background/[0.04] backdrop-blur-2xl border border-slate-200 dark:border-white/10 rounded-3xl p-7 sm:p-9 shadow-2xl relative overflow-hidden">
					<div class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-amber-500 via-orange-500 to-rose-500"></div>

					<div class="mb-6">
						<div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-orange-100 dark:bg-orange-500/15 border border-orange-200 dark:border-orange-500/30 text-orange-700 dark:text-orange-300 text-xs font-bold mb-3">
							<Store class="w-3.5 h-3.5 text-orange-600 dark:text-orange-400" />
							<span>{t('restaurant_partner_portal')}</span>
						</div>
						<h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
							{t('merchant_login')}
						</h1>
						<p class="text-xs sm:text-sm text-muted-foreground mt-1.5 leading-relaxed">
							{t('access_your_merchant_dashboard_to_manage_live_orde')}
						</p>
					</div>

					<form onsubmit={(e) => { e.preventDefault(); handleMerchantLogin(); }} class="space-y-4">
						<div class="space-y-1.5">
							<div class="relative z-20 flex items-center justify-between gap-2">
								<Label for="merchant-login-id" class="text-xs font-bold text-muted-foreground">
									{t('merchant_phone_or_email')}
								</Label>
								<CountrySwitcher tone="dark" />
							</div>
							<div class="relative">
								<Store class="w-4 h-4 text-muted-foreground absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
								<Input
									id="merchant-login-id"
									bind:value={loginInput}
									autocomplete="username"
									type="text"
									placeholder={`merchant@kazi.com / ${getCountryPlaceholders(country.code, country.current).phone}`}
									class="h-12 pl-10 pr-4 rounded-xl bg-background/[0.05] hover:bg-background/[0.09] focus:bg-background/[0.09] border-slate-300 dark:border-white/15 text-slate-900 dark:text-white caret-orange-400 placeholder:text-muted-foreground text-sm focus-visible:border-orange-500 focus-visible:ring-2 focus-visible:ring-orange-500/25"
								/>
							</div>
						</div>

						<div class="space-y-1.5">
							<Label for="merchant-login-pass" class="text-xs font-bold text-muted-foreground">
								{t('password')}
							</Label>
							<div class="relative">
								<Lock class="w-4 h-4 text-muted-foreground absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
								<Input
									id="merchant-login-pass"
									bind:value={loginPassword}
									autocomplete="current-password"
									type={showPassword ? 'text' : 'password'}
									placeholder={t('enter_merchant_password')}
									class="h-12 pl-10 pr-11 rounded-xl bg-background/[0.05] hover:bg-background/[0.09] focus:bg-background/[0.09] border-slate-300 dark:border-white/15 text-slate-900 dark:text-white caret-orange-400 placeholder:text-muted-foreground text-sm focus-visible:border-orange-500 focus-visible:ring-2 focus-visible:ring-orange-500/25"
								/>
								<button
									type="button"
									onclick={() => (showPassword = !showPassword)}
									aria-label={showPassword ? 'Hide password' : 'Show password'}
									title={showPassword ? 'Hide password' : 'Show password'}
									class="absolute right-3.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-slate-900 dark:hover:text-white transition-colors cursor-pointer"
								>
									{#if showPassword}
										<EyeOff class="w-4 h-4" />
									{:else}
										<Eye class="w-4 h-4" />
									{/if}
								</button>
							</div>
						</div>

						<Button
							type="submit"
							disabled={auth.loading}
							class="w-full h-12 rounded-xl bg-gradient-to-r from-amber-500 via-orange-600 to-rose-600 hover:from-amber-600 hover:to-rose-700 text-white font-bold text-sm shadow-lg shadow-orange-500/25 transition-all mt-2 cursor-pointer flex items-center justify-center gap-2"
						>
							{#if auth.loading}
								<Loader2 class="w-4 h-4 animate-spin" />
								<span>{t('verifying')}</span>
							{:else}
								<Store class="w-4 h-4" />
								<span>{t('enter_merchant_dashboard')}</span>
							{/if}
						</Button>

						<div class="text-center pt-1">
							<a
								href="/merchant/register"
								class="text-xs text-amber-600 dark:text-amber-400 hover:text-amber-700 dark:hover:text-amber-300 font-bold hover:underline inline-flex items-center justify-center gap-1.5 transition-colors"
							>
								<span>{t('new_here_register_your_store')}</span>
								<ArrowRight class="w-3.5 h-3.5" />
							</a>
						</div>
					</form>

					<!-- Cross Role Login Switcher -->
					<div class="mt-6 pt-5 border-t border-slate-200 dark:border-white/[0.08] space-y-2.5 text-center">
						<p class="text-[11px] text-muted-foreground font-semibold">
							{t('want_to_visit_other_portals')}
						</p>
						<div class="flex items-center justify-center gap-2 flex-wrap">
							<a
								href="/auth/login"
								class="px-3 py-1.5 rounded-xl bg-background/[0.05] hover:bg-background/[0.1] border border-slate-200 dark:border-white/10 text-xs text-muted-foreground font-medium transition-all flex items-center gap-1.5"
							>
								<User class="w-3.5 h-3.5 text-cyan-600 dark:text-cyan-400" />
								<span>{t('customer_login')}</span>
							</a>
							<a
								href="/rider/login"
								class="px-3 py-1.5 rounded-xl bg-background/[0.05] hover:bg-background/[0.1] border border-slate-200 dark:border-white/10 text-xs text-muted-foreground font-medium transition-all flex items-center gap-1.5"
							>
								<Bike class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
								<span>{t('rider_portal')}</span>
							</a>
							<a
								href="/admin/login"
								class="px-3 py-1.5 rounded-xl bg-background/[0.05] hover:bg-background/[0.1] border border-slate-200 dark:border-white/10 text-xs text-muted-foreground font-medium transition-all flex items-center gap-1.5"
							>
								<Shield class="w-3.5 h-3.5 text-violet-600 dark:text-violet-400" />
								<span>{t('admin_console')}</span>
							</a>
						</div>
					</div>
				</div>
			</section>
		</div>
	</main>

	<!-- Footer -->
	<footer class="relative z-10 py-4 text-center text-xs text-muted-foreground">
		<p>© 2026 KAZI SuperApp Merchant Network. {t('all_rights_reserved')}</p>
	</footer>
</div>
