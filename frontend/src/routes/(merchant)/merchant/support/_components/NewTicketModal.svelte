<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../../_lib/merchant.svelte';
	import {
		X,
		Send,
		UploadCloud,
		Paperclip,
		ShoppingBag,
		CreditCard,
		Bike,
		UtensilsCrossed,
		Settings,
		HelpCircle,
		AlertTriangle,
		Check,
		Trash2
	} from 'lucide-svelte';

	let {
		isOpen = false,
		onClose = () => {},
		onCreated = (_ticket: any) => {}
	}: {
		isOpen: boolean;
		onClose: () => void;
		onCreated: (ticket: any) => void;
	} = $props();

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

	let fileInputRef: HTMLInputElement | null = null;

	const categories: { key: CategoryKey; en: string; bn: string; icon: any; hintEn: string; hintBn: string }[] = [
		{
			key: 'order_issue',
			en: 'Order & Delivery',
			bn: 'অর্ডার ও ডেলিভারি',
			icon: ShoppingBag,
			hintEn: 'Delay, customer unreachable, cancellation',
			hintBn: 'খাবার প্রস্তুত কিন্তু রাইডার নেই, কাস্টমার ফোন ধরছে না'
		},
		{
			key: 'payment',
			en: 'Payout & Billing',
			bn: 'পে-আউট ও বিলিং',
			icon: CreditCard,
			hintEn: 'Bank/bKash withdrawal, commissions, statement',
			hintBn: 'উইথড্রয়াল দেরি, কমিশন বিতর্ক, স্টেটমেন্ট সমস্যা'
		},
		{
			key: 'driver',
			en: 'Rider Behavior',
			bn: 'রাইডার আচরণ',
			icon: Bike,
			hintEn: 'Rude conduct, bag mishandling, refuse pickup',
			hintBn: 'রাইডার দুর্ব্যবহার, ফুড ব্যাগে ত্রুটি, ডেলিভারি রিফিউজ'
		},
		{
			key: 'merchant',
			en: 'Menu & Catalog',
			bn: 'মেনু ও ক্যাটালগ',
			icon: UtensilsCrossed,
			hintEn: 'Item approval, pricing change, stock pause',
			hintBn: 'নতুন আইটেম অনুমোদন, দাম আপডেট, স্টক বন্ধ'
		},
		{
			key: 'account',
			en: 'Account & KYB',
			bn: 'অ্যাকাউন্ট ও KYB',
			icon: Settings,
			hintEn: 'Trade license, bank update, login issue',
			hintBn: 'ট্রেড লাইসেন্স, ব্যাংক তথ্য বদল, শপ সেটিংস'
		},
		{
			key: 'other',
			en: 'Other Support',
			bn: 'অন্যান্য জিজ্ঞাসা',
			icon: HelpCircle,
			hintEn: 'General inquiries, platform feedback',
			hintBn: 'সাধারণ তথ্য ও প্ল্যাটফর্ম সংক্রান্ত পরামর্শ'
		}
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
			// ignore fallback
		} finally {
			loadingOrders = false;
		}
	}

	async function handleFileUpload(e: Event) {
		const target = e.target as HTMLInputElement;
		const file = target.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error(t('file_must_be_under_5mb'));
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
				toast.error(res.error || (t('failed_to_upload_image')));
			}
		} catch {
			toast.error(t('upload_error_occurred'));
		} finally {
			uploadingImage = false;
			if (target) target.value = '';
		}
	}

	function removeAttachment() {
		attachmentUrl = null;
	}

	async function handleSubmit() {
		if (subject.trim().length < 5) {
			toast.error(
				t('subject_must_be_at_least_5_characters')
			);
			return;
		}

		if (description.trim().length < 10) {
			toast.error(
				t('please_provide_at_least_10_characters_description')
			);
			return;
		}

		submitting = true;
		try {
			const payload: Record<string, any> = {
				subject: subject.trim(),
				category,
				priority,
				description: description.trim()
			};

			if (selectedOrderId) {
				payload.order_id = selectedOrderId;
			}

			const res = await api.post('/support/tickets', payload);
			if (res.success && res.data) {
				const createdTicket = res.data as { id?: string; [key: string]: any };

				// If an attachment was uploaded, send it as initial message
				if (attachmentUrl && createdTicket.id) {
					try {
						await api.post(`/support/tickets/${createdTicket.id}/messages`, {
							message: t('attached_evidence_screenshot'),
							attachments: [attachmentUrl]
						});
					} catch {
						// ignore
					}
				}

				toast.success(
					t('support_ticket_submitted_successfully')
				);
				onCreated(createdTicket);
				resetForm();
				onClose();
			} else {
				toast.error(res.error || (t('failed_to_create_ticket')));
			}
		} catch (err: any) {
			toast.error(err?.message || (t('networkserver_error')));
		} finally {
			submitting = false;
		}
	}

	function resetForm() {
		subject = '';
		description = '';
		category = 'order_issue';
		priority = 'normal';
		selectedOrderId = '';
		attachmentUrl = null;
	}

	$effect(() => {
		if (isOpen) {
			loadRecentOrders();
		}
	});
