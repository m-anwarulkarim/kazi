<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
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
		Crown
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
			toast.error('ফোন নম্বর ও পাসওয়ার্ড দিন');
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

	onMount(() => {
		if (auth.isLoggedIn) {
			afterLogin();
		}
	});
</script>

<svelte:head>
	<title>লগইন | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-gradient-to-br from-slate-900 via-indigo-950 to-violet-950 flex items-center justify-center p-4">
	<!-- Background blobs -->
	<div class="fixed inset-0 pointer-events-none overflow-hidden">
		<div class="absolute -top-32 -left-32 w-96 h-96 rounded-full bg-[#5B4DFF]/15 blur-3xl"></div>
		<div class="absolute -bottom-32 -right-32 w-80 h-80 rounded-full bg-violet-500/10 blur-3xl"></div>
		<div class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-64 h-64 rounded-full bg-indigo-600/8 blur-3xl"></div>
	</div>

	<div class="relative w-full max-w-md">
		<!-- Brand header -->
		<div class="text-center mb-8">
			<a href="/" class="inline-flex items-center gap-3 group">
				<div class="w-12 h-12 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-lg shadow-[#5B4DFF]/30 group-hover:scale-105 transition-transform">
					<Flame class="w-6 h-6" />
				</div>
				<div class="text-left">
					<div class="text-xl font-black text-white tracking-tight">KAZI <span class="text-[#8B7FFF]">SuperApp</span></div>
					<div class="text-[11px] text-slate-400 font-medium">ফুড, মার্ট ও পার্সেল</div>
				</div>
			</a>

			{#if redirectTo}
				<p class="mt-4 text-xs text-amber-300/80 bg-amber-500/10 border border-amber-500/20 rounded-xl px-4 py-2">
					এই পেজে যেতে লগইন করুন
				</p>
			{/if}
		</div>

		<!-- Card -->
		<div class="bg-white/[0.06] backdrop-blur-xl border border-white/10 rounded-3xl p-6 shadow-2xl">
			<!-- Tab switcher -->
			<div class="flex gap-1 p-1 bg-white/5 rounded-2xl mb-6">
				{#each [['login','লগইন'] as [Tab,string], ['otp','OTP'] as [Tab,string], ['register','নতুন অ্যাকাউন্ট'] as [Tab,string]] as [tab, label]}
					<button
						type="button"
						onclick={() => { activeTab = tab; }}
						class="flex-1 py-2 text-xs font-bold rounded-xl transition-all {activeTab === tab ? 'bg-[#5B4DFF] text-white shadow-md shadow-[#5B4DFF]/30' : 'text-slate-400 hover:text-slate-200'}"
					>
						{label}
					</button>
				{/each}
			</div>

			<!-- ===== LOGIN TAB ===== -->
			{#if activeTab === 'login'}
				<div class="space-y-4">
					<div class="text-center space-y-1 mb-5">
						<h2 class="text-lg font-black text-white">আবার স্বাগতম!</h2>
						<p class="text-xs text-slate-400">আপনার অ্যাকাউন্টে লগইন করুন</p>
					</div>

					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-300">ফোন নম্বর</label>
						<div class="relative">
							<Phone class="w-4 h-4 text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								bind:value={loginPhone}
								type="tel"
								placeholder="01XXXXXXXXX"
								onkeydown={(e) => e.key === 'Enter' && handleLogin()}
								class="w-full pl-10 pr-4 py-3 rounded-xl bg-white/8 border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/50 focus:bg-white/10 transition-all"
							/>
						</div>
					</div>

					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-300">পাসওয়ার্ড</label>
						<div class="relative">
							<Lock class="w-4 h-4 text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								bind:value={loginPassword}
								type={showPassword ? 'text' : 'password'}
								placeholder="পাসওয়ার্ড দিন"
								onkeydown={(e) => e.key === 'Enter' && handleLogin()}
								class="w-full pl-10 pr-11 py-3 rounded-xl bg-white/8 border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/50 focus:bg-white/10 transition-all"
							/>
							<button
								type="button"
								onclick={() => (showPassword = !showPassword)}
								class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-500 hover:text-slate-300 transition-colors"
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
						class="w-full h-11 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold text-sm shadow-lg shadow-[#5B4DFF]/30 transition-all mt-2"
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
						<h2 class="text-lg font-black text-white">OTP দিয়ে লগইন</h2>
						<p class="text-xs text-slate-400">ফোন নম্বরে OTP পাঠানো হবে</p>
					</div>

					{#if !otpSent}
						<div class="space-y-1.5">
							<label class="text-xs font-bold text-slate-300">ফোন নম্বর</label>
							<div class="relative">
								<Phone class="w-4 h-4 text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
								<input
									bind:value={otpPhone}
									type="tel"
									placeholder="01XXXXXXXXX"
									onkeydown={(e) => e.key === 'Enter' && handleSendOtp()}
									class="w-full pl-10 pr-4 py-3 rounded-xl bg-white/8 border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/50 focus:bg-white/10 transition-all"
								/>
							</div>
						</div>

						<Button
							onclick={handleSendOtp}
							disabled={auth.loading}
							class="w-full h-11 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold text-sm shadow-lg shadow-[#5B4DFF]/30"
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
							<p class="text-xs font-bold text-emerald-400">{otpPhone} নম্বরে OTP পাঠানো হয়েছে</p>
							<button type="button" onclick={() => { otpSent = false; otpCode = ''; }} class="text-[11px] text-slate-400 hover:text-slate-300 underline">
								নম্বর পরিবর্তন করুন
							</button>
						</div>

						<div class="space-y-1.5">
							<label class="text-xs font-bold text-slate-300">OTP কোড</label>
							<input
								bind:value={otpCode}
								type="text"
								inputmode="numeric"
								maxlength="6"
								placeholder="৬ সংখ্যার কোড"
								onkeydown={(e) => e.key === 'Enter' && handleVerifyOtp()}
								class="w-full px-4 py-3 rounded-xl bg-white/8 border border-white/10 text-white placeholder-slate-500 text-sm text-center tracking-[0.3em] font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/50 focus:bg-white/10 transition-all"
							/>
						</div>

						{#if auth.otpCountdown > 0}
							<p class="text-center text-xs text-slate-400">
								{auth.otpCountdown} সেকেন্ড পরে পুনরায় পাঠানো যাবে
							</p>
						{/if}

						<Button
							onclick={handleVerifyOtp}
							disabled={auth.loading}
							class="w-full h-11 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold text-sm shadow-lg shadow-[#5B4DFF]/30"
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
						<h2 class="text-lg font-black text-white">নতুন অ্যাকাউন্ট</h2>
						<p class="text-xs text-slate-400">বিনামূল্যে অ্যাকাউন্ট তৈরি করুন</p>
					</div>

					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-300">পূর্ণ নাম</label>
						<input
							bind:value={regName}
							type="text"
							placeholder="আপনার নাম"
							class="w-full px-4 py-3 rounded-xl bg-white/8 border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/50 focus:bg-white/10 transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-300">ফোন নম্বর</label>
						<div class="relative">
							<Phone class="w-4 h-4 text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								bind:value={regPhone}
								type="tel"
								placeholder="01XXXXXXXXX"
								class="w-full pl-10 pr-4 py-3 rounded-xl bg-white/8 border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/50 focus:bg-white/10 transition-all"
							/>
						</div>
					</div>

					<div class="space-y-1.5">
						<label class="text-xs font-bold text-slate-300">পাসওয়ার্ড</label>
						<div class="relative">
							<Lock class="w-4 h-4 text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2" />
							<input
								bind:value={regPassword}
								type={showRegPassword ? 'text' : 'password'}
								placeholder="কমপক্ষে ৬ অক্ষর"
								class="w-full pl-10 pr-11 py-3 rounded-xl bg-white/8 border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/50 focus:bg-white/10 transition-all"
							/>
							<button
								type="button"
								onclick={() => (showRegPassword = !showRegPassword)}
								class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-500 hover:text-slate-300 transition-colors"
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
						<label class="text-xs font-bold text-slate-300">অ্যাকাউন্টের ধরন</label>
						<div class="grid grid-cols-3 gap-2">
							{#each [['customer','গ্রাহক','🛒'] as const, ['merchant','মার্চেন্ট','🍽️'] as const, ['rider','রাইডার','🏍️'] as const] as [role, label, emoji]}
								<button
									type="button"
									onclick={() => (regRole = role)}
									class="py-2.5 rounded-xl text-xs font-bold transition-all border {regRole === role ? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-sm' : 'bg-white/5 text-slate-400 border-white/10 hover:border-white/20 hover:text-slate-200'}"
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
						class="w-full h-11 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold text-sm shadow-lg shadow-[#5B4DFF]/30 mt-1"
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
		</div>

		<!-- Features strip -->
		<div class="mt-6 grid grid-cols-3 gap-3">
			{#each [['⚡', 'দ্রুত ডেলিভারি'], ['🛡️', 'নিরাপদ পেমেন্ট'], ['👑', 'প্রাইম অফার']] as [icon, label]}
				<div class="flex flex-col items-center gap-1.5 p-3 rounded-2xl bg-white/[0.04] border border-white/[0.06]">
					<span class="text-lg">{icon}</span>
					<span class="text-[10px] font-bold text-slate-400">{label}</span>
				</div>
			{/each}
		</div>

		<!-- Back link -->
		<p class="text-center mt-5 text-xs text-slate-500">
			<a href="/" class="text-slate-400 hover:text-white transition-colors inline-flex items-center gap-1">
				← হোমপেজে ফিরুন
			</a>
		</p>
	</div>
</div>
