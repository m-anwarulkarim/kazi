<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import AuthAlert from '$lib/components/auth/AuthAlert.svelte';
	import AuthInput from '$lib/components/auth/AuthInput.svelte';
	import AuthShell from '$lib/components/auth/AuthShell.svelte';
	import GoogleSignIn from '$lib/components/auth/GoogleSignIn.svelte';
	import { afterLogin } from '$lib/auth/after-login';
	import { normalizeBdPhone, normalizePhone, normalizePhoneForCountry, toAsciiDigits } from '$lib/auth/phone';
	import { country } from '$lib/stores/country.svelte';
	import CountrySwitcher from '$lib/components/shared/country-switcher.svelte';
	import { describeAuthFailure, type AuthFeedback } from '$lib/auth/login-feedback';
	import { Phone, MessageSquare, Shield, Loader2, RefreshCw } from 'lucide-svelte';

	const bn = $derived(i18n.isBangla);
	const redirect = $derived(page.url.searchParams.get('redirect'));

	let phone = $state('');
	let code = $state('');
	let sentTo = $state<string | null>(null); // normalised number the code went to
	let feedback = $state<AuthFeedback | null>(null);
	let phoneError = $state('');
	let codeError = $state('');
	let verifying = false;

	const clear = () => {
		feedback = null;
		phoneError = '';
		codeError = '';
	};

	async function sendCode(e?: SubmitEvent) {
		e?.preventDefault();
		clear();
		const normalized = normalizePhoneForCountry(phone, country.code) ?? normalizePhone(phone) ?? normalizeBdPhone(phone);
		if (!normalized) {
			phoneError = t('enter_a_valid_mobile_number_for_your_country');
			return;
		}
		const result = await auth.sendOtp(normalized);
		if (result.success) {
			sentTo = normalized;
			code = '';
			toast.success(t('code_sent'));
		} else {
			feedback = describeAuthFailure({ status: result.status, code: result.code, message: result.error }, bn);
		}
	}

	async function verify(e?: SubmitEvent) {
		e?.preventDefault();
		if (verifying || !sentTo) return;
		clear();
		const digits = toAsciiDigits(code).replace(/\D/g, '');
		if (digits.length !== 6) {
			codeError = t('enter_the_6digit_code');
			return;
		}
		verifying = true;
		try {
			const result = await auth.verifyOtp(sentTo, digits);
			if (result.success) {
				toast.success(t('you_are_signed_in'));
				afterLogin(redirect);
			} else {
				feedback = describeAuthFailure({ status: result.status, code: result.code, message: result.error }, bn);
			}
		} finally {
			verifying = false;
		}
	}

	// Submit by itself as soon as the sixth digit is typed.
	function onCodeInput() {
		clear();
		code = toAsciiDigits(code).replace(/\D/g, '').slice(0, 6);
		if (code.length === 6) void verify();
	}

	onMount(() => {
		if (auth.isLoggedIn) afterLogin(redirect);
	});
</script>

<svelte:head>
	<title>{t('sign_in_with_otp')} | KAZI SuperApp</title>
</svelte:head>

<AuthShell active="otp" title={t('sign_in_with_an_otp_code')} subtitle={sentTo ? (bn ? `${sentTo} নম্বরে পাঠানো কোডটি দিন` : `Enter the code sent to ${sentTo}`) : t('no_password_needed_just_the_code_we_text_you')}>
	<AuthAlert {feedback} variant="light" onDismiss={() => (feedback = null)} />

	{#if !sentTo}
		<form onsubmit={sendCode} class="mt-4 space-y-4" novalidate>
			<div class="flex items-center justify-between gap-2">
				<span class="text-xs font-bold text-slate-500">{t('mobile_number_23')}</span>
				<CountrySwitcher class="scale-90" />
			</div>
			<AuthInput
				id="otp-phone"
				label={t('mobile_number_23')}
				bind:value={phone}
				type="tel"
				icon={Phone}
				autocomplete="tel"
				inputmode="tel"
				placeholder={country.current.config.phone_example ?? '01XXXXXXXXX'}
				error={phoneError}
				valid={(normalizePhoneForCountry(phone, country.code) ?? normalizePhone(phone) ?? normalizeBdPhone(phone)) !== null}
				oninput={clear}
				autofocus
			/>
			<Button type="submit" disabled={auth.loading} class="h-11 w-full cursor-pointer rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-sm font-bold text-white shadow-md hover:brightness-125">
				{#if auth.loading}
					<Loader2 class="mr-2 h-4 w-4 animate-spin" aria-hidden="true" />{t('sending_153')}
				{:else}
					<MessageSquare class="mr-2 h-4 w-4" aria-hidden="true" />{t('send_code')}
				{/if}
			</Button>
		</form>
	{:else}
		<form onsubmit={verify} class="mt-4 space-y-4" novalidate>
			<AuthInput
				id="otp-code"
				label={t('verification_code')}
				bind:value={code}
				icon={Shield}
				autocomplete="one-time-code"
				inputmode="numeric"
				maxlength={6}
				placeholder="• • • • • •"
				error={codeError}
				oninput={onCodeInput}
				autofocus
			/>
			<Button type="submit" disabled={auth.loading} class="h-11 w-full cursor-pointer rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-sm font-bold text-white shadow-md hover:brightness-125">
				{#if auth.loading}
					<Loader2 class="mr-2 h-4 w-4 animate-spin" aria-hidden="true" />{t('verifying_24')}
				{:else}
					<Shield class="mr-2 h-4 w-4" aria-hidden="true" />{t('verify')}
				{/if}
			</Button>

			<div class="flex items-center justify-between text-xs">
				<button type="button" onclick={() => { sentTo = null; code = ''; clear(); }} class="cursor-pointer font-semibold text-slate-500 hover:underline dark:text-slate-400">
					{t('change_number')}
				</button>
				{#if auth.otpCountdown > 0}
					<span class="text-slate-500 dark:text-slate-400" aria-live="polite">{bn ? `${auth.otpCountdown} সেকেন্ড পরে আবার পাঠানো যাবে` : `Resend in ${auth.otpCountdown}s`}</span>
				{:else}
					<button type="button" onclick={() => sendCode()} disabled={auth.loading} class="inline-flex cursor-pointer items-center gap-1 font-bold text-violet-600 hover:underline disabled:opacity-50 dark:text-violet-400">
						<RefreshCw class="h-3 w-3" aria-hidden="true" />{t('resend_code')}
					</button>
				{/if}
			</div>
		</form>
	{/if}

	<GoogleSignIn onSuccess={() => afterLogin(redirect)} onFeedback={(f) => (feedback = f)} />
</AuthShell>
