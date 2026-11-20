<script lang="ts">
  import { Briefcase, Check, Home, MapPin, Plus, RefreshCw, Trash2, X } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import type { FoodpandaTab, AddressItem } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    addresses: AddressItem[];
    handleAddAddress: (...args: any[]) => any;
    handleDeleteAddress: (...args: any[]) => any;
    newAddressLine: string;
    newInstructions: string;
    newIsDefault: boolean;
    newLabel: 'Home' | 'Work' | 'Other';
    savingAddress: boolean;
    showAddAddress: boolean;
  }

  let {
    activeTab,
    addresses,
    handleAddAddress,
    handleDeleteAddress,
    newAddressLine = $bindable(),
    newInstructions = $bindable(),
    newIsDefault = $bindable(),
    newLabel = $bindable(),
    savingAddress,
    showAddAddress = $bindable(),
  }: Props = $props();
</script>

					<!-- ================================================ -->
					<!-- TAB 3: SAVED ADDRESSES                           -->
					<!-- ================================================ -->
					{#if activeTab === 'addresses'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800 flex-wrap gap-3">
								<div>
									<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">সংরক্ষিত ঠিকানাসমূহ</h2>
									<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">অর্ডারের সময় দ্রুততম ডেলিভারির জন্য আপনার বাসা ও অফিসের ঠিকানা সেভ রাখুন।</p>
								</div>

								<Button
									size="sm"
									class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl h-9 px-4 text-xs font-bold shadow-xs gap-1.5 cursor-pointer"
									onclick={() => (showAddAddress = !showAddAddress)}
								>
									{#if showAddAddress}
										<X class="w-3.5 h-3.5" />
										<span>বাতিল</span>
									{:else}
										<Plus class="w-3.5 h-3.5" />
										<span>+ নতুন ঠিকানা যোগ</span>
									{/if}
								</Button>
							</div>

							<!-- Inline Add Form -->
							{#if showAddAddress}
								<div class="p-5 rounded-2xl bg-pink-50/40 dark:bg-pink-950/20 border border-[#00EB79]/20 space-y-4">
									<h3 class="text-xs font-extrabold text-[#00EB79] uppercase tracking-wider">
										নতুন ডেলিভারি ঠিকানা ফরম
									</h3>

									<form onsubmit={(e) => { e.preventDefault(); handleAddAddress(); }} class="space-y-3.5">
										<!-- Label selector -->
										<div>
											<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">ঠিকানার ধরন</span>
											<div class="flex items-center gap-2">
												{#each ['Home', 'Work', 'Other'] as lbl}
													<button
														type="button"
														onclick={() => (newLabel = lbl as any)}
														class="px-3.5 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {newLabel === lbl
															? 'bg-[#00EB79] text-[#04110D] shadow-2xs'
															: 'bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-400 border border-slate-200 dark:border-slate-700'}"
													>
														{lbl === 'Home' ? 'বাসা (Home)' : lbl === 'Work' ? 'অফিস (Work)' : 'অন্যান্য (Other)'}
													</button>
												{/each}
											</div>
										</div>

										<!-- Detailed Address Line -->
										<div>
											<label for="addr-line" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">বিস্তারিত ঠিকানা (বাড়ি, রোড, এলাকা)</label>
											<input
												id="addr-line"
												type="text"
												bind:value={newAddressLine}
												placeholder="যেমন: বাড়ি ৪৫, রোড ৮, ধানমন্ডি, ঢাকা"
												class="w-full px-3.5 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
											/>
										</div>

										<!-- Delivery Notes -->
										<div>
											<label for="addr-inst" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ডেলিভারি রাইডারের জন্য নোট (ঐচ্ছিক)</label>
											<input
												id="addr-inst"
												type="text"
												bind:value={newInstructions}
												placeholder="যেমন: ৩য় তলা, কলিংবেল চাপুন"
												class="w-full px-3.5 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
											/>
										</div>

										<div class="flex items-center gap-2 pt-1">
											<input
												type="checkbox"
												id="set-default-addr"
												bind:checked={newIsDefault}
												class="rounded border-slate-300 text-[#00EB79] focus:ring-[#00EB79]"
											/>
											<label for="set-default-addr" class="text-xs font-semibold text-slate-700 dark:text-slate-300 cursor-pointer">
												এই ঠিকানাকে ডিফল্ট ডেলিভারি লোকেশন হিসেবে সেট করুন
											</label>
										</div>

										<div class="flex items-center gap-2.5 pt-2">
											<Button
												type="submit"
												disabled={savingAddress}
												class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl h-10 px-5 text-xs font-bold shadow-xs gap-1.5 cursor-pointer"
											>
												{#if savingAddress}
													<RefreshCw class="w-3.5 h-3.5 animate-spin" />
													<span>সংরক্ষণ হচ্ছে...</span>
												{:else}
													<Check class="w-3.5 h-3.5" />
													<span>ঠিকানা সংরক্ষণ করুন</span>
												{/if}
											</Button>

											<Button
												type="button"
												variant="outline"
												class="rounded-xl border-slate-200 dark:border-slate-700 h-10 px-4 text-xs font-semibold cursor-pointer"
												onclick={() => (showAddAddress = false)}
											>
												বাতিল
											</Button>
										</div>
									</form>
								</div>
							{/if}

							<!-- Saved Addresses Grid -->
							{#if addresses.length === 0}
								<div class="text-center py-12 bg-slate-50 dark:bg-slate-800/40 rounded-2xl border border-dashed border-slate-200 dark:border-slate-700 text-slate-400 text-xs">
									কোনো ঠিকানা সেভ করা নেই। উপরে "নতুন ঠিকানা যোগ" বাটনে ক্লিক করে যুক্ত করুন।
								</div>
							{:else}
								<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
									{#each addresses as addr}
										<div class="p-5 rounded-2xl bg-slate-50/70 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 hover:border-[#00EB79]/40 transition-all flex flex-col justify-between gap-4">
											<div class="space-y-2">
												<div class="flex items-center justify-between">
													<div class="flex items-center gap-2">
														<div class="w-8 h-8 rounded-xl bg-pink-100 dark:bg-pink-950/50 text-[#00EB79] flex items-center justify-center shrink-0">
															{#if addr.label === 'Home'}
																<Home class="w-4 h-4" />
															{:else if addr.label === 'Work'}
																<Briefcase class="w-4 h-4" />
															{:else}
																<MapPin class="w-4 h-4" />
															{/if}
														</div>
														<span class="font-black text-sm text-slate-900 dark:text-white">{addr.label}</span>
													</div>

													{#if addr.is_default}
														<span class="px-2.5 py-0.5 rounded-full bg-emerald-100 text-emerald-800 text-[10px] font-bold">
															ডিফল্ট
														</span>
													{/if}
												</div>

												<p class="text-xs text-slate-700 dark:text-slate-300 leading-relaxed pt-1 font-medium">
													{addr.address_line}
												</p>

												{#if addr.delivery_instructions}
													<div class="text-[11px] text-slate-500 font-medium">
														রাইডার নোট: {addr.delivery_instructions}
													</div>
												{/if}
											</div>

											<div class="pt-3 border-t border-slate-200/60 dark:border-slate-700 flex items-center justify-end">
												<Button
													variant="ghost"
													size="sm"
													class="rounded-xl text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/20 h-8 px-2.5 text-xs font-semibold gap-1 cursor-pointer"
													onclick={() => handleDeleteAddress(addr.id)}
												>
													<Trash2 class="w-3.5 h-3.5" />
													<span>মুছে ফেলুন</span>
												</Button>
											</div>
										</div>
									{/each}
								</div>
							{/if}
						</div>
					{/if}
