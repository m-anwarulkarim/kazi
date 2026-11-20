<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { Copy, Users } from "lucide-svelte";
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    copyToClipboard: (...args: any[]) => any;
  }

  let {
    activeTab,
    copyToClipboard,
  }: Props = $props();
</script>

					<!-- ================================================ -->
					<!-- TAB 8: REFER & EARN                              -->
					<!-- ================================================ -->
					{#if activeTab === 'referrals'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div class="text-center space-y-2 max-w-md mx-auto">
								<div class="w-14 h-14 rounded-2xl bg-pink-100 dark:bg-pink-950/40 text-[#00EB79] flex items-center justify-center mx-auto shadow-xs">
									<Users class="w-7 h-7" />
								</div>
								<h2 class="text-xl font-black text-slate-900 dark:text-white">
									বন্ধু ইনভাইট করুন, আয় করুন ৳১০০
								</h2>
								<p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed">
									আপনার রেফারেল কোড দিয়ে কোনো বন্ধু সাইন-আপ করে প্রথম অর্ডার সম্পন্ন করলেই আপনারা দুজনেই পাবেন ৳১০০ ডিসকাউন্ট ভাউচার!
								</p>
							</div>

							<!-- Referral Code Box -->
							<div class="p-5 rounded-2xl bg-slate-50 dark:bg-slate-800/80 border border-slate-200 dark:border-slate-700 max-w-md mx-auto space-y-3 text-center">
								<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">আপনার ইউনিক রেফারেল কোড</div>
								<div class="text-2xl font-black font-mono tracking-widest text-[#00EB79] bg-white dark:bg-slate-900 py-2 rounded-xl border border-slate-200 dark:border-slate-700">
									KAZI-ANW7
								</div>
								<Button
									onclick={() => copyToClipboard('KAZI-ANW7', 'রেফারেল কোড কপি করা হয়েছে! বন্ধুদের পাঠান।')}
									class="w-full bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl text-xs font-bold h-10 gap-2 cursor-pointer"
								>
									<Copy class="w-4 h-4" />
									<span>রেফারেল কোড কপি করুন</span>
								</Button>
							</div>
						</div>
					{/if}
