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
	import { looksLikeEmail, normalizeBdPhone, passwordStrength } from '$lib/auth/phone';
	import { describeAuthFailure, type AuthFeedback } from '$lib/auth/login-feedback';
	import { User, Phone, Mail, Lock, UserPlus, Loader2 } from 'lucide-svelte';

	const bn = $derived(i18n.isBangla);
	const redirect = $derived(page.url.searchParams.get('redirect'));

	let name = $state('');
	let phone = $state('');
	let email = $state('');
	let password = $state('');
	let feedback = $state<AuthFeedback | null>(null);
	let errors = $state<{ name?: string; phone?: string; email?: string; password?: string }>({});

	const strength = $derived(passwordStrength(password));
	const strengthLabel = $derived(
		[bn ? 'অন্তত ৬ অক্ষর' : 'At least 6 characters', bn ? 'দুর্বল' : 'Weak', bn ? 'মোটামুটি' : 'Fair', bn ? 'ভালো' : 'Good', bn ? 'শক্তিশালী' : 'Strong'][strength]
	);
	const strengthColor = ['bg-slate-300', 'bg-rose-500', 'bg-amber-500', 'bg-lime-500', 'bg-emerald-500'];

	function clear() {
		feedback = null;
		errors = {};
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		clear();
		const normalized = normalizeBdPhone(phone);
		if (name.trim().length < 2) errors.name = bn ? 'আপনার নাম লিখুন (কমপক্ষে ২ অক্ষর)' : 'Enter your name (at least 2 characters)';
		if (!normalized) errors.phone = bn ? 'সঠিক মোবাইল নম্বর দিন (01XXXXXXXXX)' : 'Enter a valid mobile number (01XXXXXXXXX)';
		if (email.trim() && !looksLikeEmail(email)) errors.email = bn ? 'ইমেইলের ফরম্যাট সঠিক নয়' : 'That email does not look right';
		if (password.length < 6) errors.password = bn ? 'পাসওয়ার্ড কমপক্ষে ৬ অক্ষরের হতে হবে' : 'A password needs at least 6 characters';
		if (Object.keys(errors).length) return;

		const payload: { full_name: string; phone: string; password: string; email?: string } = {
			full_name: name.trim(),
			phone: normalized!,
			password
		};
		if (email.trim()) payload.email = email.trim();

		const result = await auth.register(payload);
		if (result.success) {
			toast.success(bn ? 'অ্যাকাউন্ট তৈরি হয়েছে! স্বাগতম' : 'Account created! Welcome');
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
	<title>{bn ? 'নতুন অ্যাকাউন্ট' : 'Create account'} | KAZI SuperApp</title>
</svelte:head>

<AuthShell active="register" title={bn ? 'নতুন অ্যাকাউন্ট' : 'Create your account'} subtitle={bn ? 'বিনামূল্যে, এক মিনিটেরও কম সময়ে' : 'Free, and it takes under a minute'}>
	<form onsubmit={submit} class="space-y-4" novalidate>
		<AuthAlert {feedback} variant="light" onDismiss={() => (feedback = null)} />

		<AuthInput id="reg-name" label={bn ? 'পূর্ণ নাম' : 'Full name'} bind:value={name} icon={User} autocomplete="name" placeholder={bn ? 'আপনার নাম' : 'Your name'} error={errors.name} oninput={clear} autofocus />
		<AuthInput id="reg-phone" label={bn ? 'মোবাইল নম্বর' : 'Mobile number'} bind:value={phone} type="tel" icon={Phone} autocomplete="tel" inputmode="tel" placeholder="01XXXXXXXXX" error={errors.phone} valid={normalizeBdPhone(phone) !== null} oninput={clear} />
		<AuthInput id="reg-email" label={bn ? 'ইমেইল (ঐচ্ছিক)' : 'Email (optional)'} bind:value={email} type="email" icon={Mail} autocomplete="email" inputmode="email" placeholder="you@gmail.com" error={errors.email} oninput={clear} />
		<div>
			<AuthInput id="reg-password" label={bn ? 'পাসওয়ার্ড' : 'Password'} bind:value={password} type="password" icon={Lock} autocomplete="new-password" placeholder={bn ? 'কমপক্ষে ৬ অক্ষর' : 'At least 6 characters'} error={errors.password} oninput={clear} />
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
				<Loader2 class="mr-2 h-4 w-4 animate-spin" aria-hidden="true" />{bn ? 'তৈরি হচ্ছে…' : 'Creating…'}
			{:else}
				<UserPlus class="mr-2 h-4 w-4" aria-hidden="true" />{bn ? 'অ্যাকাউন্ট তৈরি করুন' : 'Create account'}
			{/if}
		</Button>
	</form>

	<GoogleSignIn onSuccess={() => afterLogin(redirect)} onFeedback={(f) => (feedback = f)} />

	<p class="mt-5 text-center text-xs text-slate-500 dark:text-slate-400">
		{bn ? 'আগেই অ্যাকাউন্ট আছে?' : 'Already have an account?'}
		<a href="/auth/login{redirect ? `?redirect=${encodeURIComponent(redirect)}` : ''}" class="font-bold text-violet-600 hover:underline dark:text-violet-400">{bn ? 'লগইন করুন' : 'Sign in'}</a>
	</p>
</AuthShell>
