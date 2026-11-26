<script lang="ts">
  import { ArrowRight, Lock, Phone, RefreshCw, User } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";

  interface Props {
    handleLogin: (...args: any[]) => any;
    isLoggingIn: boolean;
    loginPassword: string;
    loginPhone: string;
  }

  let {
    handleLogin,
    isLoggingIn,
    loginPassword = $bindable(),
    loginPhone = $bindable(),
  }: Props = $props();
</script>

			<!-- Guest Login Card -->
			<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm max-w-lg mx-auto space-y-6">
				<div class="text-center space-y-2">
					<div class="w-14 h-14 rounded-2xl bg-[#00EB79]/10 text-[#00EB79] flex items-center justify-center mx-auto border border-[#00EB79]/20 shadow-xs">
						<User class="w-7 h-7" />
					</div>
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
						কাস্টমার একাউন্টে প্রবেশ করুন
					</h1>
					<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400">
						আপনার অর্ডার ট্র্যাক, সংরক্ষিত ঠিকানা, ভাউচার ও ওয়ালেট ব্যালেন্স দেখতে লগইন করুন।
					</p>
				</div>

				<form onsubmit={(e) => { e.preventDefault(); handleLogin(); }} class="space-y-4">
					<div>
						<label for="cust-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ফোন নম্বর</label>
						<div class="relative">
							<Phone class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
							<input
								id="cust-phone"
								type="text"
								bind:value={loginPhone}
								placeholder="+880... / +44... / +1..."
								class="w-full pl-9 pr-3 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
							/>
						</div>
					</div>

					<div>
						<label for="cust-pass" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">পাসওয়ার্ড</label>
						<div class="relative">
							<Lock class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
							<input
								id="cust-pass"
								type="password"
								bind:value={loginPassword}
								placeholder="আপনার পাসওয়ার্ড দিন"
								class="w-full pl-9 pr-3 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
							/>
						</div>
					</div>

					<Button
						type="submit"
						disabled={isLoggingIn}
						class="w-full bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl h-11 text-xs sm:text-sm font-bold shadow-md shadow-[#00EB79]/25 gap-2 cursor-pointer"
					>
						{#if isLoggingIn}
							<RefreshCw class="w-4 h-4 animate-spin" />
							<span>লগইন হচ্ছে...</span>
						{:else}
							<span>একাউন্টে প্রবেশ করুন</span>
							<ArrowRight class="w-4 h-4" />
						{/if}
					</Button>
				</form>
			</div>
