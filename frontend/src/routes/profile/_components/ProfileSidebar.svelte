<script lang="ts">
  import { ChevronRight, Gift, Heart, HelpCircle, LogOut, MapPin, Package, Settings, Tag, User, Users, Wallet, Store, Bike, Car } from "lucide-svelte";
  import { walletStore } from "$lib/stores/wallet.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toBengaliNum } from "../_lib/profile-data";
  import type { FoodpandaTab, AddressItem, CustomerOrder, UserProfile, RideTrip } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    addresses: AddressItem[];
    handleLogout: (...args: any[]) => any;
    orders: CustomerOrder[];
    profile: UserProfile | null;
    rides?: RideTrip[];
    onSelectTab?: (tab: FoodpandaTab) => void;
  }

  let {
    activeTab = $bindable(),
    addresses,
    handleLogout,
    orders,
    profile,
    rides = [],
    onSelectTab,
  }: Props = $props();

  const isBn = $derived(i18n.isBangla);

  function select(tab: FoodpandaTab) {
    activeTab = tab;
    onSelectTab?.(tab);
  }
</script>

<!-- ==================================================== -->
<!-- PROFILE GROUPED NAVIGATION SIDEBAR                   -->
<!-- ==================================================== -->
<div class="space-y-4">
	<div class="bg-white dark:bg-slate-900 rounded-3xl p-3 sm:p-3.5 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-1">
		
		<!-- Section 1: Orders & Finance -->
		<div class="text-[10px] font-extrabold text-slate-400 uppercase tracking-wider px-3 pt-2 pb-1">
			{isBn ? 'অর্ডার ও লেনদেন' : 'Orders & Transactions'}
		</div>

		<button
			type="button"
			onclick={() => select('orders')}
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer min-h-[46px] {activeTab === 'orders'
				? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
				: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
		>
			<div class="flex items-center gap-3">
				<Package class="w-4 h-4 {activeTab === 'orders' ? 'text-[#00EB79]' : 'text-slate-400'}" />
				<span class="text-xs sm:text-sm">{isBn ? 'আমার অর্ডার ও রিঅর্ডার' : 'My Orders & Reorder'}</span>
			</div>
			<div class="flex items-center gap-1.5">
				<span class="px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-[10px] font-bold text-slate-600 dark:text-slate-400">
					{toBengaliNum(orders.length, isBn)}
				</span>
				<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
			</div>
		</button>

		<button
			type="button"
			onclick={() => select('rides')}
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer min-h-[46px] {activeTab === 'rides'
				? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
				: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
		>
			<div class="flex items-center gap-3">
				<Car class="w-4 h-4 {activeTab === 'rides' ? 'text-[#00EB79]' : 'text-slate-400'}" />
				<span class="text-xs sm:text-sm">{isBn ? 'আমার রাইডস ও ট্রিপস' : 'My Rides & Trips'}</span>
			</div>
			<div class="flex items-center gap-1.5">
				<span class="px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-[10px] font-bold text-slate-600 dark:text-slate-400">
					{toBengaliNum(rides.length, isBn)}
				</span>
				<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
			</div>
		</button>

		<button
			type="button"
			onclick={() => select('wallet')}
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer min-h-[46px] {activeTab === 'wallet'
				? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
				: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
		>
			<div class="flex items-center gap-3">
				<Wallet class="w-4 h-4 {activeTab === 'wallet' ? 'text-[#00EB79]' : 'text-slate-400'}" />
				<span class="text-xs sm:text-sm">{isBn ? 'পেমেন্ট পদ্ধতি ও ওয়ালেট' : 'Payment & Wallet'}</span>
			</div>
			<div class="flex items-center gap-1.5">
				<span class="text-xs font-black text-emerald-600 dark:text-[#00EB79]">
					{walletStore.balanceFormatted}
				</span>
				<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
			</div>
		</button>

		<!-- Section 2: Account & Settings -->
		<div class="text-[10px] font-extrabold text-slate-400 uppercase tracking-wider px-3 pt-3 pb-1 border-t border-slate-100 dark:border-slate-800 mt-2">
			{isBn ? 'আমার অ্যাকাউন্ট ও প্রোফাইল' : 'Account & Profile'}
		</div>

		<button
			type="button"
			onclick={() => select('profile')}
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer min-h-[46px] {activeTab === 'profile'
				? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
				: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
		>
			<div class="flex items-center gap-3">
				<User class="w-4 h-4 {activeTab === 'profile' ? 'text-[#00EB79]' : 'text-slate-400'}" />
				<span class="text-xs sm:text-sm">{isBn ? 'ব্যক্তিগত তথ্য ও নিরাপত্তা' : 'Profile & Security'}</span>
			</div>
			<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
		</button>

		<button
			type="button"
			onclick={() => select('addresses')}
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer min-h-[46px] {activeTab === 'addresses'
				? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
				: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
		>
			<div class="flex items-center gap-3">
				<MapPin class="w-4 h-4 {activeTab === 'addresses' ? 'text-[#00EB79]' : 'text-slate-400'}" />
				<span class="text-xs sm:text-sm">{isBn ? 'সংরক্ষিত ঠিকানাসমূহ' : 'Saved Addresses'}</span>
			</div>
			<div class="flex items-center gap-1.5">
				<span class="px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-[10px] font-bold text-slate-600 dark:text-slate-400">
					{toBengaliNum(addresses.length, isBn)}
				</span>
				<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
			</div>
		</button>

		<button
			type="button"
			onclick={() => select('settings')}
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer min-h-[46px] {activeTab === 'settings'
				? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
				: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
		>
			<div class="flex items-center gap-3">
				<Settings class="w-4 h-4 {activeTab === 'settings' ? 'text-[#00EB79]' : 'text-slate-400'}" />
				<span class="text-xs sm:text-sm">{isBn ? 'সেটিংস ও নোটিফিকেশন' : 'Settings & Notifications'}</span>
			</div>
			<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
		</button>

		<!-- Section 3: Perks & Offers -->
		<div class="text-[10px] font-extrabold text-slate-400 uppercase tracking-wider px-3 pt-3 pb-1 border-t border-slate-100 dark:border-slate-800 mt-2">
			{isBn ? 'অফার, রিওয়ার্ড ও প্রিভিলেজ' : 'Offers & Rewards'}
		</div>

		<button
			type="button"
			onclick={() => select('vouchers')}
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer min-h-[46px] {activeTab === 'vouchers'
				? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
				: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
		>
			<div class="flex items-center gap-3">
				<Tag class="w-4 h-4 {activeTab === 'vouchers' ? 'text-[#00EB79]' : 'text-slate-400'}" />
				<span class="text-xs sm:text-sm">{isBn ? 'ভাউচার ও প্রমো কোড' : 'Vouchers & Promos'}</span>
			</div>
			<span class="px-2 py-0.5 rounded-full bg-emerald-100 dark:bg-emerald-950/60 text-[#00EB79] text-[10px] font-bold">
				{isBn ? '৩টি সক্রিয়' : '3 Active'}
			</span>
		</button>

		<button
			type="button"
			onclick={() => select('rewards')}
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer min-h-[46px] {activeTab === 'rewards'
				? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
				: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
		>
			<div class="flex items-center gap-3">
				<Gift class="w-4 h-4 text-amber-500" />
				<span class="text-xs sm:text-sm">{isBn ? 'রিওয়ার্ড পয়েন্ট' : 'Reward Points'}</span>
			</div>
			<div class="flex items-center gap-1.5">
				<span class="text-[11px] font-bold text-amber-600 dark:text-amber-400">
					{isBn ? '৪৫০ pts' : '450 pts'}
				</span>
				<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
			</div>
		</button>

		<button
			type="button"
			onclick={() => select('referrals')}
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer min-h-[46px] {activeTab === 'referrals'
				? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
				: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
		>
			<div class="flex items-center gap-3">
				<Users class="w-4 h-4 {activeTab === 'referrals' ? 'text-[#00EB79]' : 'text-slate-400'}" />
				<span class="text-xs sm:text-sm">{isBn ? 'বন্ধু ইনভাইট ও রেফারেল' : 'Invite & Earn'}</span>
			</div>
			<span class="px-2 py-0.5 rounded-full bg-emerald-100 dark:bg-emerald-950/60 text-emerald-800 dark:text-emerald-300 text-[10px] font-bold">
				{isBn ? '৳১০০ বোনাস' : '৳100 Bonus'}
			</span>
		</button>

		<!-- Section 4: Preferences & Help -->
		<div class="text-[10px] font-extrabold text-slate-400 uppercase tracking-wider px-3 pt-3 pb-1 border-t border-slate-100 dark:border-slate-800 mt-2">
			{isBn ? 'সহায়তা ও পার্টনারশিপ' : 'Support & Partnerships'}
		</div>

		<a
			href="/favorites"
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold transition-all cursor-pointer min-h-[46px]"
		>
			<div class="flex items-center gap-3">
				<Heart class="w-4 h-4 text-rose-500" />
				<span class="text-xs sm:text-sm">{isBn ? 'পছন্দের রেস্তোরাঁ ও মেনু' : 'Favorite Food & Places'}</span>
			</div>
			<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
		</a>

		<button
			type="button"
			onclick={() => select('help')}
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer min-h-[46px] {activeTab === 'help'
				? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
				: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
		>
			<div class="flex items-center gap-3">
				<HelpCircle class="w-4 h-4 {activeTab === 'help' ? 'text-[#00EB79]' : 'text-slate-400'}" />
				<span class="text-xs sm:text-sm">{isBn ? 'সাহায্য ও কাস্টমার কেয়ার' : 'Help & Customer Care'}</span>
			</div>
			<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
		</button>

		<a
			href="/merchant/onboarding"
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left hover:bg-amber-50 dark:hover:bg-amber-950/20 text-slate-700 dark:text-slate-300 font-semibold transition-all cursor-pointer group min-h-[46px]"
		>
			<div class="flex items-center gap-3">
				<Store class="w-4 h-4 text-amber-500 group-hover:scale-110 transition-transform" />
				<span class="text-xs sm:text-sm">{isBn ? 'মার্চেন্ট হিসেবে যুক্ত হোন' : 'Register as Merchant'}</span>
			</div>
			<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
		</a>

		<a
			href="/rider/onboarding"
			class="w-full flex items-center justify-between p-3 rounded-2xl text-left hover:bg-emerald-50 dark:hover:bg-emerald-950/20 text-slate-700 dark:text-slate-300 font-semibold transition-all cursor-pointer group min-h-[46px]"
		>
			<div class="flex items-center gap-3">
				<Bike class="w-4 h-4 text-emerald-500 group-hover:scale-110 transition-transform" />
				<span class="text-xs sm:text-sm">{isBn ? 'রাইডার হিসেবে যুক্ত হোন' : 'Join as Rider'}</span>
			</div>
			<ChevronRight class="w-4 h-4 text-slate-300 dark:text-slate-600" />
		</a>

		<!-- Logout Button -->
		<div class="pt-2 border-t border-slate-100 dark:border-slate-800 mt-2">
			<button
				type="button"
				onclick={handleLogout}
				class="w-full flex items-center justify-between p-3 rounded-2xl text-left text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/20 font-bold transition-all cursor-pointer min-h-[46px]"
			>
				<div class="flex items-center gap-3">
					<LogOut class="w-4 h-4 text-rose-600" />
					<span class="text-xs sm:text-sm">{isBn ? 'লগআউট করুন' : 'Log Out'}</span>
				</div>
				<ChevronRight class="w-4 h-4 text-rose-300" />
			</button>
		</div>
	</div>
</div>
