<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { CheckCircle2, Copy, KeyRound, Loader2, Phone, QrCode, ScanLine, Star, XCircle } from "lucide-svelte";
  import { CANCEL_REASONS, STATUS_STEPS, formatBDT, statusBadgeText, stepIndex } from "../_lib/ride-data";
  import type { RideTrip } from "../_lib/types";
  import { onMount } from "svelte";
  import QRCode from "qrcode";

  let qrCanvas: HTMLCanvasElement;
  let qrGenerated = $state(false);
  let showPinCode = $state(false);

  $effect(() => {
    const pin = activeRide?.metadata?.start_pin;
    const shouldShow =
      pin &&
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
									{statusBadgeText(activeRide.status)}
								</Badge>
								<span class="text-xl font-black text-emerald-600 dark:text-[#00EB79] font-mono">
									{formatBDT(activeRide.total_fare)}
								</span>
							</div>

							<!-- 4-Step Progress -->
							<div class="grid grid-cols-4 gap-1.5 pt-1">
								{#each STATUS_STEPS.slice(0, 4) as step, idx}
									{@const active = stepIndex(activeRide.status) >= idx}
									<div class="space-y-1">
										<div
											class="h-1.5 rounded-full transition-all {active
												? 'bg-[#00EB79]'
												: 'bg-slate-200 dark:bg-white/10'}"
										></div>
										<p class="text-[10px] font-bold truncate {active ? 'text-emerald-600 dark:text-[#00EB79]' : 'text-slate-400'}">
											{step.label}
										</p>
									</div>
								{/each}
							</div>

							<!-- Safety Start PIN — QR Code (PIN hidden) -->
							{#if activeRide.metadata?.start_pin && activeRide.status !== 'in_progress' && activeRide.status !== 'completed'}
								<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 dark:bg-emerald-950/20 dark:border-emerald-800/40 flex flex-col items-center gap-3 text-center">
									<div class="flex items-center gap-1.5">
										<ScanLine class="w-4 h-4 text-[#00EB79]" />
										<p class="text-[11px] font-black text-slate-700 dark:text-emerald-200 uppercase tracking-wide">
											সেফটি স্টার্ট QR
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

									<p class="text-[10px] text-slate-500 dark:text-slate-400 leading-snug max-w-[220px]">
										{t('let_the_driver_scan_the_qr_or_tap_to_reveal_the_co')}
									</p>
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
							{:else}
								<div class="p-4 rounded-2xl bg-amber-50 dark:bg-amber-950/20 border border-amber-200/80 dark:border-amber-500/30 text-xs text-amber-700 dark:text-amber-300 flex items-center gap-3">
									<Loader2 class="w-5 h-5 animate-spin shrink-0 text-amber-500" />
									<div>
										<p class="font-bold">{t('request_sent_to_nearby_online_drivers')}</p>
										<p class="text-[11px] opacity-80 mt-0.5">
											{t('once_a_driver_accepts_driver_details_and_realtime')}
										</p>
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

							<!-- Cancel Action -->
							{#if activeRide.status !== 'in_progress'}
								{#if !showCancelBox}
									<Button
										variant="outline"
										onclick={() => (showCancelBox = true)}
										class="w-full h-10 rounded-xl border-rose-500/30 text-rose-500 hover:bg-rose-500/10 text-xs font-bold cursor-pointer"
									>
										<XCircle class="w-4 h-4 mr-1.5" /> {t('cancel_ride')}
									</Button>
								{:else}
									<div class="p-3.5 rounded-2xl border border-rose-500/30 space-y-3 bg-rose-50/20 dark:bg-rose-950/20">
										<p class="text-xs font-bold text-slate-800 dark:text-white">{t('select_cancellation_reason')}</p>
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
											placeholder={t('or_enter_custom_reason')}
											class="w-full h-8 px-3 rounded-xl border border-slate-200 dark:border-white/10 text-xs bg-white dark:bg-[#04110D] text-slate-900 dark:text-white"
										/>
										<div class="flex gap-2 pt-1">
											<Button
												variant="outline"
												size="sm"
												onclick={() => (showCancelBox = false)}
												class="flex-1 rounded-xl text-xs cursor-pointer border-slate-200 dark:border-white/10 dark:text-white"
											>
												{t('back')}
											</Button>
											<Button
												size="sm"
												onclick={cancelActiveRide}
												disabled={cancelling}
												class="flex-1 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold cursor-pointer"
											>
												{cancelling ? (t('cancelling')) : t('confirm_cancel')}
											</Button>
										</div>
									</div>
								{/if}
							{/if}
						</div>
