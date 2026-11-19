<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import {
		Phone,
		Lock,
		Eye,
		EyeOff,
		ArrowRight,
		Flame,
		Loader2,
		MessageSquare,
		UserPlus,
		ChevronRight,
		Shield,
		Zap,
		Crown,
		Store,
		Bike,
		Sparkles
	} from 'lucide-svelte';

	type Tab = 'login' | 'otp' | 'register';
	let activeTab = $state<Tab>('login');

	// Login form
	let loginPhone = $state('');
	let loginPassword = $state('');
	let showPassword = $state(false);

	// OTP form
	let otpPhone = $state('');
	let otpId = $state('');
	let otpCode = $state('');
	let otpSent = $state(false);

	// Register form
	let regName = $state('');
	let regPhone = $state('');
	let regPassword = $state('');
	let regRole = $state<'customer' | 'merchant' | 'rider'>('customer');
	let showRegPassword = $state(false);

	// Google OAuth state
	let googleClientId = $state(
		(typeof import.meta !== 'undefined' && (import.meta.env?.PUBLIC_GOOGLE_CLIENT_ID || import.meta.env?.VITE_GOOGLE_CLIENT_ID)) ||
		''
	);
	let isGoogleLoading = $state(false);
	// Admin-controlled (GET /settings/public -> social-login.google_enabled); fails open so login never breaks
	let googleLoginEnabled = $state(true);
	let googleButtonRendered = $state(false);

	let redirectTo = $derived(page.url.searchParams.get('redirect') || null);

	function afterLogin() {
		if (redirectTo) {
			goto(redirectTo);
			return;
		}
		if (auth.isAdmin) goto('/admin');
		else if (auth.isMerchant) goto('/merchant');
		else if (auth.isRider) goto('/rider');
		else goto('/');
	}

	async function handleLogin() {
		if (!loginPhone.trim() || !loginPassword.trim()) {
			toast.error('ফোন নম্বর বা ইমেইল এবং পাসওয়ার্ড দিন');
			return;
		}
		const result = await auth.login(loginPhone, loginPassword);
		if (result.success) {
			toast.success('স্বাগতম! সফলভাবে লগইন হয়েছে');
			afterLogin();
		} else {
			toast.error(result.error || 'লগইন ব্যর্থ হয়েছে');
		}
	}

	async function handleSendOtp() {
		if (!otpPhone.trim()) {
			toast.error('ফোন নম্বর দিন');
			return;
		}
		const result = await auth.sendOtp(otpPhone);
		if (result.success) {
			otpId = result.otpId ?? '';
			otpSent = true;
			toast.success('OTP পাঠানো হয়েছে');
		} else {
			toast.error(result.error || 'OTP পাঠানো যায়নি');
		}
	}

	async function handleVerifyOtp() {
		if (!otpCode.trim()) {
			toast.error('OTP কোড দিন');
			return;
		}
		const result = await auth.verifyOtp(otpPhone, otpCode);
		if (result.success) {
			toast.success('সফলভাবে লগইন হয়েছে');
			afterLogin();
		} else {
			toast.error(result.error || 'ভুল OTP কোড');
		}
	}

	async function handleRegister() {
		if (!regName.trim() || !regPhone.trim() || !regPassword.trim()) {
			toast.error('সব তথ্য পূরণ করুন');
			return;
		}
		if (regPassword.length < 6) {
			toast.error('পাসওয়ার্ড কমপক্ষে ৬ অক্ষর হতে হবে');
			return;
		}
		const result = await auth.register({
			full_name: regName.trim(),
			phone: regPhone.trim(),
			password: regPassword.trim(),
			role: regRole
		});
		if (result.success) {
			toast.success('অ্যাকাউন্ট তৈরি হয়েছে! স্বাগতম');
			afterLogin();
		} else {
			toast.error(result.error || 'রেজিস্ট্রেশন ব্যর্থ হয়েছে');
		}
	}

	function decodeJwt(token: string) {
		try {
			const base64Url = token.split('.')[1];
			const base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/');
			const jsonPayload = decodeURIComponent(
				atob(base64)
					.split('')
					.map((c) => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
					.join('')
			);
			return JSON.parse(jsonPayload);
		} catch {
			return null;
		}
	}

	async function handleGoogleCredentialResponse(response: any) {
		const idToken = response?.credential;
		if (!idToken) {
			toast.error('Google থেকে কোনো ক্রেডেনশিয়াল পাওয়া যায়নি');
			return;
		}

		isGoogleLoading = true;
		try {
			const claims = decodeJwt(idToken);
			const payload = {
				id_token: idToken,
				email: claims?.email || '',
				full_name: claims?.name || claims?.given_name || '',
				avatar_url: claims?.picture || ''
			};

			const result = await auth.googleLogin(payload);
			if (result.success) {
				toast.success('Google দিয়ে সফলভাবে লগইন হয়েছে!');
				afterLogin();
			} else {
				toast.error(result.error || 'Google লগইন সম্পন্ন করা যায়নি');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Google লগইনে ত্রুটি হয়েছে');
		} finally {
			isGoogleLoading = false;
		}
	}

	function setupGoogleSignIn() {
		if (typeof window === 'undefined') return;
		const google = (window as any).google;
		if (!google?.accounts?.id) {
			setTimeout(setupGoogleSignIn, 500);
			return;
		}

		if (!googleClientId) return;

		try {
			google.accounts.id.initialize({
				client_id: googleClientId,
				callback: handleGoogleCredentialResponse,
				auto_select: false,
				cancel_on_tap_outside: true
			});

			const btnContainer = document.getElementById('google-btn-wrapper');
			if (btnContainer) {
				btnContainer.innerHTML = '';
				google.accounts.id.renderButton(btnContainer, {
					theme: 'outline',
					size: 'large',
					width: 360,
					text: 'continue_with',
					shape: 'rectangular',
					logo_alignment: 'left'
				});
				googleButtonRendered = true;
			}
		} catch (err) {
			console.warn('Google Sign-In init error:', err);
		}
	}

	function handleGoogleClick() {
		if (!googleClientId) {
			toast.info('Google Client ID কনফিগারেশন প্রয়োজন। Google Console থেকে Client ID যোগ করুন।');
			return;
		}

		const google = (window as any).google;
		if (google?.accounts?.id) {
			google.accounts.id.prompt((notification: any) => {
				if (notification.isNotDisplayed() || notification.isSkippedMoment()) {
					console.log('Google prompt not displayed/skipped');
				}
			});
		} else {
			toast.error('Google স্ক্রিপ্ট লোড হতে দেরি হচ্ছে। একটু পর আবার চেষ্টা করুন।');
		}
	}

	onMount(async () => {
		if (auth.isLoggedIn) {
			afterLogin();
			return;
		}
		if (!googleClientId) {
			try {
				const res = await api.get<{ google_client_id: string }>('/auth/config');
				if (res.success && res.data?.google_client_id) {
					googleClientId = res.data.google_client_id;
				}
			} catch (e) {
				console.warn('Failed to load auth config:', e);
			}
		}
		try {
			const settingsRes = await api.get<Record<string, Record<string, any>>>('/settings/public');
			if (settingsRes.success && settingsRes.data?.['social-login']) {
				googleLoginEnabled = settingsRes.data['social-login'].google_enabled !== false;
			}
		} catch {
			// keep fail-open default
		}
		if (googleLoginEnabled) setupGoogleSignIn();
	});
</script>

<svelte:head>
	<title>কাস্টমার লগইন | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-[calc(100vh-140px)] flex items-center justify-center py-10 sm:py-16 px-4 relative overflow-hidden">
	<!-- Decorative ambient gradient blobs matching homepage -->
	<div class="absolute -top-24 -left-24 w-80 h-80 rounded-full bg-[#00EB79]/15 blur-3xl pointer-events-none"></div>
	<div class="absolute -bottom-24 -right-24 w-80 h-80 rounded-full bg-teal-500/15 blur-3xl pointer-events-none"></div>
	<div class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-96 h-96 rounded-full bg-emerald-500/10 blur-3xl pointer-events-none"></div>

	<div class="relative w-full max-w-md">
		<!-- Brand header -->
		<div class="text-center mb-6">
			<a href="/" class="inline-flex items-center gap-3 group">
				<div class="w-12 h-12 rounded-2xl bg-[#00EB79] flex items-center justify-center text-[#04110D] shadow-lg shadow-[#00EB79]/25 group-hover:scale-105 transition-transform">
					<Flame class="w-6 h-6" />
				</div>
				<div class="text-left">
					<div class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<span>KAZI <span class="text-violet-600 dark:text-violet-400">SuperApp</span></span>
						<span class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-violet-100 dark:bg-violet-500/20 text-violet-700 dark:text-violet-300 font-black">CUSTOMER</span>
					</div>
					<div class="text-[11px] text-slate-500 dark:text-slate-400 font-medium">কাস্টমার ও ইউজার লগইন</div>
				</div>
			</a>

			{#if redirectTo}
				<p class="mt-4 text-xs font-semibold text-amber-800 dark:text-amber-300 bg-amber-50 dark:bg-amber-500/10 border border-amber-200 dark:border-amber-500/20 rounded-2xl px-4 py-2">
					এই পেজে যেতে লগইন করুন
				</p>
			{/if}
		</div>

		<!-- Main Auth Card -->
		<div class="bg-white dark:bg-white/[0.04] backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] rounded-3xl p-6 sm:p-8 shadow-sm hover:shadow-md dark:shadow-none transition-all">
			<!-- Tab switcher -->
			<div class="flex gap-1.5 p-1.5 bg-slate-100 dark:bg-white/[0.06] rounded-2xl mb-6 border border-slate-200/60 dark:border-white/[0.06]">
				{#each [['login','লগইন'] as [Tab,string], ['otp','OTP'] as [Tab,string], ['register','নতুন অ্যাকাউন্ট'] as [Tab,string]] as [tab, label]}
					<button
						type="button"
						onclick={() => { activeTab = tab; }}
						class="flex-1 py-2 text-xs font-bold rounded-xl transition-all cursor-pointer {activeTab === tab ? 'bg-white dark:bg-violet-600 text-slate-900 dark:text-white shadow-xs font-black' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
					>
						{label}
					</button>
				{/each}
			</div>

			<!-- ===== LOGIN TAB ===== -->
			{#if activeTab === 'login'}
				<div class="space-y-4">
					<div class="text-center space-y-1 mb-5">
						<h2 class="text-lg font-black text-slate-900 dark:text-white">আবার স্বাগতম!</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400">আপনার অ্যাকাউন্টে লগইন করুন</p>
					</div>

					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700 dark:text-slate-300">ফোন নম্বর অথবা ইমেইল</label>
						<div class="relative">
							<Phone class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								bind:value={loginPhone}
								type="text"
								placeholder="01XXXXXXXXX অথবা you@example.com"
								onkeydown={(e) => e.key === 'Enter' && handleLogin()}
								class="w-full pl-10 pr-4 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-slate-900 dark:text-white placeholder-slate-400 dark:placeholder-slate-500 text-sm focus:outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/20 focus:bg-white dark:focus:bg-white/[0.08] transition-all"
							/>
						</div>
					</div>

					<div class="space-y-1.5">
						<div class="flex items-center justify-between">
							<label class="text-xs font-bold text-slate-700 dark:text-slate-300">পাসওয়ার্ড</label>
							<a href="/forgot-password" class="text-[11px] font-bold text-violet-600 dark:text-violet-400 hover:underline">পাসওয়ার্ড ভুলে গেছেন?</a>
						</div>
						<div class="relative">
							<Lock class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								bind:value={loginPassword}
								type={showPassword ? 'text' : 'password'}
								placeholder="পাসওয়ার্ড দিন"
								onkeydown={(e) => e.key === 'Enter' && handleLogin()}
								class="w-full pl-10 pr-11 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-slate-900 dark:text-white placeholder-slate-400 dark:placeholder-slate-500 text-sm focus:outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/20 focus:bg-white dark:focus:bg-white/[0.08] transition-all"
							/>
							<button
								type="button"
								onclick={() => (showPassword = !showPassword)}
								class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 transition-colors cursor-pointer"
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
						onclick={handleLogin}
						disabled={auth.loading}
						class="w-full h-11 rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] hover:from-violet-700 hover:to-indigo-700 text-white font-bold text-sm shadow-md shadow-violet-500/25 transition-all mt-2 cursor-pointer"
					>
						{#if auth.loading}
							<Loader2 class="w-4 h-4 mr-2 animate-spin" />
							লগইন হচ্ছে...
						{:else}
							<ArrowRight class="w-4 h-4 mr-2" />
							লগইন করুন
						{/if}
					</Button>
				</div>

			<!-- ===== OTP TAB ===== -->
			{:else if activeTab === 'otp'}
				<div class="space-y-4">
					<div class="text-center space-y-1 mb-5">
						<h2 class="text-lg font-black text-slate-900 dark:text-white">OTP দিয়ে লগইন</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400">ফোন নম্বরে OTP পাঠানো হবে</p>
					</div>

					{#if !otpSent}
						<div class="space-y-1.5">
							<label class="text-xs font-bold text-slate-700 dark:text-slate-300">ফোন নম্বর</label>
							<div class="relative">
								<Phone class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
								<input
									bind:value={otpPhone}
									type="tel"
									placeholder="01XXXXXXXXX"
									onkeydown={(e) => e.key === 'Enter' && handleSendOtp()}
									class="w-full pl-10 pr-4 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-slate-900 dark:text-white placeholder-slate-400 dark:placeholder-slate-500 text-sm focus:outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/20 focus:bg-white dark:focus:bg-white/[0.08] transition-all"
								/>
							</div>
						</div>

						<Button
							onclick={handleSendOtp}
							disabled={auth.loading}
							class="w-full h-11 rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] hover:from-violet-700 hover:to-indigo-700 text-white font-bold text-sm shadow-md shadow-violet-500/25 transition-all cursor-pointer"
						>
							{#if auth.loading}
								<Loader2 class="w-4 h-4 mr-2 animate-spin" />
								পাঠানো হচ্ছে...
							{:else}
								<MessageSquare class="w-4 h-4 mr-2" />
								OTP পাঠান
							{/if}
						</Button>
					{:else}
						<div class="p-4 rounded-2xl bg-emerald-500/10 border border-emerald-500/20 text-center space-y-1">
							<p class="text-xs font-bold text-emerald-600 dark:text-emerald-400">{otpPhone} নম্বরে OTP পাঠানো হয়েছে</p>
							<button type="button" onclick={() => { otpSent = false; otpCode = ''; }} class="text-[11px] text-slate-500 dark:text-slate-400 hover:underline cursor-pointer">
								নম্বর পরিবর্তন করুন
							</button>
						</div>

						<div class="space-y-1.5">
							<label class="text-xs font-bold text-slate-700 dark:text-slate-300">OTP কোড</label>
							<input
								bind:value={otpCode}
								type="text"
								inputmode="numeric"
								maxlength="6"
								placeholder="৬ সংখ্যার কোড"
								onkeydown={(e) => e.key === 'Enter' && handleVerifyOtp()}
								class="w-full px-4 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-slate-900 dark:text-white placeholder-slate-400 dark:placeholder-slate-500 text-sm text-center tracking-[0.3em] font-mono focus:outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/20 focus:bg-white dark:focus:bg-white/[0.08] transition-all"
							/>
						</div>

						{#if auth.otpCountdown > 0}
							<p class="text-center text-xs text-slate-500 dark:text-slate-400">
								{auth.otpCountdown} সেকেন্ড পরে পুনরায় পাঠানো যাবে
							</p>
						{/if}

						<Button
							onclick={handleVerifyOtp}
							disabled={auth.loading}
							class="w-full h-11 rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] hover:from-violet-700 hover:to-indigo-700 text-white font-bold text-sm shadow-md shadow-violet-500/25 transition-all cursor-pointer"
						>
							{#if auth.loading}
								<Loader2 class="w-4 h-4 mr-2 animate-spin" />
								যাচাই হচ্ছে...
							{:else}
								<Shield class="w-4 h-4 mr-2" />
								যাচাই করুন
							{/if}
						</Button>
					{/if}
				</div>

			<!-- ===== REGISTER TAB ===== -->
			{:else}
				<div class="space-y-4">
					<div class="text-center space-y-1 mb-5">
						<h2 class="text-lg font-black text-slate-900 dark:text-white">নতুন অ্যাকাউন্ট</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400">বিনামূল্যে অ্যাকাউন্ট তৈরি করুন</p>
					</div>

					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700 dark:text-slate-300">পূর্ণ নাম</label>
						<input
							bind:value={regName}
							type="text"
							placeholder="আপনার নাম"
							class="w-full px-4 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-slate-900 dark:text-white placeholder-slate-400 dark:placeholder-slate-500 text-sm focus:outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/20 focus:bg-white dark:focus:bg-white/[0.08] transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700 dark:text-slate-300">ফোন নম্বর</label>
						<div class="relative">
							<Phone class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								bind:value={regPhone}
								type="tel"
								placeholder="01XXXXXXXXX"
								class="w-full pl-10 pr-4 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-slate-900 dark:text-white placeholder-slate-400 dark:placeholder-slate-500 text-sm focus:outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/20 focus:bg-white dark:focus:bg-white/[0.08] transition-all"
							/>
						</div>
					</div>

					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-700 dark:text-slate-300">পাসওয়ার্ড</label>
						<div class="relative">
							<Lock class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								bind:value={regPassword}
								type={showRegPassword ? 'text' : 'password'}
								placeholder="কমপক্ষে ৬ অক্ষর"
								class="w-full pl-10 pr-11 py-3 rounded-2xl bg-slate-50 dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 text-slate-900 dark:text-white placeholder-slate-400 dark:placeholder-slate-500 text-sm focus:outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/20 focus:bg-white dark:focus:bg-white/[0.08] transition-all"
							/>
							<button
								type="button"
								onclick={() => (showRegPassword = !showRegPassword)}
								class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 transition-colors cursor-pointer"
							>
								{#if showRegPassword}
									<EyeOff class="w-4 h-4" />
								{:else}
									<Eye class="w-4 h-4" />
								{/if}
							</button>
						</div>
					</div>

					<!-- Role selection -->
					<div class="space-y-2">
						<label class="text-xs font-bold text-slate-700 dark:text-slate-300">অ্যাকাউন্টের ধরন</label>
						<div class="grid grid-cols-3 gap-2">
							{#each [['customer','গ্রাহক','🛒'] as const, ['merchant','মার্চেন্ট','🍽️'] as const, ['rider','রাইডার','🏍️'] as const] as [role, label, emoji]}
								<button
									type="button"
									onclick={() => (regRole = role)}
									class="py-2.5 rounded-2xl text-xs font-bold transition-all border cursor-pointer {regRole === role ? 'bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-white border-transparent shadow-xs font-black' : 'bg-slate-50 dark:bg-white/[0.04] text-slate-600 dark:text-slate-400 border-slate-200 dark:border-white/10 hover:border-violet-300 dark:hover:border-white/20 hover:text-slate-900 dark:hover:text-white'}"
								>
									<div class="text-base mb-0.5">{emoji}</div>
									{label}
								</button>
							{/each}
						</div>
					</div>

					<Button
						onclick={handleRegister}
						disabled={auth.loading}
						class="w-full h-11 rounded-2xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] hover:from-violet-700 hover:to-indigo-700 text-white font-bold text-sm shadow-md shadow-violet-500/25 mt-1 transition-all cursor-pointer"
					>
						{#if auth.loading}
							<Loader2 class="w-4 h-4 mr-2 animate-spin" />
							তৈরি হচ্ছে...
						{:else}
							<UserPlus class="w-4 h-4 mr-2" />
							অ্যাকাউন্ট তৈরি করুন
						{/if}
					</Button>
				</div>
			{/if}

			{#if googleLoginEnabled}
			<!-- OR Divider -->
			<div class="relative my-6">
				<div class="absolute inset-0 flex items-center">
					<div class="w-full border-t border-slate-200 dark:border-white/10"></div>
				</div>
				<div class="relative flex justify-center text-xs">
					<span class="bg-white dark:bg-slate-900 px-3 text-slate-400 dark:text-slate-500 font-bold">অথবা</span>
				</div>
			</div>

			<!-- Google Sign In -->
			<div class="space-y-2">
				<div id="google-btn-wrapper" class="flex justify-center w-full min-h-[44px]"></div>

				{#if !googleButtonRendered}
					<button
						type="button"
						onclick={handleGoogleClick}
						disabled={auth.loading || isGoogleLoading}
						class="w-full h-11 rounded-2xl bg-white dark:bg-white/[0.06] hover:bg-slate-50 dark:hover:bg-white/[0.1] text-slate-800 dark:text-slate-200 font-bold text-xs sm:text-sm flex items-center justify-center gap-3 border border-slate-300 dark:border-white/10 shadow-xs hover:shadow-md transition-all cursor-pointer"
					>
						{#if isGoogleLoading}
							<Loader2 class="w-4 h-4 animate-spin text-violet-600 dark:text-violet-400" />
							<span>Google দিয়ে সংযোগ হচ্ছে...</span>
						{:else}
							<svg class="w-4 h-4 shrink-0" viewBox="0 0 24 24">
								<path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" />
								<path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" />
								<path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.06H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.94l2.85-2.22.81-.63z" />
								<path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.06l3.66 2.84c.87-2.6 3.3-4.52 6.16-4.52z" />
							</svg>
							<span>Google দিয়ে চালিয়ে যান</span>
						{/if}
					</button>
				{/if}
			</div>
			{/if}
		</div>

		<!-- Features strip -->
		<div class="mt-6 grid grid-cols-3 gap-3">
			{#each [['⚡', 'দ্রুত ডেলিভারি'], ['🛡️', 'নিরাপদ পেমেন্ট'], ['👑', 'প্রাইম অফার']] as [icon, label]}
				<div class="flex flex-col items-center gap-1.5 p-3 rounded-2xl bg-white dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] shadow-2xs dark:shadow-none">
					<span class="text-lg">{icon}</span>
					<span class="text-[10px] font-bold text-slate-600 dark:text-slate-400">{label}</span>
				</div>
			{/each}
		</div>

		<!-- Dedicated Role Portals Switcher Card -->
		<div class="mt-6 p-4 rounded-2xl bg-white dark:bg-white/[0.03] border border-slate-200 dark:border-white/[0.08] text-center space-y-2.5 shadow-xs dark:shadow-none">
			<div class="flex items-center justify-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300">
				<Shield class="w-3.5 h-3.5 text-violet-500" />
				<span>ব্যবসায়িক পার্টনার অথবা অ্যাডমিন লগইন?</span>
			</div>
			<div class="grid grid-cols-3 gap-2">
				<a
					href="/merchant/login"
					class="p-2.5 rounded-xl bg-slate-50 dark:bg-white/[0.04] hover:bg-amber-50 dark:hover:bg-amber-500/10 border border-slate-200/80 dark:border-white/10 hover:border-amber-400/40 text-center transition-all group cursor-pointer"
				>
					<Store class="w-4 h-4 text-amber-500 mx-auto mb-1 group-hover:scale-110 transition-transform" />
					<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300 group-hover:text-amber-600 dark:group-hover:text-amber-400 block truncate">মার্চেন্ট</span>
				</a>
				<a
					href="/rider/login"
					class="p-2.5 rounded-xl bg-slate-50 dark:bg-white/[0.04] hover:bg-emerald-50 dark:hover:bg-emerald-500/10 border border-slate-200/80 dark:border-white/10 hover:border-emerald-400/40 text-center transition-all group cursor-pointer"
				>
					<Bike class="w-4 h-4 text-emerald-500 mx-auto mb-1 group-hover:scale-110 transition-transform" />
					<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300 group-hover:text-emerald-600 dark:group-hover:text-emerald-400 block truncate">রাইডার</span>
				</a>
				<a
					href="/admin/login"
					class="p-2.5 rounded-xl bg-slate-50 dark:bg-white/[0.04] hover:bg-violet-50 dark:hover:bg-violet-500/10 border border-slate-200/80 dark:border-white/10 hover:border-violet-400/40 text-center transition-all group cursor-pointer"
				>
					<Crown class="w-4 h-4 text-violet-500 mx-auto mb-1 group-hover:scale-110 transition-transform" />
					<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300 group-hover:text-violet-600 dark:group-hover:text-violet-400 block truncate">অ্যাডমিন</span>
				</a>
			</div>
		</div>

		<!-- Back link -->
		<p class="text-center mt-5 text-xs text-slate-500 dark:text-slate-400">
			<a href="/" class="hover:text-violet-600 dark:hover:text-violet-400 transition-colors inline-flex items-center gap-1 font-medium">
				← হোমপেজে ফিরুন
			</a>
		</p>
	</div>
</div>
