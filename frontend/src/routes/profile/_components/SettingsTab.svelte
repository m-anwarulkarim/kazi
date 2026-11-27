<script lang="ts">
  import { LogOut, Store, Bike, ChevronRight, Users, ArrowRight, Clock, UserPlus } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { auth } from "$lib/stores/auth.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import RoleSwitcher from "$lib/components/auth/RoleSwitcher.svelte";
  import AccountSwitcher from "$lib/components/auth/AccountSwitcher.svelte";
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    handleLogout?: (...args: any[]) => any;
  }

  let {
    activeTab,
    handleLogout,
  }: Props = $props();

  const isBn = $derived(i18n.isBangla);
  const isMerchantApproved = $derived(auth.hasApprovedRole('merchant'));
  const isMerchantPending = $derived(!isMerchantApproved && auth.hasPendingRole('merchant'));
  const isRiderApproved = $derived(auth.hasApprovedRole('driver'));
  const isRiderPending = $derived(!isRiderApproved && auth.hasPendingRole('driver'));
</script>

<!-- ================================================ -->
<!-- TAB 10: SETTINGS                                 -->
<!-- ================================================ -->
{#if activeTab === 'settings'}
	<div class="space-y-5">
		<!-- Manage Accounts & Roles Card -->
		<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-5">
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
				<div>
					<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
						<Users class="w-4.5 h-4.5 text-[#5B4DFF] dark:text-[#00EB79]" />
						<span>{isBn ? 'অ্যাকাউন্ট ও রোল ম্যানেজমেন্ট' : 'Manage Accounts & Roles'}</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{isBn
							? 'রোল পরিবর্তন করুন অথবা লিংকড অ্যাকাউন্ট যোগ করে ১ ক্লিকে সুইচ করুন।'
							: 'Switch active roles or add linked accounts for instant switching.'}
					</p>
				</div>
				<div class="w-full sm:w-56">
					<RoleSwitcher />
				</div>
			</div>

			<div class="pt-3 border-t border-slate-100 dark:border-slate-800">
				<AccountSwitcher inline />
			</div>
		</div>

		<!-- Notification Preferences & Partner Links Card -->
		<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 lg:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
			<div>
				<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">
					{isBn ? 'সেটিংস ও পছন্দসমূহ' : 'Settings & Preferences'}
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{isBn ? 'আপনার নোটিফিকেশন ও অ্যাকাউন্ট প্রেফারেন্স নির্ধারণ করুন।' : 'Configure your notification and account preferences.'}
				</p>
			</div>

			<div class="space-y-3">
				<div class="flex items-center justify-between p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
					<div>
						<div class="text-xs font-bold text-slate-900 dark:text-white">
							{isBn ? 'SMS ও পুশ নোটিফিকেশন' : 'SMS & Push Notifications'}
						</div>
						<div class="text-[11px] text-slate-500">
							{isBn ? 'অর্ডার স্ট্যাটাস ও অফারের আপডেট ফোনে পান' : 'Receive order updates and offer alerts on your phone'}
						</div>
					</div>
					<input type="checkbox" checked class="w-4 h-4 rounded border-slate-300 text-[#00EB79] focus:ring-[#00EB79]" />
				</div>

				<div class="flex items-center justify-between p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
					<div>
						<div class="text-xs font-bold text-slate-900 dark:text-white">
							{isBn ? 'প্রমোশনাল ইমেইল ও ডিসকাউন্ট অ্যালার্ট' : 'Promotional Emails & Discount Alerts'}
						</div>
						<div class="text-[11px] text-slate-500">
							{isBn ? 'সাপ্তাহিক স্পেশাল ভাউচার ইমেইলে পান' : 'Get weekly special vouchers delivered via email'}
						</div>
					</div>
					<input type="checkbox" checked class="w-4 h-4 rounded border-slate-300 text-[#00EB79] focus:ring-[#00EB79]" />
				</div>
			</div>

			<!-- Partner Network -->
			<div class="pt-4 border-t border-slate-100 dark:border-slate-800 space-y-3">
				<h3 class="text-xs font-bold text-slate-400 uppercase tracking-wider">
					{isBn ? 'পার্টনার নেটওয়ার্ক' : 'Partner Network'}
				</h3>
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
					<a
						href={isMerchantApproved ? '/merchant' : '/merchant/onboarding'}
						class="p-3.5 rounded-2xl bg-amber-50/60 dark:bg-amber-950/20 border border-amber-500/30 flex items-center justify-between hover:bg-amber-100/60 transition-all text-slate-800 dark:text-slate-200"
					>
						<div class="flex items-center gap-2.5 min-w-0">
							<Store class="w-4 h-4 text-amber-500 shrink-0" />
							<div class="min-w-0">
								<span class="text-xs font-bold block truncate">
									{#if isMerchantApproved}
										{isBn ? 'মার্চেন্ট পোর্টালে যান' : 'Open Merchant Portal'}
									{:else if isMerchantPending}
										{isBn ? 'মার্চেন্ট আবেদন (অনুমোদনের অপেক্ষায়)' : 'Merchant Application (Pending)'}
									{:else}
										{isBn ? 'মার্চেন্ট হিসেবে যুক্ত হোন' : 'Apply as Merchant'}
									{/if}
								</span>
							</div>
						</div>
						{#if isMerchantPending}
							<Clock class="w-4 h-4 text-amber-500 shrink-0" />
						{:else}
							<ChevronRight class="w-4 h-4 text-amber-500 shrink-0" />
						{/if}
					</a>

					<a
						href={isRiderApproved ? '/rider' : '/rider/onboarding'}
						class="p-3.5 rounded-2xl bg-emerald-50/60 dark:bg-emerald-950/20 border border-emerald-500/30 flex items-center justify-between hover:bg-emerald-100/60 transition-all text-slate-800 dark:text-slate-200"
					>
						<div class="flex items-center gap-2.5 min-w-0">
							<Bike class="w-4 h-4 text-emerald-500 shrink-0" />
							<div class="min-w-0">
								<span class="text-xs font-bold block truncate">
									{#if isRiderApproved}
										{isBn ? 'রাইডার পোর্টালে যান' : 'Open Rider Portal'}
									{:else if isRiderPending}
										{isBn ? 'রাইডার আবেদন (অনুমোদনের অপেক্ষায়)' : 'Rider Application (Pending)'}
									{:else}
										{isBn ? 'রাইডার হিসেবে যুক্ত হোন' : 'Apply as Rider'}
									{/if}
								</span>
							</div>
						</div>
						{#if isRiderPending}
							<Clock class="w-4 h-4 text-emerald-500 shrink-0" />
						{:else}
							<ChevronRight class="w-4 h-4 text-emerald-500 shrink-0" />
						{/if}
					</a>
				</div>

				<!-- Separate number registration links -->
				<div class="flex items-center gap-4 flex-wrap text-[11px] text-slate-500 dark:text-slate-400 pt-1">
					<a href="/merchant/register" class="inline-flex items-center gap-1 hover:text-[#5B4DFF] dark:hover:text-[#00EB79] font-semibold transition-colors">
						<UserPlus class="w-3.5 h-3.5" />
						<span>{isBn ? 'নতুন নাম্বারে মার্চেন্ট খুলুন' : 'Register Merchant with another number'}</span>
						<ArrowRight class="w-3 h-3" />
					</a>
					<a href="/rider/register" class="inline-flex items-center gap-1 hover:text-[#5B4DFF] dark:hover:text-[#00EB79] font-semibold transition-colors">
						<UserPlus class="w-3.5 h-3.5" />
						<span>{isBn ? 'নতুন নাম্বারে রাইডার খুলুন' : 'Register Rider with another number'}</span>
						<ArrowRight class="w-3 h-3" />
					</a>
				</div>
			</div>

			<!-- Logout Button -->
			{#if handleLogout}
				<div class="pt-4 border-t border-slate-100 dark:border-slate-800">
					<Button
						variant="outline"
						onclick={handleLogout}
						class="w-full text-rose-600 border-rose-200 dark:border-rose-900/50 hover:bg-rose-50 dark:hover:bg-rose-950/30 font-bold text-xs h-11 rounded-2xl gap-2 cursor-pointer transition-all"
					>
						<LogOut class="w-4 h-4 text-rose-600" />
						<span>{isBn ? 'অ্যাকাউন্ট থেকে লগআউট করুন' : 'Log Out of Account'}</span>
					</Button>
				</div>
			{/if}
		</div>
	</div>
{/if}
