<script lang="ts">
  import { ChevronRight, Gift, Heart, HelpCircle, LogOut, MapPin, Package, Settings, Tag, User, Users, Wallet, Store, Bike } from "lucide-svelte";
  import { walletStore } from "$lib/stores/wallet.svelte";
  import { toBengaliNum } from "../_lib/profile-data";
  import type { FoodpandaTab, AddressItem, CustomerOrder, UserProfile } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    addresses: AddressItem[];
    handleLogout: (...args: any[]) => any;
    orders: CustomerOrder[];
    profile: UserProfile | null;
  }

  let {
    activeTab = $bindable(),
    addresses,
    handleLogout,
    orders,
    profile,
  }: Props = $props();
</script>

				<!-- ==================================================== -->
				<!-- LEFT SIDEBAR: FOODPANDA GROUPED MENU                 -->
				<!-- ==================================================== -->
				<div class="lg:col-span-4 space-y-4">
					<!-- Foodpanda Navigation Menu Card -->
					<div class="bg-white dark:bg-slate-900 rounded-3xl p-3 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-1">
						
						<!-- Section 1: Orders -->
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider px-3 pt-2 pb-1">
							অর্ডার ও লেনদেন
						</div>

						<button
							type="button"
							onclick={() => (activeTab = 'orders')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'orders'
								? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Package class="w-4 h-4 {activeTab === 'orders' ? 'text-[#00EB79]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">আমার অর্ডার ও রিরঅর্ডার</span>
							</div>
							<div class="flex items-center gap-1.5">
								<span class="px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-[10px] font-bold text-slate-600 dark:text-slate-400">
									{toBengaliNum(orders.length)}
								</span>
								<ChevronRight class="w-4 h-4 text-slate-300" />
							</div>
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'wallet')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'wallet'
								? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Wallet class="w-4 h-4 {activeTab === 'wallet' ? 'text-[#00EB79]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">পেমেন্ট পদ্ধতি ও ওয়ালেট</span>
							</div>
							<div class="flex items-center gap-1.5">
								<span class="text-xs font-black text-emerald-600">
									{walletStore.balanceFormatted}
								</span>
								<ChevronRight class="w-4 h-4 text-slate-300" />
							</div>
						</button>

						<!-- Section 2: Account -->
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider px-3 pt-3 pb-1 border-t border-slate-100 dark:border-slate-800 mt-2">
							আমার অ্যাকাউন্ট ও প্রোফাইল
						</div>

						<button
							type="button"
							onclick={() => (activeTab = 'profile')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'profile'
								? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<User class="w-4 h-4 {activeTab === 'profile' ? 'text-[#00EB79]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">ব্যক্তিগত তথ্য ও নিরাপত্তা</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'addresses')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'addresses'
								? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<MapPin class="w-4 h-4 {activeTab === 'addresses' ? 'text-[#00EB79]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">সংরক্ষিত ঠিকানাসমূহ</span>
							</div>
							<div class="flex items-center gap-1.5">
								<span class="px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-[10px] font-bold text-slate-600 dark:text-slate-400">
									{toBengaliNum(addresses.length)}
								</span>
								<ChevronRight class="w-4 h-4 text-slate-300" />
							</div>
						</button>

						<!-- Section 3: Perks -->
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider px-3 pt-3 pb-1 border-t border-slate-100 dark:border-slate-800 mt-2">
							অফার, রিওয়ার্ড ও প্রিভিলেজ
						</div>

						<button
							type="button"
							onclick={() => (activeTab = 'vouchers')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'vouchers'
								? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Tag class="w-4 h-4 {activeTab === 'vouchers' ? 'text-[#00EB79]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">ভাউচার ও প্রমো কোড</span>
							</div>
							<span class="px-2 py-0.5 rounded-full bg-pink-100 text-[#00EB79] text-[10px] font-bold">
								৩টি
							</span>
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'rewards')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'rewards'
								? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Gift class="w-4 h-4 text-amber-500" />
								<span class="text-xs sm:text-sm">রিওয়ার্ড পয়েন্ট</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'referrals')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'referrals'
								? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Users class="w-4 h-4 {activeTab === 'referrals' ? 'text-[#00EB79]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">বন্ধু ইনভাইট ও রেফারেল</span>
							</div>
							<span class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-800 text-[10px] font-bold">
								৳১০০ বোনাস
							</span>
						</button>

						<!-- Section 4: Preferences & Help -->
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider px-3 pt-3 pb-1 border-t border-slate-100 dark:border-slate-800 mt-2">
							সহায়তা ও সেটিংস
						</div>

						<a
							href="/favorites"
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold transition-all cursor-pointer"
						>
							<div class="flex items-center gap-3">
								<Heart class="w-4 h-4 text-rose-500" />
								<span class="text-xs sm:text-sm">পছন্দের রেস্তোরাঁ ও মেনু</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</a>

						<button
							type="button"
							onclick={() => (activeTab = 'help')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'help'
								? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<HelpCircle class="w-4 h-4 {activeTab === 'help' ? 'text-[#00EB79]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">সাহায্য ও কাস্টমার কেয়ার</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</button>

						<button
							type="button"
							onclick={() => (activeTab = 'settings')}
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left transition-all cursor-pointer {activeTab === 'settings'
								? 'bg-[#00EB79]/10 text-[#00EB79] font-bold border-l-4 border-[#00EB79]'
								: 'hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold'}"
						>
							<div class="flex items-center gap-3">
								<Settings class="w-4 h-4 {activeTab === 'settings' ? 'text-[#00EB79]' : 'text-slate-400'}" />
								<span class="text-xs sm:text-sm">সেটিংস ও নোটিফিকেশন</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</button>

						<!-- Section 5: Partner Network -->
						<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider px-3 pt-3 pb-1 border-t border-slate-100 dark:border-slate-800 mt-2">
							পার্টনারশিপ ও আবেদন / Partner Network
						</div>

						<a
							href="/merchant/onboarding"
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left hover:bg-amber-50 dark:hover:bg-amber-950/20 text-slate-700 dark:text-slate-300 font-semibold transition-all cursor-pointer group"
						>
							<div class="flex items-center gap-3">
								<Store class="w-4 h-4 text-amber-500 group-hover:scale-110 transition-transform" />
								<span class="text-xs sm:text-sm">Become a merchant / মার্চেন্ট হোন</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</a>

						<a
							href="/rider/onboarding"
							class="w-full flex items-center justify-between p-3 rounded-2xl text-left hover:bg-emerald-50 dark:hover:bg-emerald-950/20 text-slate-700 dark:text-slate-300 font-semibold transition-all cursor-pointer group"
						>
							<div class="flex items-center gap-3">
								<Bike class="w-4 h-4 text-emerald-500 group-hover:scale-110 transition-transform" />
								<span class="text-xs sm:text-sm">Become a rider / রাইডার হোন</span>
							</div>
							<ChevronRight class="w-4 h-4 text-slate-300" />
						</a>

						<!-- Logout Button -->
						<div class="pt-2 border-t border-slate-100 dark:border-slate-800 mt-2">
							<button
								type="button"
								onclick={handleLogout}
								class="w-full flex items-center justify-between p-3 rounded-2xl text-left text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/20 font-bold transition-all cursor-pointer"
							>
								<div class="flex items-center gap-3">
									<LogOut class="w-4 h-4 text-rose-600" />
									<span class="text-xs sm:text-sm">লগআউট করুন</span>
								</div>
								<ChevronRight class="w-4 h-4 text-rose-300" />
							</button>
						</div>
					</div>
				</div>
