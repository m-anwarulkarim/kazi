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
	import { looksLikeEmail, normalizeBdPhone } from '$lib/auth/phone';
	import { describeAuthFailure, type AuthFeedback } from '$lib/auth/login-feedback';
	import { Phone, Lock, ArrowRight, Loader2 } from 'lucide-svelte';

	const bn = $derived(i18n.isBangla);
	const redirect = $derived(page.url.searchParams.get('redirect'));

	let identifier = $state('');
	let password = $state('');
	let feedback = $state<AuthFeedback | null>(null);
	let errors = $state<{ identifier?: string; password?: string }>({});

	function clear() {
		feedback = null;
		errors = {};
	}

	/** Email stays as typed; a phone is normalised to 01XXXXXXXXX. */
	function resolveIdentifier(): string | null {
		const v = identifier.trim();
		if (v.includes('@')) return looksLikeEmail(v) ? v : null;
		return normalizeBdPhone(v);
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		clear();
		if (!identifier.trim()) errors.identifier = bn ? 'ফোন নম্বর বা ইমেইল দিন' : 'Enter your phone number or email';
		else if (!resolveIdentifier()) errors.identifier = bn ? 'সঠিক ফোন নম্বর (01XXXXXXXXX) বা ইমেইল দিন' : 'Enter a valid phone number (01XXXXXXXXX) or email';
		if (!password) errors.password = bn ? 'পাসওয়ার্ড দিন' : 'Enter your password';
		if (errors.identifier || errors.password) return;

		// The password is sent exactly as typed: a space can be part of it.
		const result = await auth.login(resolveIdentifier()!, password);
		if (result.success) {
			toast.success(bn ? 'স্বাগতম! লগইন সফল হয়েছে' : 'Welcome back! You are signed in');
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
	<title>{bn ? 'লগইন' : 'Sign in'} | KAZI SuperApp</title>
</svelte:head>

<AuthShell active="login" title={bn ? 'আবার স্বাগতম!' : 'Welcome back!'} subtitle={bn ? 'ফোন নম্বর বা ইমেইল ও পাসওয়ার্ড দিয়ে লগইন করুন' : 'Sign in with your phone or email and password'}>
	<form onsubmit={submit} class="space-y-4" novalidate>
		<AuthAlert {feedback} variant="light" onDismiss={() => (feedback = null)} />

		<AuthInput
			id="login-identifier"
			label={bn ? 'ফোন নম্বর অথবা ইমেইল' : 'Phone number or email'}
			bind:value={identifier}
			icon={Phone}
			autocomplete="username"
			inputmode="text"
			placeholder="01XXXXXXXXX / you@example.com"
			error={errors.identifier}
			oninput={clear}
			autofocus
		/>
		<AuthInput
			id="login-password"
			label={bn ? 'পাসওয়ার্ড' : 'Password'}
			bind:value={password}
			type="password"
			icon={Lock}
			autocomplete="current-password"
			placeholder={bn ? 'পাসওয়ার্ড দিন' : 'Enter your password'}
			error={errors.password}
			labelAside={{ href: '/forgot-password', text: bn ? 'পাসওয়ার্ড ভুলে গেছেন?' : 'Forgot password?' }}
			oninput={clear}
		/>

		<Button type="submit" disabled={auth.loading} class="h-11 w-full cursor-pointer rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-sm font-bold text-white shadow-md hover:brightness-125">
			{#if auth.loading}
				<Loader2 class="mr-2 h-4 w-4 animate-spin" aria-hidden="true" />{bn ? 'লগইন হচ্ছে…' : 'Signing in…'}
			{:else}
				<ArrowRight class="mr-2 h-4 w-4" aria-hidden="true" />{bn ? 'লগইন করুন' : 'Sign in'}
			{/if}
		</Button>
	</form>

	<GoogleSignIn onSuccess={() => afterLogin(redirect)} onFeedback={(f) => (feedback = f)} />

	<p class="mt-5 text-center text-xs text-slate-500 dark:text-slate-400">
		{bn ? 'পাসওয়ার্ড মনে নেই?' : 'No password handy?'}
		<a href="/auth/otp{redirect ? `?redirect=${encodeURIComponent(redirect)}` : ''}" class="font-bold text-violet-600 hover:underline dark:text-violet-400">{bn ? 'OTP দিয়ে লগইন করুন' : 'Sign in with an OTP code'}</a>
	</p>
</AuthShell>
