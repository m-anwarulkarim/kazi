<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { CheckCircle2, Clock, Copy, Headphones, KeyRound, Loader2, Phone, QrCode, Radio, ScanLine, ShieldAlert, ShieldCheck, Star, XCircle, Zap } from "lucide-svelte";
  import { CANCEL_REASONS, STATUS_STEPS, formatBDT, getStatusSteps, statusBadgeText, stepIndex } from "../_lib/ride-data";
  import type { RideTrip } from "../_lib/types";
  import { onMount } from "svelte";
  import QRCode from "qrcode";

  interface Props {
    activeRide: RideTrip;
    cancelActiveRide: (...args: any[]) => any;
    cancelReason: string;
    cancelling: boolean;
    copyPIN: (...args: any[]) => any;
    driverDistanceKm: any;
    isBn: any;
    paymentMethodLabel: (...args: any[]) => any;
    showCancelBox: boolean;
  }

  let {
    activeRide,
    cancelActiveRide,
    cancelReason = $bindable(),
    cancelling,
    copyPIN,
    driverDistanceKm,
    isBn,
    paymentMethodLabel,
    showCancelBox = $bindable(),
  }: Props = $props();

  const isDriverConfirmed = $derived(
    Boolean(activeRide?.driver) ||
    activeRide?.status === "accepted" ||
    activeRide?.status === "driver_arriving"
  );

  let qrCanvas: HTMLCanvasElement;
  let qrGenerated = $state(false);
  let showPinCode = $state(false);

  $effect(() => {
    const pin = activeRide?.metadata?.start_pin;
    const shouldShow =
      pin &&
      isDriverConfirmed &&
      activeRide.status !== "in_progress" &&
      activeRide.status !== "completed";
    if (shouldShow && qrCanvas) {
      QRCode.toCanvas(qrCanvas, `KAZI-PIN:${pin}`, {
        width: 160,
        margin: 1,
        color: { dark: "#04110D", light: "#ecfdf5" },
        errorCorrectionLevel: "H",
      })
        .then(() => {
          qrGenerated = true;
        })
        .catch(() => {
          qrGenerated = false;
        });
    } else {
      qrGenerated = false;
    }
  });
