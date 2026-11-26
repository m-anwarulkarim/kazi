<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShieldCheck,
		FileCheck2,
		Upload,
		Camera,
		Clock,
		XCircle,
		CheckCircle2,
		Eye,
		RefreshCw
	} from 'lucide-svelte';

	interface KycSubmission {
		id: string;
		document_type: string;
		document_number: string;
		document_url: string;
		selfie_url?: string | null;
		status: 'pending' | 'verified' | 'rejected';
		rejection_reason?: string | null;
		verified_at?: string | null;
		created_at: string;
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let submissions = $state<KycSubmission[]>([]);

	let docType = $state<'nid' | 'passport' | 'driving_license' | 'trade_license' | 'tin'>('nid');
	let docNumber = $state('');
	let docUrl = $state('');
	let selfieUrl = $state('');
	let uploadingDoc = $state(false);
	let uploadingSelfie = $state(false);
	let submitting = $state(false);

	let previewItem = $state<{ title: string; url: string } | null>(null);

	let hasVerified = $derived(submissions.some((s) => s.status === 'verified'));
	let hasPending = $derived(submissions.some((s) => s.status === 'pending'));

	export async function loadKyc() {
		loading = true;
		try {
			const res = await api.get<KycSubmission[]>('/kyc/status');
			if (res.success) {
				submissions = res.data || [];
			}
		} catch {
			toast.error(isBn ? 'KYC স্ট্যাটাস লোড ব্যর্থ' : 'Failed to load KYC status');
		} finally {
			loading = false;
		}
	}

	async function uploadFile(file: File, target: 'doc' | 'selfie') {
		if (!file) return;
		if (target === 'doc') uploadingDoc = true;
		else uploadingSelfie = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=kyb', fd);
			if (res.success && res.data?.url) {
				if (target === 'doc') docUrl = res.data.url;
				else selfieUrl = res.data.url;
				toast.success(isBn ? 'ফাইল আপলোড সম্পন্ন' : 'Image uploaded');
			} else {
				toast.error(res.error || (isBn ? 'আপলোড ব্যর্থ' : 'Upload failed'));
			}
		} catch {
			toast.error(isBn ? 'আপলোড করতে সমস্যা হয়েছে' : 'Upload error');
		} finally {
			if (target === 'doc') uploadingDoc = false;
			else uploadingSelfie = false;
		}
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!docNumber.trim() || !docUrl.trim()) {
			toast.error(isBn ? 'ডকুমেন্ট নম্বর ও ছবি আবশ্যক' : 'Document number and photo are required');
			return;
		}
		submitting = true;
		try {
			const res = await api.post('/kyc/submit', {
				document_type: docType,
				document_number: docNumber.trim(),
				document_url: docUrl.trim(),
				selfie_url: selfieUrl.trim()
			});
			if (res.success) {
				toast.success(isBn ? 'KYC ডকুমেন্ট রিভিউয়ের জন্য জমা দেওয়া হয়েছে!' : 'KYC submitted for verification!');
				docNumber = '';
				docUrl = '';
				selfieUrl = '';
				await loadKyc();
			} else {
				toast.error(res.error || (isBn ? 'KYC জমা দেওয়া যায়নি' : 'Failed to submit KYC'));
			}
		} finally {
			submitting = false;
		}
	}

	function docLabel(dt: string) {
		switch (dt) {
			case 'nid':
				return isBn ? 'জাতীয় পরিচয়পত্র (NID)' : 'National ID (NID)';
			case 'passport':
				return isBn ? 'পাসপোর্ট (Passport)' : 'Passport';
			case 'driving_license':
				return isBn ? 'ড্রাইভিং লাইসেন্স' : 'Driving License';
			case 'trade_license':
				return isBn ? 'ট্রেড লাইসেন্স' : 'Trade License';
			case 'tin':
				return 'TIN Certificate';
			default:
				return dt;
		}
	}

	onMount(loadKyc);
</script>