</script>

{#if isOpen}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-xs p-3 sm:p-4 overflow-y-auto animate-in fade-in duration-200"
		role="dialog"
		aria-modal="true"
	>
		<!-- Backdrop -->
		<button
			type="button"
			class="fixed inset-0 w-full h-full cursor-default"
			onclick={onClose}
			aria-label={t('close')}
		></button>

		<div class="relative w-full max-w-2xl bg-white rounded-3xl shadow-2xl z-10 overflow-hidden border border-slate-200/90 my-auto animate-in zoom-in-95 duration-150">
			<!-- Header -->
			<div class="px-6 py-4 flex items-center justify-between border-b border-slate-100 bg-slate-50/60">
				<div>
					<h2 class="text-base font-black text-slate-900 tracking-tight flex items-center gap-2">
						<span class="w-2.5 h-2.5 rounded-full bg-[#5B4DFF]"></span>
						<span>{t('open_new_support_ticket')}</span>
					</h2>
					<p class="text-xs text-slate-500 mt-0.5">
						{t('select_category_and_describe_your_issue_for_fast_r')}
					</p>
				</div>
				<button
					type="button"
					onclick={onClose}
					class="p-2 rounded-xl text-slate-400 hover:text-slate-700 hover:bg-slate-200/60 transition-colors cursor-pointer"
					aria-label={t('close')}
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Form Content -->
			<div class="p-6 space-y-5 max-h-[75vh] overflow-y-auto">
				<!-- Category Selector Tiles -->
				<div class="space-y-2">
					<label class="text-xs font-bold text-slate-700 flex items-center justify-between">
						<span>{t('1_what_is_this_issue_about')}</span>
						<span class="text-[11px] font-normal text-slate-400">
							{t('accurate_category_ensures_faster_routing')}
						</span>
					</label>

					<div class="grid grid-cols-2 sm:grid-cols-3 gap-2.5">
						{#each categories as cat}
							{@const Icon = cat.icon}
							{@const selected = category === cat.key}
							<button
								type="button"
								onclick={() => (category = cat.key)}
								class="p-3 rounded-2xl border text-left transition-all cursor-pointer relative group flex flex-col justify-between {selected
									? 'bg-violet-50/70 border-[#5B4DFF] ring-2 ring-[#5B4DFF]/20 shadow-xs'
									: 'bg-white border-slate-200/90 hover:border-slate-300 hover:bg-slate-50/50'}"
							>
								<div class="flex items-center justify-between mb-2">
									<div class="w-8 h-8 rounded-xl flex items-center justify-center transition-colors {selected ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-600 group-hover:bg-slate-200'}">
										<Icon class="w-4 h-4" />
									</div>
									{#if selected}
										<div class="w-5 h-5 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center">
											<Check class="w-3 h-3 stroke-[3]" />
										</div>
									{/if}
								</div>
								<div>
									<p class="text-xs font-bold {selected ? 'text-[#5B4DFF]' : 'text-slate-800'}">
										{i18n.isBangla ? cat.bn : cat.en}
									</p>
									<p class="text-[10px] text-slate-400 line-clamp-1 mt-0.5">
										{i18n.isBangla ? cat.hintBn : cat.hintEn}
									</p>
								</div>
							</button>
						{/each}
					</div>
				</div>

				<!-- Context: Link to Order (if applicable) -->
				{#if category === 'order_issue' || recentOrders.length > 0}
					<div class="p-3.5 rounded-2xl bg-slate-50 border border-slate-200/80 space-y-2">
						<div class="flex items-center justify-between">
							<span class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
								<ShoppingBag class="w-3.5 h-3.5 text-[#5B4DFF]" />
								{t('link_related_order_optional')}
							</span>
							{#if selectedOrderId}
								<button
									type="button"
									onclick={() => (selectedOrderId = '')}
									class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer"
								>
									{t('clear')}
								</button>
							{/if}
						</div>

						<select
							bind:value={selectedOrderId}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs bg-white text-slate-800 font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
						>
							<option value="">{t('no_specific_order')}</option>
							{#each recentOrders as ord}
								<option value={ord.id}>
									#{ord.order_number || ord.id.slice(0, 8)} • ৳{ord.total_amount || ord.total || 0} • {ord.status || ''} ({new Date(ord.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })})
								</option>
							{/each}
						</select>
					</div>
				{/if}

				<!-- Priority Selector -->
				<div class="space-y-1.5">
					<label class="text-xs font-bold text-slate-700">
						{t('2_priority_level')}
					</label>
					<div class="grid grid-cols-3 gap-2">
						{#each [
							{ key: 'normal', bn: 'স্বাভাবিক (Normal)', en: 'Normal', descBn: '২৪ ঘণ্টার মধ্যে জবাব', descEn: 'Response within 24h' },
							{ key: 'high', bn: 'উচ্চ (High)', en: 'High', descBn: '৪-৬ ঘণ্টার মধ্যে জবাব', descEn: 'Response within 4-6h' },
							{ key: 'urgent', bn: 'জরুরি (Urgent)', en: 'Urgent', descBn: 'লাইভ অর্ডার বা জরুরি সমস্যা', descEn: 'For live order issues' }
						] as pri}
							{@const isSel = priority === pri.key}
							<button
								type="button"
								onclick={() => (priority = pri.key as PriorityKey)}
								class="p-2.5 rounded-xl border text-left transition-all cursor-pointer {isSel
									? pri.key === 'urgent'
										? 'bg-rose-50 border-rose-400 text-rose-800 ring-2 ring-rose-200'
										: pri.key === 'high'
											? 'bg-amber-50 border-amber-400 text-amber-800 ring-2 ring-amber-200'
											: 'bg-violet-50 border-[#5B4DFF] text-[#5B4DFF] ring-2 ring-[#5B4DFF]/20'
									: 'bg-white border-slate-200 text-slate-600 hover:bg-slate-50'}"
							>
								<p class="text-xs font-bold">{i18n.isBangla ? pri.bn : pri.en}</p>
								<p class="text-[10px] text-slate-400 mt-0.5">{i18n.isBangla ? pri.descBn : pri.descEn}</p>
							</button>
						{/each}
					</div>
				</div>

				<!-- Subject -->
				<div class="space-y-1.5">
					<div class="flex items-center justify-between">
						<label for="ticket-subject" class="text-xs font-bold text-slate-700">
							{t('3_subject')}
						</label>
						<span class="text-[10px] text-slate-400 font-mono">{subject.length}/200</span>
					</div>
					<input
						id="ticket-subject"
						bind:value={subject}
						maxlength="200"
						placeholder={category === 'order_issue'
							? t('eg_food_is_ready_but_no_rider_assigned')
							: category === 'payment'
								? t('eg_tuesday_bkash_payout_still_pending')
								: t('briefly_describe_the_issue')}
						class="w-full h-11 px-3.5 rounded-xl border border-slate-200 text-xs text-slate-900 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 font-medium"
					/>
				</div>

				<!-- Description -->
				<div class="space-y-1.5">
					<div class="flex items-center justify-between">
						<label for="ticket-description" class="text-xs font-bold text-slate-700">
							{t('4_describe_the_problem_in_detail')}
						</label>
						<span class="text-[10px] text-slate-400 font-mono">{description.length}/1000</span>
					</div>
					<textarea
						id="ticket-description"
						bind:value={description}
						rows="4"
						maxlength="1000"
						placeholder={t('include_relevant_details_timestamps_expected_outco')}
						class="w-full p-3.5 rounded-2xl border border-slate-200 text-xs text-slate-900 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 leading-relaxed resize-none"
					></textarea>
				</div>

				<!-- Attachment Uploader -->
				<div class="space-y-2">
					<span class="text-xs font-bold text-slate-700">
						{t('5_attach_photo_or_proof_optional')}
					</span>

					<input
						type="file"
						accept="image/*"
						class="hidden"
						bind:this={fileInputRef}
						onchange={handleFileUpload}
					/>

					{#if attachmentUrl}
						<div class="p-3 rounded-2xl bg-violet-50/70 border border-violet-200 flex items-center justify-between gap-3">
							<div class="flex items-center gap-3">
								<img
									src={attachmentUrl}
									alt="Uploaded preview"
									class="w-12 h-12 object-cover rounded-xl border border-violet-200"
								/>
								<div>
									<p class="text-xs font-bold text-violet-900">
										{t('image_attached')}
									</p>
									<p class="text-[10px] text-violet-600 truncate max-w-xs">{attachmentUrl}</p>
								</div>
							</div>
							<button
								type="button"
								onclick={removeAttachment}
								class="p-2 rounded-xl text-rose-500 hover:bg-rose-100 transition-colors cursor-pointer"
								title={t('remove_photo')}
							>
								<Trash2 class="w-4 h-4" />
							</button>
						</div>
					{:else}
						<button
							type="button"
							onclick={() => fileInputRef?.click()}
							disabled={uploadingImage}
							class="w-full p-4 rounded-2xl border-2 border-dashed border-slate-200 hover:border-[#5B4DFF] hover:bg-slate-50/60 transition-all flex flex-col items-center justify-center gap-1.5 cursor-pointer text-slate-500 hover:text-[#5B4DFF]"
						>
							{#if uploadingImage}
								<div class="w-5 h-5 border-2 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
								<span class="text-xs font-bold">{t('uploading')}</span>
							{:else}
								<UploadCloud class="w-5 h-5" />
								<span class="text-xs font-bold">
									{t('click_to_upload_screenshot_receipt')}
								</span>
								<span class="text-[10px] text-slate-400">JPG, PNG, WebP (Max 5MB)</span>
							{/if}
						</button>
					{/if}
				</div>
			</div>

			<!-- Footer -->
			<div class="px-6 py-4 bg-slate-50/80 border-t border-slate-100 flex items-center justify-between gap-3">
				<Button
					variant="outline"
					size="sm"
					class="rounded-xl border-slate-200 text-xs font-semibold cursor-pointer"
					onclick={onClose}
					disabled={submitting}
				>
					{t('cancel')}
				</Button>

				<Button
					size="sm"
					class="rounded-xl bg-gradient-to-r from-[#5B4DFF] to-indigo-600 hover:from-indigo-600 hover:to-indigo-700 text-white text-xs font-bold shadow-sm shadow-[#5B4DFF]/25 px-5 cursor-pointer"
					onclick={handleSubmit}
					disabled={submitting || uploadingImage}
				>
					{#if submitting}
						<div class="w-3.5 h-3.5 border-2 border-white border-t-transparent rounded-full animate-spin mr-1.5"></div>
						{t('submitting')}
					{:else}
						<Send class="w-3.5 h-3.5 mr-1.5" />
						{t('submit_ticket')}
					{/if}
				</Button>
			</div>
		</div>
	</div>
{/if}
