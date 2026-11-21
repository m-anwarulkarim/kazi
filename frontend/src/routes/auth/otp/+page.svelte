<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import AuthAlert from '$lib/components/auth/AuthAlert.svelte';
	import AuthInput from '$lib/components/auth/AuthInput.svelte';
	import AuthShell from '$lib/components/auth/AuthShell.svelte';
	import GoogleSignIn from '$lib/components/auth/GoogleSignIn.svelte';
	import { afterLogin } from '$lib/auth/after-login';
	import { normalizeBdPhone, toAsciiDigits } from '$lib/auth/phone';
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
		const normalized = normalizeBdPhone(phone);
		if (!normalized) {
			phoneError = bn ? 'সঠিক মোবাইল নম্বর দিন (01XXXXXXXXX)' : 'Enter a valid mobile number (01XXXXXXXXX)';
			return;
		}
		const result = await auth.sendOtp(normalized);
		if (result.success) {
			sentTo = normalized;
			code = '';
			toast.success(bn ? 'কোড পাঠানো হয়েছে' : 'Code sent');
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
			codeError = bn ? '৬ সংখ্যার কোডটি দিন' : 'Enter the 6-digit code';
			return;
		}
		verifying = true;
		try {
			const result = await auth.verifyOtp(sentTo, digits);
			if (result.success) {
				toast.success(bn ? 'লগইন সফল হয়েছে' : 'You are signed in');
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
	<title>{bn ? 'OTP দিয়ে লগইন' : 'Sign in with OTP'} | KAZI SuperApp</title>
</svelte:head>

<AuthShell active="otp" title={bn ? 'OTP দিয়ে লগইন' : 'Sign in with an OTP code'} subtitle={sentTo ? (bn ? `${sentTo} নম্বরে পাঠানো কোডটি দিন` : `Enter the code sent to ${sentTo}`) : bn ? 'পাসওয়ার্ড ছাড়াই, ফোনে পাঠানো কোড দিয়ে' : 'No password needed — just the code we text you'}>
	<AuthAlert {feedback} variant="light" onDismiss={() => (feedback = null)} />

	{#if !sentTo}
		<form onsubmit={sendCode} class="mt-4 space-y-4" novalidate>
			<AuthInput
				id="otp-phone"
				label={bn ? 'মোবাইল নম্বর' : 'Mobile number'}
				bind:value={phone}
				type="tel"
				icon={Phone}
				autocomplete="tel"
				inputmode="tel"
				placeholder="01XXXXXXXXX"
				error={phoneError}
				valid={normalizeBdPhone(phone) !== null}
				oninput={clear}
				autofocus
			/>
			<Button type="submit" disabled={auth.loading} class="h-11 w-full cursor-pointer rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-sm font-bold text-white shadow-md hover:brightness-125">
				{#if auth.loading}
					<Loader2 class="mr-2 h-4 w-4 animate-spin" aria-hidden="true" />{bn ? 'পাঠানো হচ্ছে…' : 'Sending…'}
				{:else}
					<MessageSquare class="mr-2 h-4 w-4" aria-hidden="true" />{bn ? 'কোড পাঠান' : 'Send code'}
				{/if}
			</Button>
		</form>
	{:else}
		<form onsubmit={verify} class="mt-4 space-y-4" novalidate>
			<AuthInput
				id="otp-code"
				label={bn ? 'ভেরিফিকেশন কোড' : 'Verification code'}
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
					<Loader2 class="mr-2 h-4 w-4 animate-spin" aria-hidden="true" />{bn ? 'যাচাই হচ্ছে…' : 'Verifying…'}
				{:else}
					<Shield class="mr-2 h-4 w-4" aria-hidden="true" />{bn ? 'যাচাই করুন' : 'Verify'}
				{/if}
			</Button>

			<div class="flex items-center justify-between text-xs">
				<button type="button" onclick={() => { sentTo = null; code = ''; clear(); }} class="cursor-pointer font-semibold text-slate-500 hover:underline dark:text-slate-400">
					{bn ? '← নম্বর পরিবর্তন করুন' : '← Change number'}
				</button>
				{#if auth.otpCountdown > 0}
					<span class="text-slate-500 dark:text-slate-400" aria-live="polite">{bn ? `${auth.otpCountdown} সেকেন্ড পরে আবার পাঠানো যাবে` : `Resend in ${auth.otpCountdown}s`}</span>
				{:else}
					<button type="button" onclick={() => sendCode()} disabled={auth.loading} class="inline-flex cursor-pointer items-center gap-1 font-bold text-violet-600 hover:underline disabled:opacity-50 dark:text-violet-400">
						<RefreshCw class="h-3 w-3" aria-hidden="true" />{bn ? 'আবার কোড পাঠান' : 'Resend code'}
					</button>
				{/if}
			</div>
		</form>
	{/if}

	<GoogleSignIn onSuccess={() => afterLogin(redirect)} onFeedback={(f) => (feedback = f)} />
</AuthShell>