</script>

						<!-- ACTIVE RIDE LIVE CONSOLE -->
						<div class="space-y-4">
							<div class="flex items-center justify-between gap-2">
								<Badge class="bg-[#00EB79]/15 text-emerald-700 dark:text-[#00EB79] border-[#00EB79]/30 text-xs font-black px-3 py-1">
									{#if activeRide.status === 'requested'}
										<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
									{:else}
										<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
									{/if}
									{statusBadgeText(activeRide.status, isBn)}
								</Badge>
								<span class="text-xl font-black text-emerald-600 dark:text-[#00EB79] font-mono">
									{formatBDT(activeRide.total_fare)}
								</span>
							</div>

							<!-- 4-Step Progress with Distinct Status Icons -->
							<div class="grid grid-cols-4 gap-2 pt-1">
								{#each getStatusSteps(isBn).slice(0, 4) as step, idx}
									{@const currentIdx = stepIndex(activeRide.status)}
									{@const isPassed = currentIdx > idx}
									{@const isCurrent = currentIdx === idx}
									{@const active = isPassed || isCurrent}
									{@const StepIcon = step.icon}
									<div class="space-y-1.5 flex flex-col items-center text-center">
										<div class="w-full flex items-center gap-1">
											<div
												class="w-6 h-6 rounded-full flex items-center justify-center shrink-0 text-xs transition-all {isCurrent
													? 'bg-[#00EB79] text-[#04110D] shadow-sm shadow-[#00EB79]/40 ring-2 ring-[#00EB79]/30'
													: isPassed
														? 'bg-emerald-500/20 text-[#00EB79]'
														: 'bg-slate-100 dark:bg-white/10 text-slate-400'}"
											>
												<svelte:component this={StepIcon} class="w-3.5 h-3.5" />
											</div>
											<div
												class="h-1 flex-1 rounded-full transition-all {active
													? 'bg-[#00EB79]'
													: 'bg-slate-200 dark:bg-white/10'}"
											></div>
										</div>
										<p class="text-[10px] font-bold truncate w-full {isCurrent ? 'text-emerald-600 dark:text-[#00EB79]' : isPassed ? 'text-slate-600 dark:text-slate-300' : 'text-slate-400'}">
											{step.label}
										</p>
									</div>
								{/each}
							</div>

							<!-- Dynamic Status Console: Safety QR when Driver Confirmed, OR Animated Radar when Searching -->
							{#if isDriverConfirmed && activeRide.metadata?.start_pin && activeRide.status !== 'in_progress' && activeRide.status !== 'completed'}
								<!-- Confirmed Driver Safety Start PIN — QR Code -->
								<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 dark:bg-emerald-950/20 dark:border-emerald-800/40 flex flex-col items-center gap-3 text-center transition-all animate-in fade-in zoom-in-95 duration-300">
									<div class="flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#00EB79]/20 text-emerald-800 dark:text-[#00EB79] text-xs font-black">
										<ScanLine class="w-4 h-4 text-[#00EB79]" />
										<p class="text-[11px] uppercase tracking-wide">
											{isBn ? 'সেফটি স্টার্ট QR ও পিন' : 'Safety Start QR & PIN'}
										</p>
									</div>

									<!-- QR Canvas — tap to reveal PIN code -->
									<button
										type="button"
										class="rounded-xl overflow-hidden shadow-md border border-emerald-200 dark:border-emerald-800/40 bg-emerald-50 cursor-pointer transition-transform active:scale-95 relative"
										onclick={() => (showPinCode = !showPinCode)}
									>
										<canvas
											bind:this={qrCanvas}
											class="block"
											style="width:160px;height:160px;"
										></canvas>
										{#if !showPinCode}
											<div class="absolute inset-0 flex items-end justify-center pb-1.5 pointer-events-none">
												<span class="bg-emerald-900/70 text-emerald-100 text-[9px] font-bold px-2 py-0.5 rounded-full backdrop-blur-sm">
													{t('tap_to_reveal_code')}
												</span>
											</div>
										{/if}
									</button>

									<!-- Revealed PIN Code -->
									{#if showPinCode && activeRide.metadata?.start_pin}
										<div class="flex items-center gap-2 mt-1">
											<span class="font-mono font-black text-2xl tracking-[0.3em] text-emerald-700 dark:text-[#00EB79]">
												{activeRide.metadata.start_pin}
											</span>
											<button
												type="button"
												onclick={() => copyPIN(activeRide.metadata?.start_pin || '')}
												class="w-7 h-7 rounded-lg bg-emerald-100 hover:bg-emerald-200 dark:bg-emerald-900/40 text-emerald-700 dark:text-[#00EB79] flex items-center justify-center cursor-pointer transition-colors"
												title={t('copy_pin')}
											>
												<Copy class="w-3.5 h-3.5" />
											</button>
										</div>
									{/if}

									<p class="text-[11px] text-slate-600 dark:text-emerald-200/80 leading-snug max-w-[240px]">
										{isBn
											? 'চালক আপনার কাছে পৌঁছালে QR কোড স্ক্যান করতে দিন অথবা পিন বলুন।'
											: t('let_the_driver_scan_the_qr_or_tap_to_reveal_the_co')}
									</p>
								</div>
							{:else if !isDriverConfirmed && activeRide.status !== 'completed' && activeRide.status !== 'cancelled'}
								<!-- Engaging Animated Driver Search / Radar Panel -->
								<div class="relative overflow-hidden p-5 rounded-2xl bg-linear-to-b from-emerald-500/10 via-emerald-500/5 to-transparent border border-emerald-500/20 dark:border-emerald-500/15 flex flex-col items-center text-center space-y-3.5 shadow-xs transition-all animate-in fade-in duration-300">
									
									<!-- Pulsing Sonar / Radar Rings -->
									<div class="relative flex items-center justify-center w-24 h-24 my-1">
										<span class="absolute inline-flex h-full w-full rounded-full bg-[#00EB79]/15 animate-ping duration-1000"></span>
										<span class="absolute inline-flex h-20 w-20 rounded-full bg-[#00EB79]/20 animate-pulse"></span>
										<span class="absolute inline-flex h-14 w-14 rounded-full bg-[#00EB79]/30"></span>
										<div class="relative z-10 w-12 h-12 rounded-2xl bg-[#00EB79] text-[#04110D] flex items-center justify-center shadow-lg shadow-[#00EB79]/30">
											<Radio class="w-6 h-6 animate-pulse" />
										</div>
										<!-- Nearby satellite driver dots -->
										<div class="absolute top-1 right-3 w-2.5 h-2.5 rounded-full bg-[#00EB79] animate-bounce shadow-sm"></div>
										<div class="absolute bottom-2 left-2 w-2 h-2 rounded-full bg-emerald-400 animate-ping"></div>
									</div>

									<!-- Title & Message -->
									<div class="space-y-1">
										<div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-emerald-500/15 text-emerald-700 dark:text-[#00EB79] text-xs font-black tracking-wide">
											<span class="w-2 h-2 rounded-full bg-[#00EB79] animate-ping"></span>
											{isBn ? 'নিকটস্থ ক্যাপ্টেন খোঁজা হচ্ছে' : 'Searching for nearby captain'}
										</div>
										<p class="text-xs text-slate-600 dark:text-slate-300 font-medium max-w-[270px] leading-relaxed pt-1">
											{isBn
												? 'আপনার পিকআপের কাছাকাছি সক্রিয় চালকদের রিকোয়েস্ট পাঠানো হয়েছে। দ্রুততম চালক নিশ্চিত হবে।'
												: 'Request sent to nearby online captains. Confirmation usually takes under a minute.'}
										</p>
									</div>

									<!-- Trust & Service Badges -->
									<div class="grid grid-cols-3 gap-2 w-full pt-1">
										<div class="p-2 rounded-xl bg-white/70 dark:bg-white/5 border border-slate-200/60 dark:border-white/5 flex flex-col items-center text-center gap-1 shadow-2xs">
											<ShieldCheck class="w-4 h-4 text-emerald-600 dark:text-[#00EB79]" />
											<span class="text-[10px] font-bold text-slate-700 dark:text-slate-300 leading-tight">
												{isBn ? 'ভেরিফাইড চালক' : 'Verified'}
											</span>
										</div>
										<div class="p-2 rounded-xl bg-white/70 dark:bg-white/5 border border-slate-200/60 dark:border-white/5 flex flex-col items-center text-center gap-1 shadow-2xs">
											<Zap class="w-4 h-4 text-amber-500" />
											<span class="text-[10px] font-bold text-slate-700 dark:text-slate-300 leading-tight">
												{isBn ? 'ন্যায্য মিটার রেট' : 'Fair Meter'}
											</span>
										</div>
										<div class="p-2 rounded-xl bg-white/70 dark:bg-white/5 border border-slate-200/60 dark:border-white/5 flex flex-col items-center text-center gap-1 shadow-2xs">
											<Clock class="w-4 h-4 text-cyan-500" />
											<span class="text-[10px] font-bold text-slate-700 dark:text-slate-300 leading-tight">
												{isBn ? 'গড়ে ৩০-৬০ সে.' : 'Avg 30-60s'}
											</span>
										</div>
									</div>

									<!-- Safety PIN Notice -->
									<div class="w-full flex items-center justify-center gap-1.5 px-3 py-2 rounded-xl bg-emerald-500/10 dark:bg-white/5 border border-emerald-500/20 dark:border-white/5 text-[11px] text-emerald-800 dark:text-emerald-300 font-medium">
										<KeyRound class="w-3.5 h-3.5 text-emerald-600 dark:text-[#00EB79] shrink-0" />
										<span>{isBn ? 'ড্রাইভার নিশ্চিত হলে এখানে সেফটি পিন ও QR কোড আসবে।' : 'Safety PIN & QR code will appear as soon as a driver accepts.'}</span>
									</div>
								</div>
							{/if}

							<!-- Assigned Driver Card -->
							{#if activeRide.driver}
								<div class="p-4 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 space-y-3">
									<div class="flex items-center justify-between gap-3">
										<div class="flex items-center gap-3">
											<div class="w-11 h-11 rounded-2xl bg-[#00EB79]/15 text-emerald-700 dark:text-[#00EB79] font-black flex items-center justify-center text-base">
												{(activeRide.driver.user?.full_name || 'D').charAt(0)}
											</div>
											<div>
												<p class="text-sm font-black text-slate-900 dark:text-white">
													{activeRide.driver.user?.full_name || 'KAZI ক্যাপ্টেন'}
												</p>
												<p class="text-[11px] text-slate-500 dark:text-slate-400 flex flex-wrap items-center gap-1.5">
													<span class="uppercase font-bold">{activeRide.driver.vehicle_type || activeRide.vehicle_type}</span>
													{#if activeRide.driver.vehicle_number}
														<span>• {activeRide.driver.vehicle_number}</span>
													{/if}
													{#if activeRide.driver.rating_avg && activeRide.driver.rating_avg > 0}
														<span class="inline-flex items-center gap-0.5 text-amber-500 font-bold">
															<Star class="w-3 h-3 fill-amber-400" />
															{activeRide.driver.rating_avg.toFixed(1)}
														</span>
													{:else}
														<span class="inline-flex items-center gap-0.5 text-emerald-600 dark:text-[#00EB79] font-bold text-[10px]">
															<Star class="w-3 h-3 fill-emerald-400" />
															{t('new_captain')}
														</span>
													{/if}
													{#if driverDistanceKm !== null}
														<span class="text-emerald-600 dark:text-[#00EB79] font-semibold text-[10px]">
															• {driverDistanceKm} কিমি দূরে
														</span>
													{/if}
												</p>
											</div>
										</div>
										{#if activeRide.driver.user?.phone}
											<a
												href="tel:{activeRide.driver.user.phone}"
												class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black shadow-xs hover:bg-[#00D16B] transition-colors"
											>
												<Phone class="w-3.5 h-3.5" /> {t('call')}
											</a>
										{/if}
									</div>
								</div>
							{/if}

							<!-- Route Summary -->
							<div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 space-y-2 text-xs">
								<div class="flex items-start gap-2">
									<span class="w-2.5 h-2.5 rounded-full bg-[#00EB79] mt-1 shrink-0"></span>
									<div>
										<p class="text-[10px] text-slate-500 dark:text-slate-400 font-bold">{t('otype_pickup')}</p>
										<p class="font-semibold text-slate-900 dark:text-white">{activeRide.pickup_address || 'নির্ধারিত পিকআপ'}</p>
									</div>
								</div>
								<div class="flex items-start gap-2">
									<span class="w-2.5 h-2.5 rounded-full bg-rose-500 mt-1 shrink-0"></span>
									<div>
										<p class="text-[10px] text-slate-500 dark:text-slate-400 font-bold">{t('dropoff')}</p>
										<p class="font-semibold text-slate-900 dark:text-white">{activeRide.dropoff_address || 'নির্ধারিত গন্তব্য'}</p>
									</div>
								</div>
								<div class="pt-2 border-t border-slate-200 dark:border-white/10 flex items-center justify-between text-[11px] text-slate-500 dark:text-slate-400">
									<span>{t('admin_col_payment')}: <b class="text-slate-800 dark:text-white">{paymentMethodLabel(activeRide.payment_method)}</b></span>
									{#if activeRide.distance_meters}
										<span>{t('distance')}: <b>{(activeRide.distance_meters / 1000).toFixed(1)} {t('km')}</b></span>
									{/if}
								</div>
							</div>

							<!-- Cancel Action / Post-Confirmation Restriction -->
							{#if isDriverConfirmed && activeRide.status !== 'completed' && activeRide.status !== 'cancelled'}
								<div class="p-4 rounded-2xl bg-amber-500/10 border border-amber-500/25 space-y-2.5 text-center transition-all animate-in fade-in duration-300">
									<div class="flex items-center justify-center gap-1.5 text-amber-700 dark:text-amber-400 font-black text-xs">
										<ShieldAlert class="w-4 h-4 text-amber-500" />
										<span>{isBn ? 'ক্যাপ্টেন নিশ্চিত হয়েছে' : 'Captain Confirmed — Direct Cancellation Disabled'}</span>
									</div>
									<p class="text-[11px] text-slate-600 dark:text-slate-300 leading-relaxed max-w-sm mx-auto">
										{isBn
											? 'ক্যাপ্টেন নিশ্চিত হওয়ার পর সরাসরি বাতিল করার সুবিধা বন্ধ রয়েছে। বিশেষ প্রয়োজনে আপনার ক্যাপ্টেন বা সাপোর্ট সেন্টারে যোগাযোগ করুন।'
											: 'Your captain has been confirmed. Direct passenger cancellation is disabled. Please call your captain or contact support if you need to cancel.'}
									</p>
									<div class="flex items-center justify-center gap-2 pt-1 flex-wrap">
										{#if activeRide.driver?.user?.phone}
											<a
												href="tel:{activeRide.driver.user.phone}"
												class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-[#00EB79] text-[#04110D] font-black text-xs shadow-xs hover:bg-[#00D16B] transition-colors"
											>
												<Phone class="w-3.5 h-3.5" />
												<span>{isBn ? 'ক্যাপ্টেনকে কল করুন' : 'Call Captain'}</span>
											</a>
										{/if}
										<a
											href="tel:+8801700000000"
											class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-slate-200 dark:bg-white/10 text-slate-800 dark:text-white font-bold text-xs hover:bg-slate-300 dark:hover:bg-white/20 transition-colors"
										>
											<Headphones class="w-3.5 h-3.5" />
											<span>{isBn ? 'সাপোর্ট হেল্পলাইন' : 'Contact Support'}</span>
										</a>
									</div>
								</div>
							{:else if activeRide.status === 'requested'}
								{#if !showCancelBox}
									<Button
										variant="outline"
										onclick={() => (showCancelBox = true)}
										class="w-full h-10 rounded-xl border-rose-500/30 text-rose-500 hover:bg-rose-500/10 text-xs font-bold cursor-pointer"
									>
										<XCircle class="w-4 h-4 mr-1.5" /> {isBn ? 'রাইড খোঁজা বাতিল করুন' : 'Cancel Ride Search'}
									</Button>
								{:else}
									<div class="p-3.5 rounded-2xl border border-rose-500/30 space-y-3 bg-rose-50/20 dark:bg-rose-950/20">
										<p class="text-xs font-bold text-slate-800 dark:text-white">{isBn ? 'বাতিল করার কারণ নির্বাচন করুন' : 'Select cancellation reason'}</p>
										<div class="space-y-1.5">
											{#each CANCEL_REASONS as reason}
												<label class="flex items-center gap-2 text-xs text-slate-700 dark:text-slate-300 cursor-pointer">
													<input
														type="radio"
														name="cancel-reason"
														value={reason}
														bind:group={cancelReason}
														class="text-rose-600 focus:ring-rose-500"
													/>
													<span>{reason}</span>
												</label>
											{/each}
										</div>
										<input
											bind:value={cancelReason}
											placeholder={isBn ? 'অথবা অন্য কারণ লিখুন...' : 'Or enter custom reason...'}
											class="w-full h-8 px-3 rounded-xl border border-slate-200 dark:border-white/10 text-xs bg-white dark:bg-[#04110D] text-slate-900 dark:text-white"
										/>
										<div class="flex gap-2 pt-1">
											<Button
												variant="outline"
												size="sm"
												onclick={() => (showCancelBox = false)}
												class="flex-1 rounded-xl text-xs cursor-pointer border-slate-200 dark:border-white/10 dark:text-white"
											>
												{isBn ? 'ফিরে যান' : 'Back'}
											</Button>
											<Button
												size="sm"
												onclick={cancelActiveRide}
												disabled={cancelling}
												class="flex-1 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold cursor-pointer"
											>
												{cancelling ? (isBn ? 'বাতিল হচ্ছে...' : 'Cancelling...') : (isBn ? 'বাতিল নিশ্চিত করুন' : 'Confirm Cancel')}
											</Button>
										</div>
									</div>
								{/if}
							{/if}
						</div>
