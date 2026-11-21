<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import LanguageSwitcher from '$lib/components/layout/language-switcher.svelte';
	import { Phone, Lock, KeyRound, Eye, EyeOff, ArrowLeft, CheckCircle2, Loader2, Flame } from 'lucide-svelte';

	let step = $state<'phone' | 'reset' | 'done'>('phone');
	let phone = $state('');
	let code = $state('');
	let newPassword = $state('');
	let confirmPassword = $state('');
	let showPass = $state(false);
	let loading = $state(false);

	async function handleSendOtp() {
		const cleaned = phone.trim();
		if (!cleaned || cleaned.length < 11) {
			toast.error(i18n.isBangla ? 'সঠিক ১১ সংখ্যার ফোন নম্বর দিন' : 'Enter a valid 11-digit phone number');
			return;
		}
		loading = true;
		try {
			const res = await api.post('/auth/otp/send', { phone: cleaned });
			if (res.success) {
				toast.success(i18n.isBangla ? 'আপনার ফোনে ৬ সংখ্যার OTP পাঠানো হয়েছে' : '6-digit OTP code sent to your phone');
				step = 'reset';
			} else {
				toast.error(res.error || (i18n.isBangla ? 'OTP পাঠানো যায়নি' : 'Failed to send OTP'));
			}
		} catch (e: any) {
			toast.error(e?.message || (i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server'));
		} finally {
			loading = false;
		}
	}

	async function handleResetPassword() {
		if (code.trim().length !== 6) {
			toast.error(i18n.isBangla ? '৬ সংখ্যার OTP কোড দিন' : 'Enter the 6-digit OTP code');
			return;
		}
		if (newPassword.length < 6) {
			toast.error(i18n.isBangla ? 'নতুন পাসওয়ার্ড কমপক্ষে ৬ অক্ষরের হতে হবে' : 'Password must be at least 6 characters');
			return;
		}
		if (newPassword !== confirmPassword) {
			toast.error(i18n.isBangla ? 'দুটি পাসওয়ার্ড এক হয়নি' : 'Passwords do not match');
			return;
		}
		loading = true;
		try {
			const res = await api.post('/auth/reset-password', {
				phone: phone.trim(),
				code: code.trim(),
				new_password: newPassword
			});
			if (res.success) {
				toast.success(i18n.isBangla ? 'পাসওয়ার্ড সফলভাবে পরিবর্তন হয়েছে!' : 'Password reset successfully!');
				step = 'done';
			} else {
				toast.error(res.error || (i18n.isBangla ? 'পাসওয়ার্ড রিসেট করা যায়নি' : 'Failed to reset password'));
			}
		} catch (e: any) {
			toast.error(e?.message || (i18n.isBangla ? 'ভুল OTP অথবা মেয়াদ শেষ হয়ে গেছে' : 'Invalid or expired OTP'));
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'পাসওয়ার্ড রিসেট | KAZI SuperApp' : 'Reset Password | KAZI SuperApp'}</title>
</svelte:head>

<div class="min-h-[calc(100vh-140px)] flex items-center justify-center py-10 px-4">
	<div class="w-full max-w-md">
		<!-- Brand & Language Switcher Header -->
		<div class="flex items-center justify-between gap-3 mb-6">
			<a href="/" class="inline-flex items-center gap-3 group">
				<div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-[#072B1F] via-[#0B3D2C] to-[#062218] flex items-center justify-center text-white shadow-lg shadow-violet-500/25 group-hover:scale-105 transition-transform">
					<Flame class="w-6 h-6" />
				</div>
				<div class="text-left">
					<div class="text-xl font-black text-slate-900 dark:text-white">KAZI <span class="text-violet-600 dark:text-violet-400">SuperApp</span></div>
					<div class="text-xs text-slate-500 dark:text-slate-400">{i18n.isBangla ? 'পাসওয়ার্ড পুনরুদ্ধার' : 'Password Recovery'}</div>
				</div>
			</a>

			<div class="shrink-0">
				<LanguageSwitcher variant="pill" />
			</div>
		</div>

		<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-white/10 shadow-xl p-6 sm:p-8 space-y-5">
			{#if step === 'phone'}
				<div class="text-center space-y-1">
					<h1 class="text-xl font-extrabold text-slate-900 dark:text-white">
						{i18n.isBangla ? 'পাসওয়ার্ড ভুলে গেছেন?' : 'Forgot Password?'}
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{i18n.isBangla ? 'আপনার নিবন্ধিত ফোন নম্বর দিন, আমরা ভেরিফিকেশন OTP পাঠাবো।' : 'Enter your registered phone number, we will text you an OTP.'}
					</p>
				</div>

				<div class="space-y-1.5">
					<label for="fp-phone" class="text-xs font-bold text-slate-700 dark:text-slate-300">
						{i18n.isBangla ? 'ফোন নম্বর' : 'Phone Number'}
					</label>
					<div class="relative">
						<Phone class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
						<input
							id="fp-phone"
							bind:value={phone}
							type="tel"
							placeholder={i18n.isBangla ? '01XXXXXXXXX অথবা +8801XXXXXXXXX' : '01XXXXXXXXX or +8801XXXXXXXXX'}
							onkeydown={(e) => e.key === 'Enter' && handleSendOtp()}
							class="w-full pl-10 pr-4 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-sm text-slate-900 dark:text-white focus:outline-none focus:border-violet-500"
						/>
					</div>
				</div>

				<Button
					onclick={handleSendOtp}
					disabled={loading}
					class="w-full h-11 rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-white font-bold text-sm cursor-pointer"
				>
					{#if loading}<Loader2 class="w-4 h-4 animate-spin mr-2" />{/if}
					{i18n.isBangla ? 'OTP পাঠান' : 'Send OTP'}
				</Button>
			{:else if step === 'reset'}
				<div class="text-center space-y-1">
					<h1 class="text-xl font-extrabold text-slate-900 dark:text-white">
						{i18n.isBangla ? 'নতুন পাসওয়ার্ড সেট করুন' : 'Set New Password'}
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{i18n.isBangla ? `${phone} নম্বরে পাঠানো ৬ সংখ্যার কোড দিন।` : `Enter the 6-digit code sent to ${phone}`}
					</p>
				</div>

				<div class="space-y-3">
					<div class="space-y-1.5">
						<label for="fp-otp" class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla ? 'OTP কোড' : 'OTP Code'}
						</label>
						<div class="relative">
							<KeyRound class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								id="fp-otp"
								bind:value={code}
								type="text"
								maxlength={6}
								placeholder={i18n.isBangla ? '৬ সংখ্যার OTP' : '6-digit OTP'}
								class="w-full pl-10 pr-4 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-sm tracking-widest font-bold text-slate-900 dark:text-white focus:outline-none focus:border-violet-500"
							/>
						</div>
					</div>

					<div class="space-y-1.5">
						<label for="fp-pass" class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla ? 'নতুন পাসওয়ার্ড' : 'New Password'}
						</label>
						<div class="relative">
							<Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								id="fp-pass"
								bind:value={newPassword}
								type={showPass ? 'text' : 'password'}
								placeholder={i18n.isBangla ? 'কমপক্ষে ৬ অক্ষর' : 'At least 6 characters'}
								class="w-full pl-10 pr-11 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-sm text-slate-900 dark:text-white focus:outline-none focus:border-violet-500"
							/>
							<button type="button" onclick={() => (showPass = !showPass)} class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 cursor-pointer">
								{#if showPass}<EyeOff class="w-4 h-4" />{:else}<Eye class="w-4 h-4" />{/if}
							</button>
						</div>
					</div>

					<div class="space-y-1.5">
						<label for="fp-cpass" class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla ? 'পাসওয়ার্ড নিশ্চিত করুন' : 'Confirm Password'}
						</label>
						<div class="relative">
							<Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								id="fp-cpass"
								bind:value={confirmPassword}
								type={showPass ? 'text' : 'password'}
								placeholder={i18n.isBangla ? 'পুনরায় নতুন পাসওয়ার্ড দিন' : 'Re-enter new password'}
								onkeydown={(e) => e.key === 'Enter' && handleResetPassword()}
								class="w-full pl-10 pr-4 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-sm text-slate-900 dark:text-white focus:outline-none focus:border-violet-500"
							/>
						</div>
					</div>
				</div>

				<Button
					onclick={handleResetPassword}
					disabled={loading}
					class="w-full h-11 rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-white font-bold text-sm cursor-pointer"
				>
					{#if loading}<Loader2 class="w-4 h-4 animate-spin mr-2" />{/if}
					{i18n.isBangla ? 'পাসওয়ার্ড আপডেট করুন' : 'Update Password'}
				</Button>
				<button type="button" onclick={() => (step = 'phone')} class="w-full text-center text-xs text-slate-500 hover:text-violet-600 cursor-pointer">
					{i18n.isBangla ? 'ফোন নম্বর পরিবর্তন করুন' : 'Change Phone Number'}
				</button>
			{:else}
				<div class="text-center py-4 space-y-3">
					<CheckCircle2 class="w-14 h-14 text-emerald-500 mx-auto" />
					<h2 class="text-lg font-extrabold text-slate-900 dark:text-white">
						{i18n.isBangla ? 'পাসওয়ার্ড পরিবর্তন সফল!' : 'Password Reset Successful!'}
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{i18n.isBangla ? 'এখন আপনি নতুন পাসওয়ার্ড দিয়ে লগইন করতে পারবেন।' : 'You can now sign in using your new password.'}
					</p>
					<Button onclick={() => goto('/auth/login')} class="w-full h-11 rounded-2xl bg-violet-600 hover:bg-violet-700 text-white font-bold cursor-pointer">
						{i18n.isBangla ? 'লগইন পেজে যান' : 'Go to Sign In'}
					</Button>
				</div>
			{/if}
		</div>

		<p class="text-center mt-5 text-xs text-slate-500">
			<a href="/auth/login" class="inline-flex items-center gap-1 hover:text-violet-600 font-semibold">
				<ArrowLeft class="w-3.5 h-3.5" />
				{i18n.isBangla ? 'লগইনে ফিরে যান' : 'Back to Sign In'}
			</a>
		</p>
	</div>
</div>
