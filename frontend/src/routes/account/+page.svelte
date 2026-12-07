<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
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
		toast.success(t('ui_your_personal_data_has_been_exported_as_js'));
	}

	async function deleteAccount() {
		deleting = true;
		try {
			await removeCurrentPushToken().catch(() => {});
			const res = await api.delete('/auth/me');
			if (res.success) {
				deleteConfirmOpen = false;
				auth.logout();
				toast.success(t('ui_your_account_has_been_permanently_erased_u'));
				goto('/');
			} else {
				toast.error(res.error || (t('ui_failed_to_delete_account')));
			}
		} catch {
			toast.error(t('ui_server_error_while_deleting_account'));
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
	<title>{t('ui_account_security_family_kyc_kazi')}</title>
</svelte:head>

<div class="max-w-5xl mx-auto px-4 py-6 sm:py-8 space-y-6">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2.5">
				<ShieldCheck class="w-6 h-6 text-[#00EB79]" />
				{t('ui_account_security_family_privacy_hub')}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
				{t('ui_manage_biometric_passkeys_active_device_se')}
			</p>
		</div>
		<div class="flex items-center gap-2">
			<a href="/wallet">
				<Button variant="outline" size="sm" class="rounded-xl text-xs font-bold cursor-pointer gap-1.5">
					<Wallet class="w-3.5 h-3.5 text-[#00EB79]" />
					{t('ui_wallet_hub')}
				</Button>
			</a>
			<a href="/profile">
				<Button variant="outline" size="sm" class="rounded-xl text-xs font-bold cursor-pointer gap-1.5">
					<User class="w-3.5 h-3.5" />
					{t('ui_profile')}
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
			<span class="truncate">{t('ui_passkeys_sessions')}</span>
		</button>

		<button
			type="button"
			onclick={() => selectTab('family')}
			class="flex items-center justify-center gap-2 px-3 py-2.5 rounded-xl text-xs sm:text-sm font-bold transition-all cursor-pointer {activeTab === 'family'
				? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
				: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
		>
			<Users class="w-4 h-4 text-indigo-500 shrink-0" />
			<span class="truncate">{t('ui_family_controls')}</span>
		</button>

		<button
			type="button"
			onclick={() => selectTab('kyc')}
			class="flex items-center justify-center gap-2 px-3 py-2.5 rounded-xl text-xs sm:text-sm font-bold transition-all cursor-pointer {activeTab === 'kyc'
				? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
				: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
		>
			<FileCheck2 class="w-4 h-4 text-emerald-500 shrink-0" />
			<span class="truncate">{t('ui_kyc_vault')}</span>
		</button>

		<button
			type="button"
			onclick={() => selectTab('privacy')}
			class="flex items-center justify-center gap-2 px-3 py-2.5 rounded-xl text-xs sm:text-sm font-bold transition-all cursor-pointer {activeTab === 'privacy'
				? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white shadow-sm'
				: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
		>
			<Lock class="w-4 h-4 text-amber-500 shrink-0" />
			<span class="truncate">{t('ui_privacy_gdpr')}</span>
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
						{t('ui_data_privacy_consent_manager')}
					</CardTitle>
				</CardHeader>
				<CardContent class="p-6 space-y-5">
					<div class="flex items-center justify-between gap-4">
						<div>
							<p class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white">
								{t('ui_ai_personalized_recommendations')}
							</p>
							<p class="text-[11px] text-slate-500">
								{t('ui_to_tailor_restaurant_grocery_and_offer_sug')}
							</p>
						</div>
						<Switch checked={aiPersonalization} onCheckedChange={(v) => (aiPersonalization = v)} />
					</div>
					<div class="flex items-center justify-between gap-4">
						<div>
							<p class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white">
								{t('ui_marketing_promotional_offers')}
							</p>
							<p class="text-[11px] text-slate-500">
								{t('ui_receive_discount_coupons_via_email_and_pus')}
							</p>
						</div>
						<Switch checked={marketingConsent} onCheckedChange={(v) => (marketingConsent = v)} />
					</div>
					<div class="flex items-center justify-between gap-4">
						<div>
							<p class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white">
								{t('ui_location_history')}
							</p>
							<p class="text-[11px] text-slate-500">
								{t('ui_improve_pickup_selection_and_accurate_arri')}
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
							{t('ui_export_your_personal_data_gdpr')}
						</h2>
						<p class="text-xs text-slate-500 mt-0.5">
							{t('ui_download_your_account_details_and_privacy_')}
						</p>
					</div>
					<Button variant="outline" onclick={exportMyData} class="rounded-xl text-xs font-bold cursor-pointer">
						<Download class="w-4 h-4 mr-1.5" />
						{t('ui_download_data')}
					</Button>
				</CardContent>
			</Card>

			<Card class="rounded-3xl border-rose-200 dark:border-rose-900/60 bg-rose-50/40 dark:bg-rose-950/20">
				<CardContent class="p-6 flex flex-wrap items-center justify-between gap-4">
					<div>
						<h2 class="text-sm font-bold text-rose-800 dark:text-rose-300">
							{t('ui_permanently_delete_account_right_to_erasur')}
						</h2>
						<p class="text-xs text-rose-600/90 dark:text-rose-400 mt-0.5">
							{t('ui_this_action_cannot_be_undone_and_permanent')}
						</p>
					</div>
					<Button
						variant="destructive"
						onclick={() => (deleteConfirmOpen = true)}
						disabled={deleting}
						class="rounded-xl text-xs font-bold cursor-pointer"
					>
						<Trash2 class="w-4 h-4 mr-1.5" />
						{t('ui_delete_account')}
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
				{t('ui_permanently_delete_account')}
			</Dialog.Title>
			<Dialog.Description class="text-xs pt-1">
				{t('ui_warning_this_permanently_deletes_your_acco')}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="gap-2 pt-2">
			<Button variant="outline" onclick={() => (deleteConfirmOpen = false)} class="rounded-xl text-xs cursor-pointer">
				{t('p4_cancel')}
			</Button>
			<Button variant="destructive" onclick={deleteAccount} disabled={deleting} class="rounded-xl text-xs font-bold cursor-pointer">
				{deleting ? (t('ui_deleting')) : (t('ui_yes_delete_permanently'))}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
