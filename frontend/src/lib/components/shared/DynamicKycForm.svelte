<script lang="ts">
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		FileText,
		Upload,
		CheckCircle2,
		AlertCircle,
		Clock,
		ExternalLink,
		Loader2,
		ShieldCheck,
		Calendar
	} from 'lucide-svelte';

	export interface KycTemplateItem {
		id: string;
		code: string;
		name: string;
		description?: string;
		country_id?: string | null;
		country_code?: string;
		vertical: string;
		is_required: boolean;
		requires_file: boolean;
		requires_number: boolean;
		number_label?: string;
		requires_issue_date: boolean;
		requires_expiry_date: boolean;
		accepted_mime_types?: string[];
		sort_order: number;
	}

	export interface KycDocRecord {
		template_id?: string | null;
		doc_code: string;
		file_url: string;
		document_number: string;
		issued_at: string;
		expires_at: string;
		status?: string;
		rejection_reason?: string;
	}

	interface Props {
		countryId?: string | null;
		countryCode?: string;
		verticals?: string[];
		documents?: Record<string, KycDocRecord>;
		readOnly?: boolean;
		showSaveButton?: boolean;
		saving?: boolean;
		onUploadDoc?: (doc: KycDocRecord, tmpl: KycTemplateItem) => Promise<void> | void;
		onSaveAll?: (docs: KycDocRecord[]) => Promise<void> | void;
		onTemplatesLoaded?: (templates: KycTemplateItem[]) => void;
	}

	let {
		countryId = null,
		countryCode = '',
		verticals = [],
		documents = $bindable<Record<string, KycDocRecord>>({}),
		readOnly = false,
		showSaveButton = false,
		saving = false,
		onUploadDoc,
		onSaveAll,
		onTemplatesLoaded
	}: Props = $props();

	let templates = $state<KycTemplateItem[]>([]);
	let loading = $state(false);
	let uploadingCode = $state<string | null>(null);

	function ensureDoc(tmpl: KycTemplateItem): KycDocRecord {
		const cur = documents[tmpl.code];
		if (cur) return cur;
		return {
			template_id: tmpl.id,
			doc_code: tmpl.code,
			file_url: '',
			document_number: '',
			issued_at: '',
			expires_at: '',
			status: 'pending'
		};
	}

	function patchDoc(tmpl: KycTemplateItem, patch: Partial<KycDocRecord>) {
		const prev = ensureDoc(tmpl);
		documents = {
			...documents,
			[tmpl.code]: { ...prev, template_id: tmpl.id, doc_code: tmpl.code, ...patch }
		};
	}

	const scopeKey = $derived(
		`${countryId || ''}|${(countryCode || '').toUpperCase()}|${verticals.map((v) => v.toLowerCase().trim()).filter(Boolean).sort().join(',')}`
	);

	$effect(() => {
		const key = scopeKey;
		if (!key) return;
		let cancelled = false;
		(async () => {
			loading = true;
			try {
				const params = new URLSearchParams();
				if (countryId) params.set('country_id', countryId);
				if (countryCode) params.set('country_code', countryCode.toUpperCase());
				const vList = verticals.map((v) => v.trim()).filter(Boolean);
				if (vList.length > 0) params.set('vertical', vList.join(','));

				const res = await api.get<KycTemplateItem[]>(`/kyc-templates?${params.toString()}`);
				if (cancelled) return;
				if (res.success && Array.isArray(res.data)) {
					templates = res.data;
					onTemplatesLoaded?.(res.data);
				}
			} catch {
				if (!cancelled) templates = [];
			} finally {
				if (!cancelled) loading = false;
			}
		})();
		return () => {
			cancelled = true;
		};
	});

	async function handleFileSelect(tmpl: KycTemplateItem, e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingCode = tmpl.code;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const upRes = await api.upload<{ url?: string; file_url?: string }>('/upload?folder=kyc', fd);
			const uploadedUrl = upRes.data?.url || upRes.data?.file_url || '';
			if (!upRes.success || !uploadedUrl) {
				toast.error(upRes.error || 'Document upload failed');
				return;
			}
			const nextDoc: KycDocRecord = {
				...ensureDoc(tmpl),
				template_id: tmpl.id,
				doc_code: tmpl.code,
				file_url: uploadedUrl,
				status: 'pending'
			};
			documents = { ...documents, [tmpl.code]: nextDoc };
			if (onUploadDoc) {
				await onUploadDoc(nextDoc, tmpl);
			}
			toast.success(`${tmpl.name} uploaded`);
		} catch (err: any) {
			toast.error(err?.message || 'Document upload failed');
		} finally {
			uploadingCode = null;
			input.value = '';
		}
	}

	function statusBadge(doc: KycDocRecord, tmpl: KycTemplateItem) {
		const hasContent = Boolean(doc.file_url || doc.document_number);
		if (doc.status === 'approved') {
			return { label: 'Approved', cls: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30', icon: CheckCircle2 };
		}
		if (doc.status === 'rejected') {
			return { label: 'Rejected', cls: 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30', icon: AlertCircle };
		}
		if (hasContent) {
			return { label: 'Uploaded', cls: 'bg-sky-50 text-sky-700 border-sky-200 dark:bg-sky-500/15 dark:text-sky-300 dark:border-sky-500/30', icon: Clock };
		}
		return tmpl.is_required
			? { label: 'Required', cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30', icon: AlertCircle }
			: { label: 'Optional', cls: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:border-slate-700', icon: FileText };
	}

	function handleSaveAll() {
		if (!onSaveAll) return;
		const list = templates
			.map((t) => ensureDoc(t))
			.filter((d) => d.file_url.trim() !== '' || d.document_number.trim() !== '');
		void onSaveAll(list);
	}
</script>

<div class="space-y-3">
	{#if loading}
		<div class="flex items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/60 p-4 text-xs text-slate-500 dark:text-slate-400">
			<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
			<span>Loading country &amp; vertical compliance documents...</span>
		</div>
	{:else if templates.length === 0}
		<div class="rounded-xl border border-dashed border-slate-200 dark:border-slate-800 p-4 text-xs text-slate-500 dark:text-slate-400 flex items-center gap-2">
			<ShieldCheck class="w-4 h-4 text-emerald-500 shrink-0" />
			<span>No extra compliance documents configured for this country &amp; vertical.</span>
		</div>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
			{#each templates as tmpl (tmpl.id)}
				{@const doc = ensureDoc(tmpl)}
				{@const badge = statusBadge(doc, tmpl)}
				{@const StatusIcon = badge.icon}
				<div class="rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900/80 p-3.5 space-y-3">
					<div class="flex items-start justify-between gap-2">
						<div class="min-w-0">
							<div class="flex items-center gap-1.5 flex-wrap">
								<h4 class="text-xs font-bold text-slate-900 dark:text-white">{tmpl.name}</h4>
								{#if tmpl.is_required}
									<span class="text-[10px] font-bold text-rose-500">*</span>
								{/if}
							</div>
							{#if tmpl.description}
								<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 leading-snug">
									{tmpl.description}
								</p>
							{/if}
						</div>
						<Badge class="shrink-0 text-[10px] border inline-flex items-center gap-1 {badge.cls}">
							<StatusIcon class="w-3 h-3" />
							{badge.label}
						</Badge>
					</div>

					{#if doc.status === 'rejected' && doc.rejection_reason}
						<div class="rounded-lg bg-rose-50 dark:bg-rose-950/40 border border-rose-200 dark:border-rose-500/30 px-2.5 py-1.5 text-[11px] text-rose-700 dark:text-rose-300">
							{doc.rejection_reason}
						</div>
					{/if}

					{#if tmpl.requires_number}
						<div class="space-y-1">
							<label for={`kyc-num-${tmpl.code}`} class="block text-[11px] font-semibold text-slate-600 dark:text-slate-300">
								{tmpl.number_label || 'License / Registration Number'}
							</label>
							<input
								id={`kyc-num-${tmpl.code}`}
								type="text"
								disabled={readOnly}
								value={doc.document_number}
								oninput={(e) => patchDoc(tmpl, { document_number: (e.currentTarget as HTMLInputElement).value })}
								placeholder={`Enter ${tmpl.number_label || 'document number'}`}
								class="w-full h-9 px-3 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] disabled:opacity-60"
							/>
						</div>
					{/if}

					{#if tmpl.requires_issue_date || tmpl.requires_expiry_date}
						<div class="grid grid-cols-2 gap-2">
							{#if tmpl.requires_issue_date}
								<div class="space-y-1">
									<label for={`kyc-iss-${tmpl.code}`} class="flex items-center gap-1 text-[11px] font-semibold text-slate-600 dark:text-slate-300">
										<Calendar class="w-3 h-3 text-slate-400" />
										Issue Date
									</label>
									<input
										id={`kyc-iss-${tmpl.code}`}
										type="date"
										disabled={readOnly}
										value={doc.issued_at}
										oninput={(e) => patchDoc(tmpl, { issued_at: (e.currentTarget as HTMLInputElement).value })}
										class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] disabled:opacity-60"
									/>
								</div>
							{/if}
							{#if tmpl.requires_expiry_date}
								<div class="space-y-1">
									<label for={`kyc-exp-${tmpl.code}`} class="flex items-center gap-1 text-[11px] font-semibold text-slate-600 dark:text-slate-300">
										<Calendar class="w-3 h-3 text-slate-400" />
										Expiry Date
									</label>
									<input
										id={`kyc-exp-${tmpl.code}`}
										type="date"
										disabled={readOnly}
										value={doc.expires_at}
										oninput={(e) => patchDoc(tmpl, { expires_at: (e.currentTarget as HTMLInputElement).value })}
										class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] disabled:opacity-60"
									/>
								</div>
							{/if}
						</div>
					{/if}

					{#if tmpl.requires_file}
						<div class="flex items-center justify-between gap-2 pt-1">
							{#if doc.file_url}
								<a
									href={mediaUrl(doc.file_url)}
									target="_blank"
									rel="noopener noreferrer"
									class="inline-flex items-center gap-1.5 text-xs font-semibold text-[#5B4DFF] dark:text-violet-300 hover:underline truncate"
								>
									<FileText class="w-3.5 h-3.5 shrink-0" />
									<span class="truncate">View Uploaded File</span>
									<ExternalLink class="w-3 h-3 shrink-0" />
								</a>
							{:else}
								<span class="text-[11px] text-slate-400">JPG, PNG or PDF</span>
							{/if}

							{#if !readOnly}
								<label class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF] hover:text-[#5B4DFF] cursor-pointer transition shrink-0">
									{#if uploadingCode === tmpl.code}
										<Loader2 class="w-3.5 h-3.5 animate-spin" />
										<span>Uploading...</span>
									{:else}
										<Upload class="w-3.5 h-3.5" />
										<span>{doc.file_url ? 'Replace' : 'Upload'}</span>
									{/if}
									<input
										type="file"
										accept={(tmpl.accepted_mime_types || ['image/jpeg', 'image/png', 'application/pdf']).join(',')}
										class="hidden"
										disabled={uploadingCode === tmpl.code}
										onchange={(e) => handleFileSelect(tmpl, e)}
									/>
								</label>
							{/if}
						</div>
					{/if}
				</div>
			{/each}
		</div>

		{#if showSaveButton && !readOnly && onSaveAll}
			<div class="flex justify-end pt-1">
				<Button type="button" onclick={handleSaveAll} disabled={saving} class="bg-[#5B4DFF] hover:bg-[#4b3de8] text-white">
					{#if saving}
						<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
						Saving Documents...
					{:else}
						Save Compliance Documents
					{/if}
				</Button>
			</div>
		{/if}
	{/if}
</div>
