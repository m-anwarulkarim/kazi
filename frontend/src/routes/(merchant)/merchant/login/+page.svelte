<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import AuthAlert from '$lib/components/auth/AuthAlert.svelte';
	import LanguageSwitcher from '$lib/components/layout/language-switcher.svelte';
	import {
		describeAuthFailure,
		missingCredentialsFeedback,
		portalAccessFeedback,
		wrongPortalFeedback,
		type AuthFeedback
	} from '$lib/auth/login-feedback';
	import {
		Store,
		UtensilsCrossed,
		CookingPot,
		Lock,
		Eye,
		EyeOff,
		Flame,
		Loader2,
		Shield,
		Bike,
		User,
		Sparkles,
		Clock,
		CheckCircle2,
		ArrowRight
	} from 'lucide-svelte';

	let loginInput = $state('');
	let loginPassword = $state('');
	let showPassword = $state(false);
	let feedback = $state<AuthFeedback | null>(null);

	const isBn = $derived(i18n.isBangla);
	let redirectTo = $derived(page.url.searchParams.get('redirect') || '/merchant');

	onMount(() => {
		if (auth.isLoggedIn && auth.isMerchant) {
			goto(redirectTo);
		}
	});

	async function handleMerchantLogin() {
		feedback = null;
		const hasId = loginInput.trim() !== '';
		const hasPass = loginPassword.trim() !== '';
		if (!hasId || !hasPass) {
			feedback = missingCredentialsFeedback(
				i18n.isBangla,
				!hasId && !hasPass ? 'both' : !hasId ? 'identifier' : 'password'
			);
			return;
		}

		const result = await auth.login(loginInput.trim(), loginPassword.trim());
		if (!result.success) {
			feedback = describeAuthFailure(
				{ status: result.status, code: result.code, message: result.error },
				i18n.isBangla
			);
			return;
		}

		if (!auth.isMerchant) {
			const role = auth.role;
			if (role === 'customer') {
				toast.info(
					isBn
						? 'আপনার অ্যাকাউন্ট সফলভাবে লগইন হয়েছে। মার্চেন্ট হতে শপ প্রোফাইল সম্পন্ন করুন।'
						: 'Signed in successfully! Please complete your merchant store onboarding.'
				);
				goto('/merchant/onboarding');
				return;
			}
			// Immediately sign out so non-merchant accounts are not kept authenticated in the merchant portal
			auth.logout();
			if (role !== 'customer') {
				feedback = wrongPortalFeedback('merchant', role, i18n.isBangla);
				return;
			}
			// A customer attempting to access the merchant portal: show clear notice with action to sign up as merchant
			feedback = portalAccessFeedback('merchant', i18n.isBangla);
			return;
		}
		toast.success(isBn ? 'মার্চেন্ট ড্যাশবোর্ডে স্বাগতম!' : 'Welcome to your merchant dashboard!');
		goto(redirectTo);
	}
</script>

<svelte:head>
	<title>{isBn ? 'KAZI মার্চেন্ট পার্টনার | রেস্তোরাঁ ও কিচেন লগইন' : 'KAZI Merchant Partner | Restaurant & Kitchen Login'}</title>
</svelte:head>

