<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../../_lib/merchant.svelte';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import {
		fieldErrorClass,
		mapApiErrorToField,
		sanitizeErrorMessage,
		scrollToFirstError,
		type FieldErrors
	} from '$lib/utils/form-errors';
	import { toast } from 'svelte-sonner';
	import {
		UploadCloud,
		ShoppingBag,
		CreditCard,
		Bike,
		UtensilsCrossed,
		Settings,
		HelpCircle,
		AlertTriangle,
		Check,
		Trash2,
		Loader2
	} from 'lucide-svelte';

	type CategoryKey = 'order_issue' | 'payment' | 'driver' | 'merchant' | 'account' | 'other';
	type PriorityKey = 'normal' | 'high' | 'urgent';

	let category = $state<CategoryKey>('order_issue');
	let priority = $state<PriorityKey>('normal');
	let subject = $state('');
	let description = $state('');
	let selectedOrderId = $state('');
	let recentOrders = $state<any[]>([]);
	let loadingOrders = $state(false);

	let attachmentUrl = $state<string | null>(null);
	let uploadingImage = $state(false);
	let submitting = $state(false);
	let fieldErrors = $state<FieldErrors>({});

	const categories: { key: CategoryKey; en: string; icon: any; hintEn: string }[] = [
		{ key: 'order_issue', en: 'Order & Delivery', icon: ShoppingBag, hintEn: 'Delay, customer unreachable, cancellation' },
		{ key: 'payment', en: 'Payout & Billing', icon: CreditCard, hintEn: 'Bank/wallet withdrawal, commissions, statement' },
		{ key: 'driver', en: 'Rider Behavior', icon: Bike, hintEn: 'Conduct, bag mishandling, pickup issue' },
		{ key: 'merchant', en: 'Menu & Catalog', icon: UtensilsCrossed, hintEn: 'Item approval, pricing change, stock pause' },
		{ key: 'account', en: 'Account & KYB', icon: Settings, hintEn: 'Trade license, bank update, login issue' },
		{ key: 'other', en: 'Other Support', icon: HelpCircle, hintEn: 'General inquiries, platform feedback' }
	];

	async function loadRecentOrders() {
		const mId = merchantStore.profile?.id;
		if (!mId) return;
		loadingOrders = true;
		try {
			const res = await api.get<any[]>(`/orders/merchant/${mId}/all?limit=15`);
			if (res.success && Array.isArray(res.data)) {
				recentOrders = res.data;
			}
		} catch {
			// optional helper list
		} finally {
			loadingOrders = false;
		}
	}

	onMount(() => {
		void loadRecentOrders();
	});

	async function handleFileUpload(e: Event) {
		const target = e.target as HTMLInputElement;
		const file = target.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error(t('file_must_be_under_5mb'));
			target.value = '';
			return;
		}

		uploadingImage = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			fd.append('folder', 'support');
			const res = await api.upload<{ url: string }>('/upload', fd);
			if (res.success && res.data?.url) {
				attachmentUrl = res.data.url;
				toast.success(t('image_attached_successfully'));
			} else {
				toast.error(sanitizeErrorMessage(res.error, t('failed_to_upload_image')));
			}
		} catch (err) {
			toast.error(
				sanitizeErrorMessage(err instanceof ApiError ? err.message : '', t('upload_error_occurred'))
			);
		} finally {
			uploadingImage = false;
			target.value = '';
		}
	}

	async function handleSubmit() {
		const errs: FieldErrors = {};
		if (subject.trim().length < 5) {
			errs.subject = t('subject_must_be_at_least_5_characters');
		}
		if (description.trim().length < 10) {
			errs.description = t('please_provide_at_least_10_characters_description');
		}
		fieldErrors = errs;
		if (Object.keys(errs).length > 0) {
			toast.error(Object.values(errs)[0]);
			void scrollToFirstError(errs, ['subject', 'description']);
			return;
		}

		submitting = true;
		try {
			const payload: Record<string, unknown> = {
				subject: subject.trim(),
				category,
				priority,
				description: description.trim()
			};
			if (selectedOrderId) {
				payload.order_id = selectedOrderId;
			}

			const res = await api.post<{ id?: string }>('/support/tickets', payload);
			if (res.success && res.data) {
				if (attachmentUrl && res.data.id) {
					try {
						await api.post(`/support/tickets/${res.data.id}/messages`, {
							message: t('attached_evidence_screenshot'),
							attachments: [attachmentUrl]
						});
					} catch {
						// non-blocking attachment message
					}
				}
				toast.success(t('support_ticket_submitted_successfully'));
				await goto('/merchant/support');
			} else {
				const msg = sanitizeErrorMessage(res.error || res.message, t('failed_to_create_ticket'));
				const mapped = mapApiErrorToField(msg, {
					subject: /subject/i,
					description: /description|message/i
				});
				if (mapped) {
					fieldErrors = { [mapped.field]: mapped.message };
					void scrollToFirstError(fieldErrors);
				}
				toast.error(msg);
			}
		} catch (err) {
			const msg = sanitizeErrorMessage(
				err instanceof ApiError ? err.message : (err as Error)?.message,
				t('networkserver_error')
			);
			toast.error(msg);
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>{t('open_new_support_ticket')} | KAZI Merchant</title>
</svelte:head>

<EntityFormLayout
	title={t('open_new_support_ticket')}
	subtitle="Describe your issue clearly and attach any relevant screenshot or order reference"
	backHref="/merchant/support"
	backLabel="Back to Support"
	submitLabel="Submit Ticket"
	saving={submitting}
	disabled={uploadingImage}
	formId="merchant-new-ticket-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- Category Picker -->
		<section class="rounded-2xl border border-border/90 bg-background p-5 shadow-2xs space-y-3">
			<h2 class="text-sm font-black text-foreground">1. Select Topic</h2>
			<div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2 lg:grid-cols-3">
				{#each categories as cat (cat.key)}
					{@const Icon = cat.icon}
					{@const active = category === cat.key}
					<button
						type="button"
						onclick={() => (category = cat.key)}
						class="flex cursor-pointer items-start gap-3 rounded-xl border p-3 text-left transition {active
							? 'border-primary bg-primary/5 ring-2 ring-primary/20'
							: 'border-border bg-background hover:border-border'}"
					>
						<div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg {active ? 'bg-primary text-white' : 'bg-muted text-muted-foreground'}">
							<Icon class="h-4 w-4" />
						</div>
						<div class="min-w-0 flex-1">
							<div class="flex items-center justify-between">
								<p class="text-xs font-bold text-foreground">{cat.en}</p>
								{#if active}<Check class="h-3.5 w-3.5 text-primary" />{/if}
							</div>
							<p class="mt-0.5 text-[11px] text-muted-foreground">{cat.hintEn}</p>
						</div>
					</button>
				{/each}
			</div>
		</section>

		<!-- Ticket Details -->
		<section class="rounded-2xl border border-border/90 bg-background p-5 shadow-2xs space-y-4">
			<h2 class="text-sm font-black text-foreground">2. Ticket Details</h2>

			<div data-field="subject">
				<label for="tk-subject" class="mb-1 block text-xs font-bold text-foreground">
					Subject <span class="text-rose-500">*</span>
				</label>
				<input
					id="tk-subject"
					type="text"
					bind:value={subject}
					oninput={() => (fieldErrors = { ...fieldErrors, subject: '' })}
					placeholder="Brief summary of the issue (min 5 characters)"
					class="h-10 w-full rounded-xl border border-border bg-muted px-3.5 text-sm text-foreground focus:border-primary focus:outline-none {fieldErrorClass(Boolean(fieldErrors.subject))}"
					required
				/>
				{#if fieldErrors.subject}
					<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.subject}</p>
				{/if}
			</div>

			<div data-field="description">
				<label for="tk-desc" class="mb-1 block text-xs font-bold text-foreground">
					Description <span class="text-rose-500">*</span>
				</label>
				<textarea
					id="tk-desc"
					rows="5"
					bind:value={description}
					oninput={() => (fieldErrors = { ...fieldErrors, description: '' })}
					placeholder="Explain what happened, when it occurred, and how we can help (min 10 characters)..."
					class="w-full rounded-xl border border-border bg-muted p-3.5 text-sm text-foreground focus:border-primary focus:outline-none {fieldErrorClass(Boolean(fieldErrors.description))}"
					required
				></textarea>
				{#if fieldErrors.description}
					<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.description}</p>
				{/if}
			</div>

			<!-- Evidence Attachment -->
			<div>
				<span class="mb-1.5 block text-xs font-bold text-foreground">Attachment / Screenshot (Optional)</span>
				{#if attachmentUrl}
					<div class="flex items-center gap-3 rounded-xl border border-border bg-muted p-3">
						<img
							src={mediaUrl(attachmentUrl)}
							alt="Uploaded evidence"
							class="h-16 w-16 rounded-lg border border-border object-cover"
						/>
						<div class="flex-1 min-w-0">
							<p class="text-xs font-bold text-foreground">Screenshot attached</p>
							<p class="truncate text-[11px] text-muted-foreground">{attachmentUrl}</p>
						</div>
						<button
							type="button"
							onclick={() => (attachmentUrl = null)}
							class="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-rose-200 bg-rose-50 px-2.5 py-1.5 text-xs font-bold text-rose-600 hover:bg-rose-100"
						>
							<Trash2 class="h-3.5 w-3.5" />
							<span>Remove</span>
						</button>
					</div>
				{:else}
					<label class="flex cursor-pointer flex-col items-center justify-center gap-1.5 rounded-xl border-2 border-dashed border-border bg-muted/70 px-4 py-6 text-center transition hover:border-primary/50">
						{#if uploadingImage}
							<Loader2 class="h-6 w-6 animate-spin text-primary" />
							<span class="text-xs font-semibold text-muted-foreground">Uploading...</span>
						{:else}
							<UploadCloud class="h-6 w-6 text-muted-foreground" />
							<span class="text-xs font-bold text-foreground">Click to upload screenshot or receipt</span>
							<span class="text-[11px] text-muted-foreground">JPG, PNG, or WebP up to 5 MB</span>
						{/if}
						<input type="file" accept="image/*" class="hidden" onchange={handleFileUpload} disabled={uploadingImage} />
					</label>
				{/if}
			</div>
		</section>
	{/snippet}

	{#snippet sidebar()}
		<section class="rounded-2xl border border-border/90 bg-background p-5 shadow-2xs space-y-4">
			<h2 class="border-b border-border pb-2.5 text-sm font-black text-foreground">Priority &amp; Order Link</h2>

			<div>
				<span class="mb-1.5 block text-xs font-bold text-foreground">Urgency Level</span>
				<div class="grid grid-cols-3 gap-2">
					{#each [
						{ key: 'normal', label: 'Normal', cls: 'border-border bg-muted text-foreground' },
						{ key: 'high', label: 'High', cls: 'border-amber-300 bg-amber-50 text-amber-800' },
						{ key: 'urgent', label: 'Urgent', cls: 'border-rose-300 bg-rose-50 text-rose-700' }
					] as p (p.key)}
						<button
							type="button"
							onclick={() => (priority = p.key as PriorityKey)}
							class="cursor-pointer rounded-xl border px-2.5 py-2 text-xs font-bold transition {priority === p.key
								? `${p.cls} ring-2 ring-primary/30`
								: 'border-border bg-background text-muted-foreground hover:bg-muted'}"
						>
							{p.label}
						</button>
					{/each}
				</div>
			</div>

			<div>
				<span class="mb-1 block text-xs font-bold text-foreground">
					Related Order (Optional)
				</span>
				<FilterDropdown
					value={selectedOrderId || 'ALL'}
					options={recentOrders.map((ord): FilterOption => ({
						value: ord.id,
						label: `#${ord.order_number || ord.id.slice(0, 8)}`,
						badge: ord.status || 'order'
					}))}
					allLabel={loadingOrders ? 'Loading orders...' : 'None / General inquiry'}
					placeholder="Search order #..."
					widthClass="w-full"
					menuWidthClass="w-72"
					onchange={(val) => (selectedOrderId = val === 'ALL' ? '' : val)}
				/>
			</div>

			{#if priority === 'urgent'}
				<div class="flex items-start gap-2 rounded-xl border border-rose-200 bg-rose-50 p-3 text-[11px] text-rose-700">
					<AlertTriangle class="mt-0.5 h-4 w-4 shrink-0" />
					<span>Urgent tickets are prioritized immediately for live dispatch &amp; partner support agents.</span>
				</div>
			{/if}
		</section>
	{/snippet}
</EntityFormLayout>
