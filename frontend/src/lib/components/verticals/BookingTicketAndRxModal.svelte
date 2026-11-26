<script lang="ts">
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import QRCode from 'qrcode';
	import { QrCode, Stethoscope, Video, Printer, ExternalLink, Pill, Calendar, CheckCircle2, Ticket } from 'lucide-svelte';

	let {
		open = $bindable(false),
		booking = null as any,
		mode = 'ticket' as 'ticket' | 'rx'
	}: {
		open?: boolean;
		booking?: any;
		mode?: 'ticket' | 'rx';
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let qrDataUrl = $state('');

	$effect(() => {
		const code = booking?.ticket_code || booking?.booking_number;
		if (open && mode === 'ticket' && code) {
			QRCode.toDataURL(
				JSON.stringify({
					ref: booking.booking_number,
					code,
					vertical: booking.vertical,
					seats: booking.seat_labels || []
				}),
				{ width: 220, margin: 1, color: { dark: '#04110D', light: '#FFFFFF' } }
			)
				.then((url) => (qrDataUrl = url))
				.catch(() => (qrDataUrl = ''));
		}
	});

	function printModal() {
		if (typeof window !== 'undefined') window.print();
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-w-lg rounded-3xl p-0 overflow-hidden bg-white dark:bg-slate-950 border border-slate-200 dark:border-white/10">
		{#if booking}
			{#if mode === 'ticket'}
				<!-- Header Pass Banner -->
				<div class="bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] text-white p-6 space-y-1">
					<div class="flex items-center justify-between">
						<Badge class="bg-[#00EB79]/20 text-[#00EB79] border-[#00EB79]/40 text-[10px] font-bold">
							<Ticket class="w-3 h-3 mr-1" />
							{booking.vertical?.toUpperCase()} E-PASS
						</Badge>
						<span class="font-mono text-xs text-white/80">#{booking.booking_number}</span>
					</div>
					<h3 class="text-lg font-black pt-1">{booking.service_title}</h3>
					<p class="text-xs text-white/80">{booking.provider_name || ''}</p>
				</div>

				<div class="p-6 space-y-5">
					<!-- QR Visual Box -->
					<div class="flex flex-col items-center justify-center rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 bg-slate-50 dark:bg-slate-900/50 p-5 space-y-3">
						{#if qrDataUrl}
							<img src={qrDataUrl} alt="Ticket QR Code" class="w-44 h-44 rounded-xl bg-white p-2 shadow-xs" />
						{:else}
							<div class="w-44 h-44 rounded-xl bg-white flex items-center justify-center">
								<QrCode class="w-16 h-16 text-slate-400" />
							</div>
						{/if}
						<div class="text-center">
							<p class="text-[11px] uppercase tracking-wider text-slate-500 font-bold">
								{isBn ? 'ভেরিফিকেশন টিকেট কোড' : 'Verification Ticket Code'}
							</p>
							<p class="font-mono text-base font-black tracking-widest text-slate-900 dark:text-white mt-0.5">
								{booking.ticket_code || booking.booking_number}
							</p>
						</div>
					</div>

					<!-- Details Grid -->
					<div class="grid grid-cols-2 gap-3 text-xs">
						{#if booking.seat_labels?.length > 0}
							<div class="rounded-xl bg-slate-50 dark:bg-slate-900 p-3">
								<p class="text-slate-500 text-[11px]">{isBn ? 'নির্বাচিত সিট' : 'Assigned Seats'}</p>
								<p class="font-black text-slate-900 dark:text-white mt-0.5">{booking.seat_labels.join(', ')}</p>
							</div>
						{:else}
							<div class="rounded-xl bg-slate-50 dark:bg-slate-900 p-3">
								<p class="text-slate-500 text-[11px]">{isBn ? 'পরিমাণ / পাস' : 'Passes / Qty'}</p>
								<p class="font-black text-slate-900 dark:text-white mt-0.5">{booking.quantity || 1}</p>
							</div>
						{/if}

						<div class="rounded-xl bg-slate-50 dark:bg-slate-900 p-3">
							<p class="text-slate-500 text-[11px]">{isBn ? 'পরিশোধিত মূল্য' : 'Amount'}</p>
							<p class="font-black text-emerald-600 dark:text-[#00EB79] mt-0.5">
								৳{((booking.amount_paisa || 0) / 100).toLocaleString()} ({booking.payment_status})
							</p>
						</div>

						{#if booking.scheduled_at}
							<div class="col-span-2 rounded-xl bg-slate-50 dark:bg-slate-900 p-3 flex items-center justify-between">
								<div>
									<p class="text-slate-500 text-[11px]">{isBn ? 'তারিখ ও সময়' : 'Schedule'}</p>
									<p class="font-bold text-slate-900 dark:text-white mt-0.5">
										{new Date(booking.scheduled_at).toLocaleString(isBn ? 'bn-BD' : 'en-US')}
									</p>
								</div>
								<Calendar class="w-4 h-4 text-slate-400" />
							</div>
						{/if}
					</div>

					<div class="flex items-center justify-end gap-2 pt-2">
						<Button variant="outline" size="sm" onclick={printModal} class="rounded-xl text-xs font-bold cursor-pointer">
							<Printer class="w-3.5 h-3.5 mr-1.5" />
							{isBn ? 'প্রিন্ট / সেভ' : 'Print Pass'}
						</Button>
						<Button size="sm" onclick={() => (open = false)} class="rounded-xl bg-[#00EB79] hover:bg-[#00d46d] text-[#04110D] text-xs font-bold cursor-pointer">
							{isBn ? 'বন্ধ করুন' : 'Close'}
						</Button>
					</div>
				</div>
			{:else}
				<!-- Telehealth Consultation & Digital E-Prescription Modal -->
				<div class="bg-gradient-to-r from-[#072C1E] via-[#0A452E] to-[#052116] text-white p-6 space-y-1">
					<div class="flex items-center justify-between">
						<Badge class="bg-[#00EB79]/20 text-[#00EB79] border-[#00EB79]/40 text-[10px] font-bold">
							<Stethoscope class="w-3 h-3 mr-1" />
							TELEHEALTH E-PRESCRIPTION
						</Badge>
						<span class="font-mono text-xs text-white/80">#{booking.booking_number}</span>
					</div>
					<h3 class="text-lg font-black pt-1">{booking.service_title}</h3>
					<p class="text-xs text-white/80">{booking.provider_name || ''} • {booking.consult_mode?.toUpperCase() || 'VIDEO'}</p>
				</div>

				<div class="p-6 space-y-4 text-xs">
					{#if booking.meeting_url && booking.status !== 'cancelled'}
						<div class="rounded-2xl border border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-950/30 p-4 flex flex-wrap items-center justify-between gap-3">
							<div>
								<p class="font-bold text-emerald-900 dark:text-emerald-200 flex items-center gap-1.5">
									<Video class="w-4 h-4 text-emerald-600 dark:text-[#00EB79]" />
									{isBn ? 'ভিডিও কনসালটেশন রুম প্রস্তুত' : 'Live Video Consultation Room'}
								</p>
								<p class="text-[11px] text-emerald-700/80 dark:text-emerald-300/80 mt-0.5">
									{isBn ? 'সরাসরি ডাক্তারের সাথে কথা বলতে জয়েন করুন' : 'Join encrypted consultation call directly in browser'}
								</p>
							</div>
							<a
								href={booking.meeting_url}
								target="_blank"
								rel="noopener noreferrer"
								class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs shadow-xs"
							>
								<ExternalLink class="w-3.5 h-3.5" />
								{isBn ? 'কলে জয়েন করুন' : 'Join Call'}
							</a>
						</div>
					{/if}

					<div class="space-y-3">
						<div>
							<p class="font-bold text-slate-500 uppercase tracking-wider text-[10px]">
								{isBn ? 'রোগ নির্ণয় (Diagnosis)' : 'Diagnosis'}
							</p>
							<p class="mt-1 p-3 rounded-xl bg-slate-50 dark:bg-slate-900 text-slate-800 dark:text-slate-200 font-medium">
								{booking.diagnosis || (isBn ? 'ডাক্তার কনসালটেশন শেষে এখানে ডায়াগনোসিস ও প্রেসক্রিপশন আপলোড করবেন।' : 'Doctor will publish diagnosis & medicines here after consultation.')}
							</p>
						</div>

						{#if Array.isArray(booking.prescription) && booking.prescription.length > 0}
							<div>
								<p class="font-bold text-slate-500 uppercase tracking-wider text-[10px] mb-1.5 flex items-center gap-1">
									<Pill class="w-3.5 h-3.5 text-[#00EB79]" />
									{isBn ? 'ওষুধের তালিকা (Rx)' : 'Prescribed Medicines (Rx)'}
								</p>
								<div class="divide-y divide-slate-100 dark:divide-white/10 rounded-xl border border-slate-200 dark:border-white/10 overflow-hidden">
									{#each booking.prescription as med, idx}
										<div class="p-3 bg-white dark:bg-slate-900 flex items-start justify-between gap-2">
											<div>
												<p class="font-bold text-slate-900 dark:text-white">{idx + 1}. {med.medicine || med.name}</p>
												{#if med.note}
													<p class="text-[11px] text-slate-500 mt-0.5">{med.note}</p>
												{/if}
											</div>
											<div class="text-right shrink-0">
												<Badge class="bg-emerald-50 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-300 border-emerald-200 text-[10px]">
													{med.dosage || '1+0+1'}
												</Badge>
												{#if med.duration}
													<p class="text-[10px] text-slate-400 mt-0.5">{med.duration}</p>
												{/if}
											</div>
										</div>
									{/each}
								</div>
							</div>
						{/if}

						{#if booking.prescription_notes}
							<div class="rounded-xl bg-amber-50/70 dark:bg-amber-950/30 border border-amber-200/70 dark:border-amber-500/30 p-3">
								<p class="font-bold text-amber-800 dark:text-amber-200 text-[11px] flex items-center gap-1">
									<CheckCircle2 class="w-3.5 h-3.5" />
									{isBn ? 'ডাক্তারের পরামর্শ' : 'Medical Advice'}
								</p>
								<p class="text-slate-700 dark:text-slate-200 mt-1">{booking.prescription_notes}</p>
							</div>
						{/if}
					</div>

					<div class="flex items-center justify-end gap-2 pt-2">
						<Button variant="outline" size="sm" onclick={printModal} class="rounded-xl text-xs font-bold cursor-pointer">
							<Printer class="w-3.5 h-3.5 mr-1.5" />
							{isBn ? 'প্রিন্ট Rx' : 'Print Rx'}
						</Button>
						<Button size="sm" onclick={() => (open = false)} class="rounded-xl bg-[#00EB79] hover:bg-[#00d46d] text-[#04110D] text-xs font-bold cursor-pointer">
							{isBn ? 'বন্ধ করুন' : 'Close'}
						</Button>
					</div>
				</div>
			{/if}
		{/if}
	</Dialog.Content>
</Dialog.Root>
