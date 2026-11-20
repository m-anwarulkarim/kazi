<script lang="ts">
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
  }

  let {
    activeTab,
  }: Props = $props();
</script>

					<!-- ================================================ -->
					<!-- TAB 10: SETTINGS                                 -->
					<!-- ================================================ -->
					{#if activeTab === 'settings'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div>
								<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">সেটিংস ও পছন্দসমূহ</h2>
								<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">আপনার নোটিফিকেশন ও অ্যাকাউন্ট প্রেফারেন্স নির্ধারণ করুন।</p>
							</div>

							<div class="space-y-4">
								<div class="flex items-center justify-between p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
									<div>
										<div class="text-xs font-bold text-slate-900 dark:text-white">SMS ও পুশ নোটিফিকেশন</div>
										<div class="text-[11px] text-slate-500">অর্ডার স্ট্যাটাস ও অফারের আপডেট ফোনে পান</div>
									</div>
									<input type="checkbox" checked class="rounded border-slate-300 text-[#00EB79] focus:ring-[#00EB79]" />
								</div>

								<div class="flex items-center justify-between p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
									<div>
										<div class="text-xs font-bold text-slate-900 dark:text-white">প্রমোশনাল ইমেইল ও ডিসকাউন্ট অ্যালার্ট</div>
										<div class="text-[11px] text-slate-500">সাপ্তাহিক স্পেশাল ভাউচার ইমেইলে পান</div>
									</div>
									<input type="checkbox" checked class="rounded border-slate-300 text-[#00EB79] focus:ring-[#00EB79]" />
								</div>
							</div>
						</div>
					{/if}