<div class="min-h-screen bg-[#0d0914] text-white flex flex-col justify-between relative overflow-hidden select-none">
	<!-- Holographic Warm Glow Background -->
	<div class="absolute -top-40 -left-40 w-96 h-96 rounded-full bg-amber-500/15 blur-[130px] pointer-events-none"></div>
	<div class="absolute top-1/3 -right-40 w-96 h-96 rounded-full bg-violet-600/20 blur-[140px] pointer-events-none"></div>
	<div class="absolute -bottom-40 left-1/3 w-96 h-96 rounded-full bg-rose-500/15 blur-[130px] pointer-events-none"></div>

	<!-- Background Grid Pattern -->
	<div class="absolute inset-0 bg-[linear-gradient(to_right,#ffffff06_1px,transparent_1px),linear-gradient(to_bottom,#ffffff06_1px,transparent_1px)] bg-[size:32px_32px] pointer-events-none"></div>

	<!-- Top Header Nav -->
	<header class="relative z-10 w-full max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-5 flex items-center justify-between">
		<a href="/" class="flex items-center gap-3 group">
			<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-amber-500 via-orange-600 to-rose-600 flex items-center justify-center text-white shadow-lg shadow-orange-500/25 group-hover:scale-105 transition-transform">
				<UtensilsCrossed class="w-5 h-5" />
			</div>
			<div>
				<div class="font-black text-base text-white tracking-tight flex items-center gap-1.5">
					<span>KAZI SUPERAPP</span>
					<span class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-orange-500/20 text-orange-300 border border-orange-500/30 font-black">MERCHANT</span>
				</div>
				<div class="text-[11px] text-slate-400">
					{isBn ? 'রেস্তোরাঁ ও লাইভ কিচেন পার্টনার' : 'Restaurant & Live Kitchen Partner'}
				</div>
			</div>
		</a>

		<div class="flex items-center gap-2.5">
			<LanguageSwitcher
				variant="compact"
				class="!h-8.5 !px-2.5 !rounded-full !bg-white/[0.08] !border-white/15 !text-white hover:!bg-white/[0.15] hover:!text-amber-300 shadow-sm"
			/>
			<a
				href="/"
				class="px-3.5 py-1.5 rounded-full bg-white/[0.06] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-semibold transition-all flex items-center gap-1.5"
			>
				<User class="w-3.5 h-3.5 text-amber-400" />
				<span>{isBn ? 'মূল সাইটে ফিরুন' : 'Back to Main Site'}</span>
			</a>
		</div>
	</header>

	<!-- Main Login Card Canvas -->
	<main class="relative z-10 w-full max-w-md mx-auto px-4 py-8">
		<div class="bg-white/[0.04] backdrop-blur-2xl border border-white/10 rounded-3xl p-7 sm:p-9 shadow-2xl relative overflow-hidden">
			<!-- Top Accent Glow Stripe -->
			<div class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-amber-500 via-orange-500 to-rose-500"></div>

			<!-- Role Badge & Header -->
			<div class="text-center mb-6">
				<div class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-orange-500/15 border border-orange-500/30 text-orange-300 text-xs font-bold mb-3">
					<Store class="w-4 h-4 text-orange-400" />
					<span>{isBn ? 'রেস্তোরাঁ পার্টনার পোর্টাল' : 'Restaurant Partner Portal'}</span>
				</div>
				<h1 class="text-2xl font-black text-white tracking-tight">
					{isBn ? 'মার্চেন্ট লগইন' : 'Merchant Login'}
				</h1>
				<p class="text-xs text-slate-400 mt-1.5 leading-relaxed">
					{isBn
						? 'লাইভ অর্ডার KDS, মেনু ম্যানেজমেন্ট এবং সেলস ট্র্যাক করতে আপনার মার্চেন্ট অ্যাকাউন্টে প্রবেশ করুন।'
						: 'Access your merchant dashboard to manage live orders KDS, menu, and sales tracking.'}
				</p>
			</div>

			<!-- Form Inputs -->
			<form onsubmit={(e) => { e.preventDefault(); handleMerchantLogin(); }} class="space-y-4">
				<div class="space-y-1.5">
					<label for="merchant-login-id" class="text-xs font-bold text-slate-300 flex items-center justify-between">
						<span>{isBn ? 'মার্চেন্ট ফোন অথবা ইমেইল' : 'Merchant Phone or Email'}</span>
						<span class="text-[10px] text-orange-400 font-normal">Restaurant / Mart</span>
					</label>
					<div class="relative">
						<Store class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
						<input
							id="merchant-login-id"
							bind:value={loginInput}
							oninput={() => (feedback = null)}
							autocomplete="username"
							type="text"
							placeholder={isBn ? 'merchant@kazi.com অথবা 01XXXXXXXXX' : 'merchant@kazi.com or 01XXXXXXXXX'}
							class="w-full pl-10 pr-4 py-3 rounded-2xl bg-white/[0.05] border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 focus:bg-white/[0.08] transition-all"
						/>
					</div>
				</div>

				<div class="space-y-1.5">
					<label for="merchant-login-pass" class="text-xs font-bold text-slate-300">
						{isBn ? 'পাসওয়ার্ড' : 'Password'}
					</label>
					<div class="relative">
						<Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
						<input
							id="merchant-login-pass"
							bind:value={loginPassword}
							oninput={() => (feedback = null)}
							autocomplete="current-password"
							type={showPassword ? 'text' : 'password'}
							placeholder={isBn ? 'মার্চেন্ট পাসওয়ার্ড দিন' : 'Enter merchant password'}
							class="w-full pl-10 pr-11 py-3 rounded-2xl bg-white/[0.05] border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 focus:bg-white/[0.08] transition-all"
						/>
						<button
							type="button"
							onclick={() => (showPassword = !showPassword)}
							class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white transition-colors cursor-pointer"
						>
							{#if showPassword}
								<EyeOff class="w-4 h-4" />
							{:else}
								<Eye class="w-4 h-4" />
							{/if}
						</button>
					</div>
				</div>

				<AuthAlert {feedback} variant="dark" onDismiss={() => (feedback = null)} />

				<Button
					type="submit"
					disabled={auth.loading}
					class="w-full h-11 rounded-2xl bg-gradient-to-r from-amber-500 via-orange-600 to-rose-600 hover:from-amber-600 hover:to-rose-700 text-white font-bold text-sm shadow-lg shadow-orange-500/25 transition-all mt-2 cursor-pointer flex items-center justify-center gap-2"
				>
					{#if auth.loading}
						<Loader2 class="w-4 h-4 animate-spin" />
						<span>{isBn ? 'যাচাই করা হচ্ছে...' : 'Verifying...'}</span>
					{:else}
						<CookingPot class="w-4 h-4" />
						<span>{isBn ? 'মার্চেন্ট ড্যাশবোর্ডে প্রবেশ করুন' : 'Enter Merchant Dashboard'}</span>
					{/if}
				</Button>

				<div class="text-center pt-1">
					<a
						href="/merchant/register"
						class="text-xs text-amber-400 hover:text-amber-300 font-bold hover:underline inline-flex items-center justify-center gap-1.5 transition-colors text-center"
					>
						<span>{isBn ? 'নতুন? মার্চেন্ট হিসেবে সাইন আপ করুন' : 'New here? Register your store'}</span>
						<ArrowRight class="w-3.5 h-3.5" />
					</a>
				</div>
			</form>

			<!-- New Merchant Registration Callout -->
			<div class="mt-5 p-4 rounded-2xl bg-gradient-to-br from-amber-500/10 via-orange-500/10 to-transparent border border-amber-500/30 text-left">
				<div class="flex items-center justify-between gap-3">
					<div class="flex items-center gap-3 min-w-0">
						<div class="w-10 h-10 rounded-xl bg-amber-500/20 text-amber-400 flex items-center justify-center shrink-0">
							<Store class="w-5 h-5" />
						</div>
						<div class="min-w-0">
							<div class="text-sm font-bold text-white tracking-tight">
								{isBn ? 'নতুন রেস্তোরাঁ / মার্চেন্ট হতে চান?' : 'Want to become a partner merchant?'}
							</div>
							<div class="text-[11px] text-slate-400">
								{isBn ? 'আপনার শপ বা কিচেন KAZI প্ল্যাটফর্মে যুক্ত করতে সাইন আপ করুন' : 'List your restaurant or store on KAZI to grow your sales'}
							</div>
						</div>
					</div>
					<a
						href="/merchant/register"
						class="px-3.5 py-2 rounded-xl bg-amber-500 hover:bg-amber-600 text-white text-xs font-bold transition-all shadow-md shadow-amber-500/20 shrink-0 flex items-center gap-1.5"
					>
						<span>{isBn ? 'সাইন আপ করুন' : 'Sign Up'}</span>
						<ArrowRight class="w-3.5 h-3.5" />
					</a>
				</div>
				<div class="mt-3 pt-3 border-t border-amber-500/20 flex items-center justify-between text-[11px] text-slate-400">
					<span>{isBn ? 'সাধারণ কাস্টমার অ্যাকাউন্ট?' : 'Regular customer account?'}</span>
					<a
						href="/auth/login"
						class="text-amber-400 hover:text-amber-300 font-semibold hover:underline flex items-center gap-1"
					>
						<span>{isBn ? 'কাস্টমার লগইন' : 'Customer Login'}</span>
						<ArrowRight class="w-3 h-3" />
					</a>
				</div>
			</div>

			<!-- Partner Perks -->
			<div class="mt-6 pt-5 border-t border-white/[0.08] grid grid-cols-2 gap-2 text-center text-[10px] text-slate-400">
				<div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
					<Clock class="w-3.5 h-3.5 text-amber-400 mx-auto mb-1" />
					<span>{isBn ? 'রিয়েল-টাইম কিচেন KDS' : 'Real-time Kitchen KDS'}</span>
				</div>
				<div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
					<CheckCircle2 class="w-3.5 h-3.5 text-emerald-400 mx-auto mb-1" />
					<span>{isBn ? 'দৈনিক অটো পেআউট' : 'Daily Auto Payout'}</span>
				</div>
			</div>
		</div>

		<!-- Cross Role Login Switcher -->
		<div class="mt-6 p-4 rounded-2xl bg-white/[0.02] border border-white/[0.06] text-center space-y-2">
			<p class="text-xs text-slate-400 font-semibold">
				{isBn ? 'অন্যান্য পোর্টালে যেতে চান?' : 'Want to visit other portals?'}
			</p>
			<div class="flex items-center justify-center gap-2 flex-wrap">
				<a
					href="/auth/login"
					class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
				>
					<User class="w-3.5 h-3.5 text-cyan-400" />
					<span>{isBn ? 'কাস্টমার লগইন' : 'Customer Login'}</span>
				</a>
				<a
					href="/rider/login"
					class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
				>
					<Bike class="w-3.5 h-3.5 text-emerald-400" />
					<span>{isBn ? 'রাইডার পোর্টাল' : 'Rider Portal'}</span>
				</a>
				<a
					href="/admin/login"
					class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
				>
					<Shield class="w-3.5 h-3.5 text-violet-400" />
					<span>{isBn ? 'অ্যাডমিন কনসোল' : 'Admin Console'}</span>
				</a>
			</div>
		</div>
	</main>

	<!-- Footer -->
	<footer class="relative z-10 py-4 text-center text-xs text-slate-500">
		<p>© 2026 KAZI SuperApp Merchant Network. {isBn ? 'সর্বস্বত্ব সংরক্ষিত।' : 'All rights reserved.'}</p>
	</footer>
</div>
