<script lang="ts">
  import { LogOut, Bell, Shield, Store, Bike, ChevronRight } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    handleLogout?: (...args: any[]) => any;
  }

  let {
    activeTab,
    handleLogout,
  }: Props = $props();
</script>

<!-- ================================================ -->
<!-- TAB 10: SETTINGS                                 -->
<!-- ================================================ -->
{#if activeTab === 'settings'}
	<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 lg:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
		<div>
			<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">সেটিংস ও পছন্দসমূহ</h2>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">আপনার নোটিফিকেশন ও অ্যাকাউন্ট প্রেফারেন্স নির্ধারণ করুন।</p>
		</div>

		<div class="space-y-3">
			<div class="flex items-center justify-between p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
				<div>
					<div class="text-xs font-bold text-slate-900 dark:text-white">SMS ও পুশ নোটিফিকেশন</div>
					<div class="text-[11px] text-slate-500">অর্ডার স্ট্যাটাস ও অফারের আপডেট ফোনে পান</div>
				</div>
				<input type="checkbox" checked class="w-4 h-4 rounded border-slate-300 text-[#00EB79] focus:ring-[#00EB79]" />
			</div>

			<div class="flex items-center justify-between p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
				<div>
					<div class="text-xs font-bold text-slate-900 dark:text-white">প্রমোশনাল ইমেইল ও ডিসকাউন্ট অ্যালার্ট</div>
					<div class="text-[11px] text-slate-500">সাপ্তাহিক স্পেশাল ভাউচার ইমেইলে পান</div>
				</div>
				<input type="checkbox" checked class="w-4 h-4 rounded border-slate-300 text-[#00EB79] focus:ring-[#00EB79]" />
			</div>
		</div>

		<!-- Partner Links -->
		<div class="pt-4 border-t border-slate-100 dark:border-slate-800 space-y-2">
			<h3 class="text-xs font-bold text-slate-400 uppercase tracking-wider">পার্টনার নেটওয়ার্ক</h3>
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
				<a
					href="/merchant/onboarding"
					class="p-3.5 rounded-2xl bg-amber-50/60 dark:bg-amber-950/20 border border-amber-500/30 flex items-center justify-between hover:bg-amber-100/60 transition-all text-slate-800 dark:text-slate-200"
				>
					<div class="flex items-center gap-2.5">
						<Store class="w-4 h-4 text-amber-500" />
						<span class="text-xs font-bold">মার্চেন্ট হিসেবে যুক্ত হোন</span>
					</div>
					<ChevronRight class="w-4 h-4 text-amber-500" />
				</a>

				<a
					href="/rider/onboarding"
					class="p-3.5 rounded-2xl bg-emerald-50/60 dark:bg-emerald-950/20 border border-emerald-500/30 flex items-center justify-between hover:bg-emerald-100/60 transition-all text-slate-800 dark:text-slate-200"
				>
					<div class="flex items-center gap-2.5">
						<Bike class="w-4 h-4 text-emerald-500" />
						<span class="text-xs font-bold">রাইডার হিসেবে যুক্ত হোন</span>
					</div>
					<ChevronRight class="w-4 h-4 text-emerald-500" />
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
					<span>অ্যাকাউন্ট থেকে লগআউট করুন</span>
				</Button>
			</div>
		{/if}
	</div>
{/if}
