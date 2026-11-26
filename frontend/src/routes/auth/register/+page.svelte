<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { auth } from '$lib/stores/auth.svelte';
	import { pixel } from '$lib/utils/pixel';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import AuthAlert from '$lib/components/auth/AuthAlert.svelte';
	import AuthInput from '$lib/components/auth/AuthInput.svelte';
	import AuthShell from '$lib/components/auth/AuthShell.svelte';
	import GoogleSignIn from '$lib/components/auth/GoogleSignIn.svelte';
	import { afterLogin } from '$lib/auth/after-login';
	import { looksLikeEmail, normalizeBdPhone, normalizePhoneForCountry, passwordStrength } from '$lib/auth/phone';
	import { country } from '$lib/stores/country.svelte';
	import CountrySwitcher from '$lib/components/shared/country-switcher.svelte';
	import { describeAuthFailure, type AuthFeedback } from '$lib/auth/login-feedback';
	import { getPendingReferral, clearPendingReferral } from '$lib/utils/referral';
	import { User, Phone, Mail, Lock, UserPlus, Loader2, Gift } from 'lucide-svelte';

	const bn = $derived(i18n.isBangla);
	const redirect = $derived(page.url.searchParams.get('redirect'));

	let name = $state('');
	let phone = $state('');
	let email = $state('');
	let password = $state('');
	let feedback = $state<AuthFeedback | null>(null);
	let errors = $state<{ name?: string; phone?: string; email?: string; password?: string }>({});

	// Deep-link capture: if the visitor arrived via a `?ref=CODE` link, the code is already
	// validated and waiting in localStorage (see $lib/utils/referral.ts + root layout) — show a
	// confirmation strip instead of a code input. Otherwise fall back to a manual, optional field
	// for people who got a code verbally or via screenshot rather than a clickable link.
	let pendingReferral = $state(getPendingReferral());
	let manualReferralCode = $state('');
	let showManualReferralInput = $state(false);

	const strength = $derived(passwordStrength(password));
	const strengthLabel = $derived(
		[t('at_least_6_characters'), t('weak'), t('fair'), t('good'), t('strong')][strength]
	);
	const strengthColor = ['bg-slate-300', 'bg-rose-500', 'bg-amber-500', 'bg-lime-500', 'bg-emerald-500'];

	function clear() {
		feedback = null;
		errors = {};
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		clear();
		const normalized = normalizePhoneForCountry(phone, country.code);
		if (name.trim().length < 2) errors.name = t('enter_your_name_at_least_2_characters');
		if (!normalized) errors.phone = t('enter_a_valid_mobile_number_for_your_country');
		if (email.trim() && !looksLikeEmail(email)) errors.email = t('that_email_does_not_look_right');
		if (password.length < 6) errors.password = t('a_password_needs_at_least_6_characters');
		if (Object.keys(errors).length) return;

		const payload: { full_name: string; phone: string; password: string; country_code?: string; email?: string; referral_code?: string } = {
			full_name: name.trim(),
			phone: normalized!,
			country_code: country.code,
			password
		};
		if (email.trim()) payload.email = email.trim();
		const referralCode = pendingReferral?.code || manualReferralCode.trim();
		if (referralCode) payload.referral_code = referralCode;

		const result = await auth.register(payload);
		if (result.success) {
			pixel.trackCompleteRegistration('phone_signup');
			if (referralCode) clearPendingReferral();
			toast.success(t('account_created_welcome'));
			afterLogin(redirect);
		} else {
			feedback = describeAuthFailure({ status: result.status, code: result.code, message: result.error }, bn);
		}
	}

	onMount(() => {
		if (auth.isLoggedIn) afterLogin(redirect);
	});
</script>

<svelte:head>
	<title>{t('create_account')} | KAZI SuperApp</title>
</svelte:head>