<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
	<!-- Submit KYC Form -->
	<Card class="lg:col-span-7 rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
		<CardHeader class="border-b border-slate-100 dark:border-slate-800 pb-4">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div>
					<CardTitle class="text-base sm:text-lg font-extrabold flex items-center gap-2 text-slate-900 dark:text-white">
						<ShieldCheck class="w-5 h-5 text-[#00EB79]" />
						{isBn ? 'কেওয়াইসি ভেরিফিকেশন ভল্ট (KYC Vault)' : 'KYC Identity Verification Vault'}
					</CardTitle>
					<p class="text-xs text-slate-500 mt-1">
						{isBn
							? 'বড় লেনদেন, PayLater BNPL ও পার্টনার পে-আউট আনলক করতে পরিচয়পত্র ভেরিফাই করুন'
							: 'Verify your identity to unlock higher wallet limits, PayLater BNPL, and instant payouts'}
					</p>
				</div>
				{#if hasVerified}
					<Badge class="bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300 font-bold gap-1">
						<CheckCircle2 class="w-3.5 h-3.5" />
						{isBn ? 'ভেরিফায়েড' : 'KYC Verified'}
					</Badge>
				{:else if hasPending}
					<Badge class="bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-300 font-bold gap-1">
						<Clock class="w-3.5 h-3.5" />
						{isBn ? 'রিভিউ চলমান' : 'Under Review'}
					</Badge>
				{/if}
			</div>
		</CardHeader>

		<CardContent class="p-5 sm:p-6">
			<form onsubmit={handleSubmit} class="space-y-4">
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div class="space-y-1.5">
						<Label for="kyc-type" class="text-xs font-bold">{isBn ? 'ডকুমেন্টের ধরন' : 'Document Type'}</Label>
						<select id="kyc-type" bind:value={docType} class="w-full h-10 rounded-xl border border-input bg-background px-3 text-xs sm:text-sm font-medium">
							<option value="nid">{isBn ? 'জাতীয় পরিচয়পত্র (NID)' : 'National ID (NID)'}</option>
							<option value="passport">{isBn ? 'পাসপোর্ট (Passport)' : 'Passport'}</option>
							<option value="driving_license">{isBn ? 'ড্রাইভিং লাইসেন্স' : 'Driving License'}</option>
							<option value="trade_license">{isBn ? 'ট্রেড লাইসেন্স (Merchant)' : 'Trade License'}</option>
							<option value="tin">TIN Certificate</option>
						</select>
					</div>
					<div class="space-y-1.5">
						<Label for="kyc-num" class="text-xs font-bold">{isBn ? 'ডকুমেন্ট নম্বর' : 'Document Number'}</Label>
						<Input
							id="kyc-num"
							bind:value={docNumber}
							required
							placeholder={isBn ? 'যেমন: 1998261045123' : 'e.g. 1998261045123'}
							class="h-10 rounded-xl"
						/>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<!-- Document Upload -->
					<div class="rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 p-4 space-y-2.5 bg-slate-50/50 dark:bg-slate-900/40">
						<Label class="text-xs font-bold flex items-center gap-1.5">
							<Upload class="w-3.5 h-3.5 text-[#00EB79]" />
							{isBn ? 'ডকুমেন্টের ছবি (আবশ্যক)' : 'Document Front Photo *'}
						</Label>
						{#if docUrl}
							<div class="relative rounded-xl overflow-hidden border border-slate-200 dark:border-slate-700 aspect-[16/10] bg-slate-100">
								<img src={mediaUrl(docUrl)} alt="KYC document" class="w-full h-full object-cover" />
							</div>
						{/if}
						<label class="inline-flex items-center justify-center w-full h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold cursor-pointer hover:bg-slate-50">
							<input
								type="file"
								accept="image/*"
								class="sr-only"
								onchange={(e) => {
									const f = (e.currentTarget as HTMLInputElement).files?.[0];
									if (f) uploadFile(f, 'doc');
								}}
							/>
							{#if uploadingDoc}
								<RefreshCw class="w-3.5 h-3.5 animate-spin mr-1.5" />
								{isBn ? 'আপলোড হচ্ছে...' : 'Uploading...'}
							{:else}
								{docUrl ? (isBn ? 'ছবি পরিবর্তন করুন' : 'Replace Photo') : (isBn ? 'ছবি আপলোড করুন' : 'Upload Document')}
							{/if}
						</label>
					</div>

					<!-- Optional Selfie Upload -->
					<div class="rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 p-4 space-y-2.5 bg-slate-50/50 dark:bg-slate-900/40">
						<Label class="text-xs font-bold flex items-center gap-1.5">
							<Camera class="w-3.5 h-3.5 text-indigo-500" />
							{isBn ? 'লাইভ সেলফি (ঐচ্ছিক)' : 'Selfie Verification (Optional)'}
						</Label>
						{#if selfieUrl}
							<div class="relative rounded-xl overflow-hidden border border-slate-200 dark:border-slate-700 aspect-[16/10] bg-slate-100">
								<img src={mediaUrl(selfieUrl)} alt="Selfie verification" class="w-full h-full object-cover" />
							</div>
						{/if}
						<label class="inline-flex items-center justify-center w-full h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold cursor-pointer hover:bg-slate-50">
							<input
								type="file"
								accept="image/*"
								capture="user"
								class="sr-only"
								onchange={(e) => {
									const f = (e.currentTarget as HTMLInputElement).files?.[0];
									if (f) uploadFile(f, 'selfie');
								}}
							/>
							{#if uploadingSelfie}
								<RefreshCw class="w-3.5 h-3.5 animate-spin mr-1.5" />
								{isBn ? 'আপলোড হচ্ছে...' : 'Uploading...'}
							{:else}
								{selfieUrl ? (isBn ? 'সেলফি বদলান' : 'Replace Selfie') : (isBn ? 'সেলফি তুলুন / দিন' : 'Upload Selfie')}
							{/if}
						</label>
					</div>
				</div>

				<Button
					type="submit"
					disabled={submitting || uploadingDoc || uploadingSelfie || !docUrl}
					class="w-full sm:w-auto rounded-xl h-10 px-6 bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-bold text-xs gap-1.5 cursor-pointer"
				>
					<FileCheck2 class="w-4 h-4" />
					{submitting ? (isBn ? 'জমা দেওয়া হচ্ছে...' : 'Submitting...') : (isBn ? 'ভেরিফিকেশনের জন্য জমা দিন' : 'Submit for KYC Review')}
				</Button>
			</form>
		</CardContent>
	</Card>

	<!-- Submission History -->
	<Card class="lg:col-span-5 rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
		<CardHeader class="border-b border-slate-100 dark:border-slate-800 pb-4">
			<CardTitle class="text-base font-extrabold text-slate-900 dark:text-white">
				{isBn ? 'জমাকৃত ডকুমেন্টসমূহ' : 'Submission History'}
			</CardTitle>
		</CardHeader>
		<CardContent class="p-5 space-y-3">
			{#if loading}
				<div class="space-y-2.5">
					{#each [1, 2] as _}
						<div class="h-20 rounded-2xl bg-slate-100 dark:bg-slate-800 animate-pulse"></div>
					{/each}
				</div>
			{:else if submissions.length === 0}
				<div class="rounded-2xl border border-dashed border-slate-200 dark:border-slate-700 p-6 text-center space-y-2">
					<FileCheck2 class="w-8 h-8 text-slate-400 mx-auto" />
					<p class="text-xs font-semibold text-slate-700 dark:text-slate-300">
						{isBn ? 'এখনো কোনো KYC ডকুমেন্ট জমা দেননি' : 'No KYC submissions yet'}
					</p>
				</div>
			{:else}
				<div class="space-y-3 max-h-[420px] overflow-y-auto pr-1">
					{#each submissions as sub (sub.id)}
						<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-3.5 space-y-2.5 bg-slate-50/70 dark:bg-slate-900/50">
							<div class="flex items-start justify-between gap-2">
								<div>
									<p class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white">{docLabel(sub.document_type)}</p>
									<p class="text-[11px] font-mono text-slate-500">#{sub.document_number}</p>
								</div>
								{#if sub.status === 'verified'}
									<Badge class="bg-emerald-100 text-emerald-700 text-[10px] gap-1">
										<CheckCircle2 class="w-3 h-3" /> {isBn ? 'ভেরিফায়েড' : 'Verified'}
									</Badge>
								{:else if sub.status === 'rejected'}
									<Badge class="bg-rose-100 text-rose-700 text-[10px] gap-1">
										<XCircle class="w-3 h-3" /> {isBn ? 'বাতিল' : 'Rejected'}
									</Badge>
								{:else}
									<Badge class="bg-amber-100 text-amber-800 text-[10px] gap-1">
										<Clock class="w-3 h-3" /> {isBn ? 'রিভিউতে' : 'Pending'}
									</Badge>
								{/if}
							</div>

							{#if sub.status === 'rejected' && sub.rejection_reason}
								<p class="text-[11px] text-rose-600 dark:text-rose-400 bg-rose-50 dark:bg-rose-950/30 rounded-xl p-2">
									{isBn ? 'কারণ:' : 'Reason:'} {sub.rejection_reason}
								</p>
							{/if}

							<div class="flex items-center gap-2">
								{#if sub.document_url}
									<Button
										variant="outline"
										size="sm"
										onclick={() => (previewItem = { title: docLabel(sub.document_type), url: mediaUrl(sub.document_url) })}
										class="h-7 px-2.5 rounded-lg text-[11px] gap-1 cursor-pointer"
									>
										<Eye class="w-3 h-3" />
										{isBn ? 'ডকুমেন্ট দেখুন' : 'View Doc'}
									</Button>
								{/if}
								{#if sub.selfie_url}
									<Button
										variant="outline"
										size="sm"
										onclick={() => (previewItem = { title: isBn ? 'সেলফি' : 'Selfie', url: mediaUrl(sub.selfie_url || '') })}
										class="h-7 px-2.5 rounded-lg text-[11px] gap-1 cursor-pointer"
									>
										<Camera class="w-3 h-3" />
										{isBn ? 'সেলফি' : 'Selfie'}
									</Button>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>
</div>

<!-- Preview Zoom Dialog -->
<Dialog.Root open={!!previewItem} onOpenChange={(o) => !o && (previewItem = null)}>
	<Dialog.Content class="max-w-lg rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{previewItem?.title}</Dialog.Title>
		</Dialog.Header>
		{#if previewItem}
			<img src={previewItem.url} alt={previewItem.title} class="w-full max-h-[70vh] object-contain rounded-2xl border" />
		{/if}
	</Dialog.Content>
</Dialog.Root>
