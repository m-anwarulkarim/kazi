<script lang="ts">
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Plus, Trash2, Stethoscope, Loader2, CheckCircle2 } from 'lucide-svelte';

	interface MedRow {
		medicine: string;
		dosage: string;
		duration: string;
		note: string;
	}

	let {
		open = $bindable(false),
		booking = null as any,
		saving = false,
		onSave
	}: {
		open?: boolean;
		booking?: any;
		saving?: boolean;
		onSave: (bookingId: string, payload: Record<string, any>) => Promise<void> | void;
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let diagnosis = $state('');
	let prescriptionNotes = $state('');
	let meetingUrl = $state('');
	let markCompleted = $state(true);
	let meds = $state<MedRow[]>([{ medicine: '', dosage: '1+0+1', duration: '7 Days', note: 'ভরা পেটে' }]);

	$effect(() => {
		if (open && booking) {
			diagnosis = booking.diagnosis || '';
			prescriptionNotes = booking.prescription_notes || '';
			meetingUrl = booking.meeting_url || '';
			markCompleted = true;
			if (Array.isArray(booking.prescription) && booking.prescription.length > 0) {
				meds = booking.prescription.map((m: any) => ({
					medicine: m.medicine || m.name || '',
					dosage: m.dosage || '1+0+1',
					duration: m.duration || '7 Days',
					note: m.note || ''
				}));
			} else {
				meds = [{ medicine: '', dosage: '1+0+1', duration: '7 Days', note: 'ভরা পেটে' }];
			}
		}
	});

	function addRow() {
		meds = [...meds, { medicine: '', dosage: '1+0+1', duration: '5 Days', note: '' }];
	}

	function removeRow(idx: number) {
		meds = meds.filter((_, i) => i !== idx);
	}

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!booking) return;
		const cleanMeds = meds.filter((m) => m.medicine.trim());
		onSave(booking.id, {
			diagnosis: diagnosis.trim(),
			prescription: cleanMeds,
			prescription_notes: prescriptionNotes.trim(),
			meeting_url: meetingUrl.trim(),
			mark_completed: markCompleted
		});
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-w-2xl max-h-[90vh] overflow-y-auto rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		{#if booking}
			<Dialog.Header>
				<div class="flex items-center justify-between gap-2">
					<Dialog.Title class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
						<Stethoscope class="w-5 h-5 text-emerald-600 dark:text-emerald-400" />
						{isBn ? 'টেলিহেলথ ই-প্রেসক্রিপশন ও পরামর্শ' : 'Telehealth E-Prescription & Notes'}
					</Dialog.Title>
					<Badge class="bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 font-mono text-[10px]">
						#{booking.booking_number}
					</Badge>
				</div>
				<Dialog.Description class="text-xs text-slate-500 dark:text-slate-400">
					{booking.customer_name} • {booking.service_title}
				</Dialog.Description>
			</Dialog.Header>

			<form onsubmit={handleSubmit} class="space-y-4 pt-3 text-xs">
				<div>
					<label for="rx-diag" class="font-bold block mb-1 text-slate-700 dark:text-slate-300">
						{isBn ? 'রোগ নির্ণয় (Diagnosis) *' : 'Diagnosis *'}
					</label>
					<input
						id="rx-diag"
						required
						bind:value={diagnosis}
						placeholder={isBn ? 'যেমন: Viral Fever / Acute Pharyngitis' : 'e.g. Viral Fever'}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none"
					/>
				</div>

				<div>
					<label for="rx-url" class="font-bold block mb-1 text-slate-700 dark:text-slate-300">
						{isBn ? 'ভিডিও কল লিংক (Jitsi/WebRTC)' : 'Video Meeting URL'}
					</label>
					<input
						id="rx-url"
						bind:value={meetingUrl}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 font-mono text-xs focus:border-[#5B4DFF] focus:outline-none"
					/>
				</div>

				<div class="space-y-2">
					<div class="flex items-center justify-between">
						<p class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'ওষুধের তালিকা (Rx)' : 'Medicines (Rx)'}</p>
						<Button type="button" variant="outline" size="sm" onclick={addRow} class="h-8 rounded-lg text-[11px] font-bold cursor-pointer border-slate-200 dark:border-slate-700">
							<Plus class="w-3.5 h-3.5 mr-1" />
							{isBn ? 'ওষুধ যোগ করুন' : 'Add Medicine'}
						</Button>
					</div>

					<div class="space-y-2">
						{#each meds as med, idx}
							<div class="grid grid-cols-12 gap-2 items-center p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/80">
								<input
									bind:value={med.medicine}
									placeholder={isBn ? 'ওষুধের নাম ও শক্তি' : 'Medicine & strength'}
									class="col-span-12 sm:col-span-4 h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-xs"
								/>
								<input
									bind:value={med.dosage}
									placeholder="1+0+1"
									class="col-span-4 sm:col-span-2 h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-xs font-mono"
								/>
								<input
									bind:value={med.duration}
									placeholder="7 Days"
									class="col-span-4 sm:col-span-2 h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-xs"
								/>
								<input
									bind:value={med.note}
									placeholder={isBn ? 'খাবারের পর/আগে' : 'Instruction'}
									class="col-span-3 sm:col-span-3 h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-xs"
								/>
								<button
									type="button"
									onclick={() => removeRow(idx)}
									class="col-span-1 h-9 flex items-center justify-center text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-950/40 rounded-lg cursor-pointer"
									aria-label="Remove medicine"
								>
									<Trash2 class="w-3.5 h-3.5" />
								</button>
							</div>
						{/each}
					</div>
				</div>

				<div>
					<label for="rx-notes" class="font-bold block mb-1 text-slate-700 dark:text-slate-300">
						{isBn ? 'ডাক্তারের পরামর্শ ও ফলো-আপ' : 'Medical Advice & Follow-up'}
					</label>
					<textarea
						id="rx-notes"
						rows="2"
						bind:value={prescriptionNotes}
						placeholder={isBn ? 'পর্যাপ্ত পানি পান ও বিশ্রামের পরামর্শ...' : 'Drink fluids, rest...'}
						class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 text-slate-900 dark:text-slate-100 text-xs focus:border-[#5B4DFF] focus:outline-none"
					></textarea>
				</div>

				<label class="flex items-center gap-2 font-bold text-slate-700 dark:text-slate-300 cursor-pointer">
					<input type="checkbox" bind:checked={markCompleted} class="rounded accent-emerald-600" />
					{isBn ? 'প্রেসক্রিপশন সেভ করার পর সেশনটি "Completed" হিসেবে চিহ্নিত করুন' : 'Mark consultation as Completed after saving'}
				</label>

				<div class="flex justify-end gap-2 pt-3 border-t border-slate-100 dark:border-slate-800">
					<Button type="button" variant="outline" size="sm" onclick={() => (open = false)} class="rounded-xl text-xs font-bold cursor-pointer border-slate-200 dark:border-slate-700">
						{isBn ? 'বাতিল' : 'Cancel'}
					</Button>
					<Button type="submit" disabled={saving} class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer">
						{#if saving}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1.5" />{:else}<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />{/if}
						{isBn ? 'প্রেসক্রিপশন সেভ করুন' : 'Save E-Prescription'}
					</Button>
				</div>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