<AuthShell active="register" title={t('create_your_account')} subtitle={t('free_and_it_takes_under_a_minute')}>
	<form onsubmit={submit} class="space-y-4" novalidate>
		<AuthAlert {feedback} variant="light" onDismiss={() => (feedback = null)} />

		<AuthInput id="reg-name" label={t('full_name_25')} bind:value={name} icon={User} autocomplete="name" placeholder={t('co_name')} error={errors.name} oninput={clear} autofocus />
		<div class="flex items-center justify-between gap-2">
			<span class="text-xs font-bold text-slate-500">{t('mobile_number_23')}</span>
			<CountrySwitcher class="scale-90" />
		</div>
		<AuthInput id="reg-phone" label={t('mobile_number_23')} bind:value={phone} type="tel" icon={Phone} autocomplete="tel" inputmode="tel" placeholder={country.current.config.phone_example ?? "01XXXXXXXXX"} error={errors.phone} valid={normalizePhoneForCountry(phone, country.code) !== null} oninput={clear} />
		<AuthInput id="reg-email" label={t('email_optional')} bind:value={email} type="email" icon={Mail} autocomplete="email" inputmode="email" placeholder="you@gmail.com" error={errors.email} oninput={clear} />

		{#if pendingReferral}
			<div class="flex items-center gap-2 rounded-xl bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200 dark:border-emerald-800 px-3 py-2 text-xs font-semibold text-emerald-700 dark:text-emerald-300">
				<Gift class="h-4 w-4 shrink-0" aria-hidden="true" />
				{bn
					? `${pendingReferral.referrerName || 'একজন বন্ধু'} আপনাকে ইনভাইট করেছেন`
					: `Invited by ${pendingReferral.referrerName || 'a friend'}`}
			</div>
		{:else if showManualReferralInput}
			<AuthInput
				id="reg-referral"
				label={bn ? 'রেফারেল কোড' : 'Referral code'}
				bind:value={manualReferralCode}
				icon={Gift}
				placeholder="KAZIXXXXXXXX"
			/>
		{:else}
			<button
				type="button"
				onclick={() => (showManualReferralInput = true)}
				class="text-xs font-semibold text-violet-600 dark:text-violet-400 hover:underline"
			>
				{bn ? 'রেফারেল কোড আছে?' : 'Have a referral code?'}
			</button>
		{/if}
		<div>
			<AuthInput id="reg-password" label={t('password')} bind:value={password} type="password" icon={Lock} autocomplete="new-password" placeholder={t('at_least_6_characters')} error={errors.password} oninput={clear} />
			{#if password}
				<div class="mt-2 flex items-center gap-2" aria-live="polite">
					<div class="flex h-1.5 flex-1 gap-1" aria-hidden="true">
						{#each [1, 2, 3, 4] as seg}
							<span class="flex-1 rounded-full {strength >= seg ? strengthColor[strength] : 'bg-slate-200 dark:bg-white/10'}"></span>
						{/each}
					</div>
					<span class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">{strengthLabel}</span>
				</div>
			{/if}
		</div>

		<Button type="submit" disabled={auth.loading} class="h-11 w-full cursor-pointer rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-sm font-bold text-white shadow-md hover:brightness-125">
			{#if auth.loading}
				<Loader2 class="mr-2 h-4 w-4 animate-spin" aria-hidden="true" />{t('creating')}
			{:else}
				<UserPlus class="mr-2 h-4 w-4" aria-hidden="true" />{t('create_account')}
			{/if}
		</Button>
	</form>

	<GoogleSignIn onSuccess={() => afterLogin(redirect)} onFeedback={(f) => (feedback = f)} />

	<p class="mt-5 text-center text-xs text-slate-500 dark:text-slate-400">
		{t('already_have_an_account')}
		<a href="/auth/login{redirect ? `?redirect=${encodeURIComponent(redirect)}` : ''}" class="font-bold text-violet-600 hover:underline dark:text-violet-400">{t('co_sign_in')}</a>
	</p>
</AuthShell>
