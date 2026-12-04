<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import AuthInput from '$lib/components/auth/AuthInput.svelte';
	import AuthShell from '$lib/components/auth/AuthShell.svelte';
	import GoogleSignIn from '$lib/components/auth/GoogleSignIn.svelte';
	import { afterLogin } from '$lib/auth/after-login';
	import { getBrowserPasskeyAssertion, isPasskeySupported } from '$lib/auth/passkey';
	import { api } from '$lib/api';
	import { looksLikeEmail, normalizeBdPhone, normalizePhone, normalizePhoneForCountry } from '$lib/auth/phone';
	import { country } from '$lib/stores/country.svelte';
	import CountrySwitcher from '$lib/components/shared/country-switcher.svelte';
	import { describeAuthFailure, toastAuthFeedback } from '$lib/auth/login-feedback';
	import { Phone, Lock, ArrowRight, Loader2, Fingerprint } from 'lucide-svelte';

	const bn = $derived(i18n.isBangla);
	const redirect = $derived(page.url.searchParams.get('redirect'));

	let identifier = $state('');
	let password = $state('');
	let errors = $state<{ identifier?: string; password?: string }>({});
	let passkeyLoading = $state(false);
	let passkeySupported = $state(false);

	async function loginWithPasskey() {
		clear();
		passkeyLoading = true;
		try {
			const optRes = await api.post<{ challenge_id: string; options: any }>('/auth/passkeys/login/options', {
				identifier: identifier.trim()
			});
			if (!optRes.success || !optRes.data) {
				toast.error(optRes.error || 'Could not initialize passkey');
				return;
			}
			const assertion = await getBrowserPasskeyAssertion(optRes.data.options);
			const verRes = await api.post<any>('/auth/passkeys/login/verify', {
				challenge_id: optRes.data.challenge_id,
				...assertion
			});
			if (verRes.success && verRes.data) {
				auth.setSession(verRes.data);
				toast.success(bn ? 'Passkey দিয়ে সফলভাবে লগইন হয়েছে!' : 'Signed in securely with Passkey!');
				afterLogin(redirect);
			} else {
				toast.error(verRes.error || 'Passkey verification failed');
			}
		} catch (e: any) {
			toast.error(e?.message || (bn ? 'Passkey লগইন বাতিল বা ব্যর্থ হয়েছে' : 'Passkey sign-in failed'));
		} finally {
			passkeyLoading = false;
		}
	}

	function clear() {
		errors = {};
	}

	/** Email stays as typed; phones use country-aware E.164 normalization (+44/+1 for GB/US, 01XXXXXXXXX for BD). */
	function resolveIdentifier(): string | null {
		const v = identifier.trim();
		if (v.includes('@')) return looksLikeEmail(v) ? v : null;
		return normalizePhoneForCountry(v, country.code) ?? normalizePhone(v) ?? normalizeBdPhone(v);
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		clear();
		if (!identifier.trim()) errors.identifier = t('enter_your_phone_number_or_email_19');
		else if (!resolveIdentifier()) errors.identifier = t('enter_a_valid_phone_number_01xxxxxxxxx_or_email');
		if (!password) errors.password = t('enter_your_password_20');
		if (errors.identifier || errors.password) {
			toast.error(errors.identifier || errors.password || t('enter_your_phone_number_or_email_19'));
			return;
		}

		// The password is sent exactly as typed: a space can be part of it.
		const result = await auth.login(resolveIdentifier()!, password);
		if (result.success) {
			toast.success(t('welcome_back_you_are_signed_in'));
			afterLogin(redirect);
		} else {
			toastAuthFeedback(toast, describeAuthFailure({ status: result.status, code: result.code, message: result.error }, bn), goto);
		}
	}

	onMount(() => {
		passkeySupported = isPasskeySupported();
		if (auth.isLoggedIn) afterLogin(redirect);
	});
</script>

<svelte:head>
	<title>{t('co_sign_in')} | KAZI SuperApp</title>
</svelte:head>

<AuthShell active="login" title={t('welcome_back')} subtitle={t('sign_in_with_your_phone_or_email_and_password')}>
	<form onsubmit={submit} class="space-y-4" novalidate>
		<div class="relative z-20 flex items-center justify-between gap-2">
			<span class="text-xs font-bold text-slate-500 dark:text-slate-400">{t('phone_number_or_email')}</span>
			<CountrySwitcher />
		</div>
		<AuthInput
			id="login-identifier"
			label={t('phone_number_or_email')}
			bind:value={identifier}
			icon={Phone}
			autocomplete="username"
			inputmode="text"
			placeholder={country.isBd ? '01XXXXXXXXX / you@example.com' : `${country.current.config.phone_example ?? '+447123456789'} / you@example.com`}
			error={errors.identifier}
			oninput={clear}
			autofocus
		/>
		<AuthInput
			id="login-password"
			label={t('password')}
			bind:value={password}
			type="password"
			icon={Lock}
			autocomplete="current-password"
			placeholder={t('enter_your_password_20')}
			error={errors.password}
			labelAside={{ href: '/forgot-password', text: t('forgot_password_21') }}
			oninput={clear}
		/>

		<Button type="submit" disabled={auth.loading} class="h-11 w-full cursor-pointer rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-sm font-bold text-white shadow-md hover:brightness-125">
			{#if auth.loading}
				<Loader2 class="mr-2 h-4 w-4 animate-spin" aria-hidden="true" />{t('signing_in_22')}
			{:else}
				<ArrowRight class="mr-2 h-4 w-4" aria-hidden="true" />{t('co_sign_in')}
			{/if}
		</Button>
	</form>

	<GoogleSignIn onSuccess={() => afterLogin(redirect)} onFeedback={(f) => { if (f) toastAuthFeedback(toast, f, goto); }} />

	{#if passkeySupported}
		<div class="mt-3">
			<Button
				type="button"
				variant="outline"
				disabled={passkeyLoading}
				onclick={loginWithPasskey}
				class="h-11 w-full rounded-2xl border-slate-200 dark:border-slate-700 text-xs font-bold gap-2 cursor-pointer"
			>
				{#if passkeyLoading}
					<Loader2 class="w-4 h-4 animate-spin" />
				{:else}
					<Fingerprint class="w-4 h-4 text-[#00EB79]" />
				{/if}
				<span>{bn ? 'Passkey / বায়োমেট্রিক দিয়ে লগইন করুন' : 'Sign in with Passkey / Biometrics'}</span>
			</Button>
		</div>
	{/if}

	<p class="mt-5 text-center text-xs text-slate-500 dark:text-slate-400">
		{t('no_password_handy')}
		<a href="/auth/otp{redirect ? `?redirect=${encodeURIComponent(redirect)}` : ''}" class="font-bold text-violet-600 hover:underline dark:text-violet-400">{t('sign_in_with_an_otp_code')}</a>
	</p>
</AuthShell>
