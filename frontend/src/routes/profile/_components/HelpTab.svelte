<script lang="ts">
  import { HelpCircle, Phone } from "lucide-svelte";
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
  }

  let {
    activeTab,
  }: Props = $props();
</script>

					<!-- ================================================ -->
					<!-- TAB 9: HELP CENTER & HOTLINE                     -->
					<!-- ================================================ -->
					{#if activeTab === 'help'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div>
								<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">সাহায্য ও সাপোর্ট সেন্টার</h2>
								<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">অর্ডার সংক্রান্ত যেকোনো সমস্যা বা তথ্যের জন্য আমরা ২৪/৭ প্রস্তুত।</p>
							</div>

							<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
								<div class="p-5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 space-y-2">
									<div class="w-10 h-10 rounded-xl bg-pink-100 dark:bg-pink-950/40 text-[#00EB79] flex items-center justify-center">
										<Phone class="w-5 h-5" />
									</div>
									<h3 class="font-bold text-sm text-slate-900 dark:text-white">কাস্টমার কেয়ার হটলাইন</h3>
									<p class="text-xs text-slate-500">২৪ ঘণ্টা কাস্টমার সাপোর্ট লাইন খোলা রয়েছে</p>
									<a href="tel:+442079934043" class="text-xs font-black text-[#00EB79] hover:underline block pt-1">
										+44 207 993 4043 ↗
									</a>
								</div>

								<div class="p-5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 space-y-2">
									<div class="w-10 h-10 rounded-xl bg-violet-100 dark:bg-violet-950/40 text-[#00EB79] flex items-center justify-center">
										<HelpCircle class="w-5 h-5" />
									</div>
									<h3 class="font-bold text-sm text-slate-900 dark:text-white">সাপোর্ট টিকিট ও চ্যাট</h3>
									<p class="text-xs text-slate-500">অর্ডার মিসিং বা রিফান্ডের অনুরোধ জানান</p>
									<a href="/support" class="text-xs font-black text-[#00EB79] hover:underline block pt-1">
										সাপোর্ট পোর্টালে যান →
									</a>
								</div>
							</div>
						</div>
					{/if}
