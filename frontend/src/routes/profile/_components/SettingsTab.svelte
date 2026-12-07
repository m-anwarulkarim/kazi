<script lang="ts">
  import { LogOut, Store, Bike, ChevronRight, Users, ArrowRight, Clock, UserPlus } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { auth } from "$lib/stores/auth.svelte";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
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
						<span>{t('ui_manage_accounts_roles')}</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{t('ui_switch_active_roles_or_add_linked_accounts')}
					</p>
				</div>
				<div class="w-full sm:w-56">
					<RoleSwitcher />
				</div>
			</div>

			<div class="pt-3 border-t border-slate-100 dark:border-slate-800">
				<AccountSwitcher />
			</div>
		</div>

		<!-- Notification Preferences & Partner Links Card -->
		<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 lg:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
			<div>
				<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">
					{t('settings_preferences')}
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{t('ui_configure_your_notification_and_account_pr')}
				</p>
			</div>

			<div class="space-y-3">
				<div class="flex items-center justify-between p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
					<div>
						<div class="text-xs font-bold text-slate-900 dark:text-white">
							{t('ui_sms_push_notifications')}
						</div>
						<div class="text-[11px] text-slate-500">
							{t('ui_receive_order_updates_and_offer_alerts_on_')}
						</div>
					</div>
					<input type="checkbox" checked class="w-4 h-4 rounded border-slate-300 text-[#00EB79] focus:ring-[#00EB79]" />
				</div>

				<div class="flex items-center justify-between p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
					<div>
						<div class="text-xs font-bold text-slate-900 dark:text-white">
							{t('ui_promotional_emails_discount_alerts')}
						</div>
						<div class="text-[11px] text-slate-500">
							{t('ui_get_weekly_special_vouchers_delivered_via_')}
						</div>
					</div>
					<input type="checkbox" checked class="w-4 h-4 rounded border-slate-300 text-[#00EB79] focus:ring-[#00EB79]" />
				</div>
			</div>

			<!-- Partner Network -->
			<div class="pt-4 border-t border-slate-100 dark:border-slate-800 space-y-3">
				<h3 class="text-xs font-bold text-slate-400 uppercase tracking-wider">
					{t('ui_partner_network')}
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
										{t('ui_open_merchant_portal')}
									{:else if isMerchantPending}
										{t('ui_merchant_application_pending')}
									{:else}
										{t('ui_apply_as_merchant')}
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
										{t('ui_open_rider_portal')}
									{:else if isRiderPending}
										{t('ui_rider_application_pending')}
									{:else}
										{t('ui_apply_as_rider')}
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
						<span>{t('ui_register_merchant_with_another_number')}</span>
						<ArrowRight class="w-3 h-3" />
					</a>
					<a href="/rider/register" class="inline-flex items-center gap-1 hover:text-[#5B4DFF] dark:hover:text-[#00EB79] font-semibold transition-colors">
						<UserPlus class="w-3.5 h-3.5" />
						<span>{t('ui_register_rider_with_another_number')}</span>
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
						<span>{t('ui_log_out_of_account')}</span>
					</Button>
				</div>
			{/if}
		</div>
	</div>
{/if}
