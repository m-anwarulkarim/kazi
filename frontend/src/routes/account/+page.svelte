<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { removeCurrentPushToken } from '$lib/utils/push-notifications';
	import PasskeyAndSessionsCard from '$lib/components/account/PasskeyAndSessionsCard.svelte';
	import FamilyAccountCard from '$lib/components/account/FamilyAccountCard.svelte';
	import KycVerificationCard from '$lib/components/account/KycVerificationCard.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShieldCheck,
		Download,
		Trash2,
		User,
		Fingerprint,
		Users,
		FileCheck2,
		Lock,
		Wallet
	} from 'lucide-svelte';

	type AccountTab = 'passkeys' | 'family' | 'kyc' | 'privacy';

	let isBn = $derived(i18n.isBangla);
	let activeTab = $state<AccountTab>('passkeys');

	let marketingConsent = $state(true);
	let aiPersonalization = $state(true);
	let locationHistory = $state(true);
	let deleteConfirmOpen = $state(false);
	let deleting = $state(false);

	function selectTab(tab: AccountTab) {
		activeTab = tab;
		if (typeof window !== 'undefined') {
			const url = new URL(window.location.href);
			url.searchParams.set('tab', tab);
			window.history.replaceState({}, '', url.toString());
		}
	}

	function exportMyData() {
		const data = {
			exported_at: new Date().toISOString(),
			user: auth.user,
			privacy_preferences: { marketingConsent, aiPersonalization, locationHistory }
		};
		const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `kazi-personal-data-${new Date().toISOString().slice(0, 10)}.json`;
		a.click();
		URL.revokeObjectURL(url);
		toast.success(isBn ? 'আপনার ব্যক্তিগত ডাটা JSON ফাইল হিসেবে ডাউনলোড হয়েছে' : 'Your personal data has been exported as JSON');
	}

	async function deleteAccount() {
		deleting = true;
		try {
			await removeCurrentPushToken().catch(() => {});
			const res = await api.delete('/auth/me');
			if (res.success) {
				deleteConfirmOpen = false;
				auth.logout();
				toast.success(isBn ? 'আপনার অ্যাকাউন্ট GDPR অনুযায়ী নিরাপদে মুছে ফেলা হয়েছে' : 'Your account has been permanently erased under GDPR');
				goto('/');
			} else {
				toast.error(res.error || (isBn ? 'অ্যাকাউন্ট ডিলিট করা যায়নি' : 'Failed to delete account'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভারে সমস্যা হয়েছে' : 'Server error while deleting account');
		} finally {
			deleting = false;
		}
	}

	onMount(() => {
		const t = new URLSearchParams(window.location.search).get('tab');
		if (t === 'passkeys' || t === 'family' || t === 'kyc' || t === 'privacy') {
			activeTab = t;
		}
	});
</script>

<svelte:head>
	<title>{isBn ? 'অ্যাকাউন্ট সিকিউরিটি, ফ্যামিলি ও KYC — KAZI' : 'Account Security, Family & KYC — KAZI'}</title>
</svelte:head>

<div class="max-w-5xl mx-auto px-4 py-6 sm:py-8 space-y-6">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2.5">
				<ShieldCheck class="w-6 h-6 text-[#00EB79]" />
				{isBn ? 'অ্যাকাউন্ট সিকিউরিটি, ফ্যামিলি ও প্রাইভেসি' : 'Account Security, Family & Privacy Hub'}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
				{isBn
					? 'Passkey বায়োমেট্রিক লগইন, সক্রিয় ডিভাইস, ফ্যামিলি বাজেট, KYC ভল্ট এবং GDPR ডাটা কন্ট্রোল'
					: 'Manage biometric passkeys, active device sessions, family budgets, KYC vault, and GDPR controls'}
			</p>
		</div>
		<div class="flex items-center gap-2">
			<a href="/wallet">
				<Button variant="outline" size="sm" class="rounded-xl text-xs font-bold cursor-pointer gap-1.5">
					<Wallet class="w-3.5 h-3.5 text-[#00EB79]" />
					{isBn ? 'ওয়ালেট হাব' : 'Wallet Hub'}
				</Button>
			</a>
			<a href="/profile">
				<Button variant="outline" size="sm" class="rounded-xl text-xs font-bold cursor-pointer gap-1.5">
					<User class="w-3.5 h-3.5" />
					{isBn ? 'প্রোফাইল দেখুন' : 'Profile'}
				</Button>
			</a>
		</div>
	</div>

	<!-- Responsive Tab Navigation -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-2 p-1.5 rounded-2xl bg-slate-100/90 dark:bg-slate-900/80 border border-slate-200 dark:border-slate-800">
		<button
			type="button"
			onclick={() => selectTab('passkeys')}
			class="flex items-center justify-center gap-2 px-3 py-2.5 rounded-xl text-xs sm:text-sm font-bold transition-all cursor-pointer {activeTab === 'passkeys'
				? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
				: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
		>
			<Fingerprint class="w-4 h-4 text-[#00EB79] shrink-0" />
			<span class="truncate">{isBn ? 'Passkey ও সেশন' : 'Passkeys & Sessions'}</span>
		</button>

		<button
			type="button"
			onclick={() => selectTab('family')}
			class="flex items-center justify-center gap-2 px-3 py-2.5 rounded-xl text-xs sm:text-sm font-bold transition-all cursor-pointer {activeTab === 'family'
				? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
				: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
		>
			<Users class="w-4 h-4 text-indigo-500 shrink-0" />
			<span class="truncate">{isBn ? 'ফ্যামিলি ও কন্ট্রোল' : 'Family Controls'}</span>
		</button>

		<button
			type="button"
			onclick={() => selectTab('kyc')}
			class="flex items-center justify-center gap-2 px-3 py-2.5 rounded-xl text-xs sm:text-sm font-bold transition-all cursor-pointer {activeTab === 'kyc'
				? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
				: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
		>
			<FileCheck2 class="w-4 h-4 text-emerald-500 shrink-0" />
			<span class="truncate">{isBn ? 'KYC ভল্ট' : 'KYC Vault'}</span>
		</button>

		<button
			type="button"
			onclick={() => selectTab('privacy')}
			class="flex items-center justify-center gap-2 px-3 py-2.5 rounded-xl text-xs sm:text-sm font-bold transition-all cursor-pointer {activeTab === 'privacy'
				? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
				: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
		>
			<Lock class="w-4 h-4 text-amber-500 shrink-0" />
			<span class="truncate">{isBn ? 'প্রাইভেসি ও GDPR' : 'Privacy & GDPR'}</span>
		</button>
	</div>

	<!-- Tab Panels -->
	{#if activeTab === 'passkeys'}
		<PasskeyAndSessionsCard />
	{:else if activeTab === 'family'}
		<FamilyAccountCard />
	{:else if activeTab === 'kyc'}
		<KycVerificationCard />
	{:else}
		<div class="space-y-6">
			<Card class="rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm">
				<CardHeader class="border-b border-slate-100 dark:border-slate-800 pb-3">
					<CardTitle class="text-sm sm:text-base font-bold">
						{isBn ? 'ডাটা ও প্রাইভেসি সম্মতি (Consent Manager)' : 'Data & Privacy Consent Manager'}
					</CardTitle>
				</CardHeader>
				<CardContent class="p-6 space-y-5">
					<div class="flex items-center justify-between gap-4">
						<div>
							<p class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white">
								{isBn ? 'AI পার্সোনালাইজড রেকমেন্ডেশন' : 'AI Personalized Recommendations'}
							</p>
							<p class="text-[11px] text-slate-500">
								{isBn ? 'আপনার পছন্দের খাবার ও রেস্তোরাঁ সাজেস্ট করতে' : 'To tailor restaurant, grocery, and offer suggestions'}
							</p>
						</div>
						<Switch checked={aiPersonalization} onCheckedChange={(v) => (aiPersonalization = v)} />
					</div>
					<div class="flex items-center justify-between gap-4">
						<div>
							<p class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white">
								{isBn ? 'মার্কেটিং ও প্রমোশনাল অফার' : 'Marketing & Promotional Offers'}
							</p>
							<p class="text-[11px] text-slate-500">
								{isBn ? 'ইমেইল ও পুশ নোটিফিকেশনে ডিসকাউন্ট কুপন' : 'Receive discount coupons via email and push'}
							</p>
						</div>
						<Switch checked={marketingConsent} onCheckedChange={(v) => (marketingConsent = v)} />
					</div>
					<div class="flex items-center justify-between gap-4">
						<div>
							<p class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white">
								{isBn ? 'লোকেশন হিস্ট্রি' : 'Location History'}
							</p>
							<p class="text-[11px] text-slate-500">
								{isBn ? 'দ্রুত ঠিকানা সিলেকশন ও সঠিক ETA-এর জন্য' : 'Improve pickup selection and accurate arrival ETAs'}
							</p>
						</div>
						<Switch checked={locationHistory} onCheckedChange={(v) => (locationHistory = v)} />
					</div>
				</CardContent>
			</Card>

			<Card class="rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm">
				<CardContent class="p-6 flex flex-wrap items-center justify-between gap-4">
					<div>
						<h2 class="text-sm font-bold text-slate-900 dark:text-white">
							{isBn ? 'আপনার ব্যক্তিগত ডাটা ডাউনলোড করুন (GDPR Export)' : 'Export Your Personal Data (GDPR)'}
						</h2>
						<p class="text-xs text-slate-500 mt-0.5">
							{isBn ? 'অ্যাকাউন্ট প্রোফাইল ও প্রাইভেসি সেটিংস JSON হিসেবে সংরক্ষণ করুন' : 'Download your account details and privacy choices in portable JSON'}
						</p>
					</div>
					<Button variant="outline" onclick={exportMyData} class="rounded-xl text-xs font-bold cursor-pointer">
						<Download class="w-4 h-4 mr-1.5" />
						{isBn ? 'ডাটা ডাউনলোড' : 'Download Data'}
					</Button>
				</CardContent>
			</Card>

			<Card class="rounded-3xl border-rose-200 dark:border-rose-900/60 bg-rose-50/40 dark:bg-rose-950/20">
				<CardContent class="p-6 flex flex-wrap items-center justify-between gap-4">
					<div>
						<h2 class="text-sm font-bold text-rose-800 dark:text-rose-300">
							{isBn ? 'স্থায়ীভাবে অ্যাকাউন্ট মুছে ফেলুন (Right to Erasure)' : 'Permanently Delete Account (Right to Erasure)'}
						</h2>
						<p class="text-xs text-rose-600/90 dark:text-rose-400 mt-0.5">
							{isBn ? 'এটি সম্পূর্ণ আপনার অ্যাকাউন্ট, সেশন ও প্রোফাইল স্থায়ীভাবে মুছে দেবে' : 'This action cannot be undone and permanently erases your profile and sessions'}
						</p>
					</div>
					<Button
						variant="destructive"
						onclick={() => (deleteConfirmOpen = true)}
						disabled={deleting}
						class="rounded-xl text-xs font-bold cursor-pointer"
					>
						<Trash2 class="w-4 h-4 mr-1.5" />
						{isBn ? 'অ্যাকাউন্ট ডিলিট করুন' : 'Delete Account'}
					</Button>
				</CardContent>
			</Card>
		</div>
	{/if}
</div>

<!-- Account Deletion Dialog (replaces browser confirm) -->
<Dialog.Root open={deleteConfirmOpen} onOpenChange={(o) => (deleteConfirmOpen = o)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title class="text-rose-600">
				{isBn ? 'স্থায়ীভাবে অ্যাকাউন্ট ডিলিট করবেন?' : 'Permanently Delete Account?'}
			</Dialog.Title>
			<Dialog.Description class="text-xs pt-1">
				{isBn
					? 'সতর্কতা: আপনি কি স্থায়ীভাবে আপনার অ্যাকাউন্ট মুছে ফেলতে চান? এটি আর ফিরিয়ে আনা যাবে না।'
					: 'Warning: This permanently deletes your account under GDPR Right to Erasure and cannot be undone.'}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="gap-2 pt-2">
			<Button variant="outline" onclick={() => (deleteConfirmOpen = false)} class="rounded-xl text-xs cursor-pointer">
				{isBn ? 'বাতিল' : 'Cancel'}
			</Button>
			<Button variant="destructive" onclick={deleteAccount} disabled={deleting} class="rounded-xl text-xs font-bold cursor-pointer">
				{deleting ? (isBn ? 'মুছে ফেলা হচ্ছে...' : 'Deleting...') : (isBn ? 'হ্যাঁ, স্থায়ীভাবে মুছুন' : 'Yes, Delete Permanently')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
