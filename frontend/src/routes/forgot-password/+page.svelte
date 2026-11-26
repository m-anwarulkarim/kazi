<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import LanguageSwitcher from '$lib/components/layout/language-switcher.svelte';
	import CountrySwitcher from '$lib/components/shared/country-switcher.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { normalizeBdPhone, normalizePhone, normalizePhoneForCountry } from '$lib/auth/phone';
	import { Phone, Lock, KeyRound, Eye, EyeOff, ArrowLeft, CheckCircle2, Loader2, Flame } from 'lucide-svelte';

	let step = $state<'phone' | 'reset' | 'done'>('phone');
	let phone = $state('');
	let code = $state('');
	let newPassword = $state('');
	let confirmPassword = $state('');
	let showPass = $state(false);
	let loading = $state(false);

	let normalizedResetPhone = $state('');

	async function handleSendOtp() {
		const cleaned = normalizePhoneForCountry(phone, country.code) ?? normalizePhone(phone) ?? normalizeBdPhone(phone);
		if (!cleaned) {
			toast.error(t('enter_a_valid_mobile_number_for_your_country'));
			return;
		}
		loading = true;
		try {
			const res = await api.post('/auth/otp/send', { phone: cleaned });
			if (res.success) {
				normalizedResetPhone = cleaned;
				toast.success(t('6digit_otp_code_sent_to_your_phone'));
				step = 'reset';
			} else {
				toast.error(res.error || (t('failed_to_send_otp')));
			}
		} catch (e: any) {
			toast.error(e?.message || (t('could_not_connect_to_server')));
		} finally {
			loading = false;
		}
	}

	async function handleResetPassword() {
		if (code.trim().length !== 6) {
			toast.error(t('enter_the_6digit_otp_code'));
			return;
		}
		if (newPassword.length < 6) {
			toast.error(t('password_must_be_at_least_6_characters'));
			return;
		}
		if (newPassword !== confirmPassword) {
			toast.error(t('passwords_do_not_match'));
			return;
		}
		loading = true;
		try {
			const res = await api.post('/auth/reset-password', {
				phone: normalizedResetPhone || phone.trim(),
				code: code.trim(),
				new_password: newPassword
			});
			if (res.success) {
				toast.success(t('password_reset_successfully'));
				step = 'done';
			} else {
				toast.error(res.error || (t('failed_to_reset_password')));
			}
		} catch (e: any) {
			toast.error(e?.message || (t('invalid_or_expired_otp')));
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>{t('reset_password_kazi_superapp')}</title>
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
					<div class="text-xs text-slate-500 dark:text-slate-400">{t('password_recovery')}</div>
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
						{t('forgot_password')}
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{t('enter_your_registered_phone_number_we_will_text_yo')}
					</p>
				</div>

				<div class="space-y-1.5">
					<div class="flex items-center justify-between gap-2">
						<label for="fp-phone" class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{t('phone')}
						</label>
						<CountrySwitcher class="scale-90" />
					</div>
					<div class="relative">
						<Phone class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
						<input
							id="fp-phone"
							bind:value={phone}
							type="tel"
							placeholder={country.current.config.phone_example ?? t('01xxxxxxxxx_or_8801xxxxxxxxx')}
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
					{t('send_otp')}
				</Button>
			{:else if step === 'reset'}
				<div class="text-center space-y-1">
					<h1 class="text-xl font-extrabold text-slate-900 dark:text-white">
						{t('set_new_password')}
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{i18n.isBangla ? `${phone} নম্বরে পাঠানো ৬ সংখ্যার কোড দিন।` : `Enter the 6-digit code sent to ${phone}`}
					</p>
				</div>

				<div class="space-y-3">
					<div class="space-y-1.5">
						<label for="fp-otp" class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{t('otp_code')}
						</label>
						<div class="relative">
							<KeyRound class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								id="fp-otp"
								bind:value={code}
								type="text"
								maxlength={6}
								placeholder={t('6digit_otp')}
								class="w-full pl-10 pr-4 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-sm tracking-widest font-bold text-slate-900 dark:text-white focus:outline-none focus:border-violet-500"
							/>
						</div>
					</div>

					<div class="space-y-1.5">
						<label for="fp-pass" class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{t('new_password')}
						</label>
						<div class="relative">
							<Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								id="fp-pass"
								bind:value={newPassword}
								type={showPass ? 'text' : 'password'}
								placeholder={t('at_least_6_characters')}
								class="w-full pl-10 pr-11 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-sm text-slate-900 dark:text-white focus:outline-none focus:border-violet-500"
							/>
							<button type="button" onclick={() => (showPass = !showPass)} class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 cursor-pointer">
								{#if showPass}<EyeOff class="w-4 h-4" />{:else}<Eye class="w-4 h-4" />{/if}
							</button>
						</div>
					</div>

					<div class="space-y-1.5">
						<label for="fp-cpass" class="text-xs font-bold text-slate-700 dark:text-slate-300">
							{t('confirm_password')}
						</label>
						<div class="relative">
							<Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								id="fp-cpass"
								bind:value={confirmPassword}
								type={showPass ? 'text' : 'password'}
								placeholder={t('reenter_new_password')}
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
					{t('update_password')}
				</Button>
				<button type="button" onclick={() => (step = 'phone')} class="w-full text-center text-xs text-slate-500 hover:text-violet-600 cursor-pointer">
					{t('change_phone_number')}
				</button>
			{:else}
				<div class="text-center py-4 space-y-3">
					<CheckCircle2 class="w-14 h-14 text-emerald-500 mx-auto" />
					<h2 class="text-lg font-extrabold text-slate-900 dark:text-white">
						{t('password_reset_successful')}
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{t('you_can_now_sign_in_using_your_new_password')}
					</p>
					<Button onclick={() => goto('/auth/login')} class="w-full h-11 rounded-2xl bg-violet-600 hover:bg-violet-700 text-white font-bold cursor-pointer">
						{t('go_to_sign_in')}
					</Button>
				</div>
			{/if}
		</div>

		<p class="text-center mt-5 text-xs text-slate-500">
			<a href="/auth/login" class="inline-flex items-center gap-1 hover:text-violet-600 font-semibold">
				<ArrowLeft class="w-3.5 h-3.5" />
				{t('back_to_sign_in')}
			</a>
		</p>
	</div>
</div>
