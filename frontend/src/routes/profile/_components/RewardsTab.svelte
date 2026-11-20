<script lang="ts">
  import { Gift, Sparkles } from "lucide-svelte";
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
  }

  let {
    activeTab,
  }: Props = $props();
</script>

					<!-- ================================================ -->
					<!-- TAB 7: REWARDS / LOYALTY POINTS                  -->
					<!-- ================================================ -->
					{#if activeTab === 'rewards'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div class="flex items-center justify-between flex-wrap gap-3 pb-4 border-b border-slate-100 dark:border-slate-800">
								<div>
									<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
										<Gift class="w-5 h-5 text-amber-500" />
										<span>পয়েন্ট ও রিওয়ার্ড</span>
									</h2>
									<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">প্রতিটি অর্ডারে পয়েন্ট অর্জন করুন এবং খাবার অর্ডারে ডিসকাউন্ট নিন।</p>
								</div>

								<div class="text-right">
									<div class="text-2xl font-black text-amber-500">৪৫০ পয়েন্ট</div>
									<span class="text-[10px] text-slate-400 font-bold">ব্যালেন্স সমমূল্য ৳৪৫</span>
								</div>
							</div>

							<div class="p-4 rounded-2xl bg-amber-50/60 dark:bg-amber-950/20 border border-amber-300/30 text-xs text-slate-700 dark:text-slate-300 space-y-2">
								<div class="font-bold text-amber-800 dark:text-amber-400 flex items-center gap-1.5">
									<Sparkles class="w-4 h-4" />
									<span>পয়েন্ট অর্জনের নিয়ম:</span>
								</div>
								<p class="text-slate-600 dark:text-slate-400 leading-relaxed">
									প্রতি ৳১০০ অর্ডারে আপনি পাবেন ১০ পয়েন্ট। ৫০০ পয়েন্ট জমা হলে পরবর্তী অর্ডারে সরাসরি ৳৫০ ফ্ল্যাট ডিসকাউন্ট ভাউচারে কনভার্ট করতে পারবেন।
								</p>
							</div>
						</div>
					{/if}
