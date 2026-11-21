<script lang="ts">
	import { tick } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import {
		Send,
		Paperclip,
		Headphones,
		Store,
		Bot,
		CheckCheck,
		Lock,
		Star,
		Plus,
		Image as ImageIcon,
		Trash2
	} from 'lucide-svelte';

	let {
		ticketId = '',
		ticketNumber = '',
		status = 'open',
		messages = [],
		onMessageSent = () => {},
		onOpenRating = () => {},
		onOpenNewTicket = () => {},
		onViewImage = (_url: string) => {}
	}: {
		ticketId: string;
		ticketNumber: string;
		status: string;
		messages: any[];
		onMessageSent: () => void;
		onOpenRating: () => void;
		onOpenNewTicket: () => void;
		onViewImage: (url: string) => void;
	} = $props();

	let replyText = $state('');
	let sending = $state(false);
	let attachmentUrl = $state<string | null>(null);
	let uploadingImage = $state(false);
	let fileInputRef: HTMLInputElement | null = null;
	let chatContainerRef: HTMLDivElement | null = null;

	let isClosed = $derived(status === 'closed');
	let isResolved = $derived(status === 'resolved');

	async function scrollToBottom() {
		await tick();
		if (chatContainerRef) {
			chatContainerRef.scrollTop = chatContainerRef.scrollHeight;
		}
	}

	async function handleFileUpload(e: Event) {
		const target = e.target as HTMLInputElement;
		const file = target.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error(i18n.isBangla ? 'ছবির সাইজ সর্বোচ্চ ৫ মেগাবাইট হতে হবে' : 'File must be under 5MB');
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
				toast.success(i18n.isBangla ? 'ছবি সংযুক্ত করা হয়েছে' : 'Image attached');
			} else {
				toast.error(res.error || (i18n.isBangla ? 'ছবি আপলোড করা যায়নি' : 'Failed to upload image'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'ছবি আপলোড ব্যর্থ হয়েছে' : 'Upload error occurred');
		} finally {
			uploadingImage = false;
			if (target) target.value = '';
		}
	}

	async function handleSendReply() {
		if (!replyText.trim() && !attachmentUrl) return;
		if (isClosed) {
			toast.error(
				i18n.isBangla
					? 'টিকেটটি বন্ধ করা হয়েছে। নতুন সাহায্য পেতে নতুন টিকেট খুলুন।'
					: 'Ticket is closed. Please open a new ticket for further assistance.'
			);
			return;
		}

		sending = true;
		try {
			const payload: { message: string; attachments?: string[] } = {
				message: replyText.trim() || (i18n.isBangla ? 'সংযুক্ত ছবি' : 'Attached image')
			};

			if (attachmentUrl) {
				payload.attachments = [attachmentUrl];
			}

			const res = await api.post(`/support/tickets/${ticketId}/messages`, payload);
			if (res.success) {
				replyText = '';
				attachmentUrl = null;
				onMessageSent();
				await scrollToBottom();
			} else {
				toast.error(res.error || (i18n.isBangla ? 'মেসেজ পাঠানো যায়নি' : 'Failed to send message'));
			}
		} catch (err: any) {
			toast.error(err?.message || (i18n.isBangla ? 'সার্ভার এরর হয়েছে' : 'Network/Server Error'));
		} finally {
			sending = false;
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			handleSendReply();
		}
	}

	$effect(() => {
		if (messages.length > 0) {
			scrollToBottom();
		}
	});
</script>

<div class="rounded-3xl border border-slate-200/90 bg-white flex flex-col h-[520px] sm:h-[580px] shadow-xs overflow-hidden">
	<!-- Feed Header -->
	<div class="px-5 py-3.5 bg-slate-50/80 border-b border-slate-100 flex items-center justify-between">
		<div class="flex items-center gap-2">
			<Headphones class="w-4 h-4 text-[#5B4DFF]" />
			<span class="text-xs font-bold text-slate-800">
				{i18n.isBangla ? 'পার্টনার সাপোর্ট কনভারসেশন' : 'Partner Support Conversation'}
			</span>
			<span class="text-[10px] font-mono px-2 py-0.5 rounded-full bg-slate-200 text-slate-700">
				#{ticketNumber}
			</span>
		</div>

		{#if isClosed}
			<div class="flex items-center gap-1.5 text-xs font-semibold text-slate-500 bg-slate-100 px-2.5 py-1 rounded-full">
				<Lock class="w-3.5 h-3.5" />
				<span>{i18n.isBangla ? 'বন্ধ' : 'Closed'}</span>
			</div>
		{:else if isResolved}
			<button
				type="button"
				onclick={onOpenRating}
				class="inline-flex items-center gap-1 text-xs font-bold text-amber-700 bg-amber-50 hover:bg-amber-100 border border-amber-200 px-3 py-1 rounded-full transition-colors cursor-pointer"
			>
				<Star class="w-3.5 h-3.5 fill-amber-500 text-amber-500" />
				<span>{i18n.isBangla ? 'রেটিং দিন (Rate Us)' : 'Rate Support'}</span>
			</button>
		{/if}
	</div>

	<!-- Scrollable Messages Container -->
	<div
		bind:this={chatContainerRef}
		class="flex-1 p-4 sm:p-5 overflow-y-auto space-y-4 bg-slate-50/30"
	>
		{#if messages.length === 0}
			<div class="h-full flex flex-col items-center justify-center text-center p-6 space-y-2">
				<div class="w-10 h-10 rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Headphones class="w-5 h-5" />
				</div>
				<p class="text-xs font-bold text-slate-700">
					{i18n.isBangla ? 'সাপোর্ট এজেন্টের উত্তরের অপেক্ষায়...' : 'Awaiting support agent response...'}
				</p>
				<p class="text-[11px] text-slate-400 max-w-xs">
					{i18n.isBangla
						? 'আমাদের কেয়ার টিম খুব শীঘ্রই আপনার অনুরোধ পর্যালোচনা করে উত্তর দেবে।'
						: 'Our support team is reviewing your ticket and will update you shortly.'}
				</p>
			</div>
		{:else}
			{#each messages as msg (msg.id)}
				{@const isMerchant = msg.sender_role === 'merchant' || msg.sender_role === 'customer' || !msg.is_admin}
				{@const senderName = msg.sender?.full_name || (isMerchant ? (i18n.isBangla ? 'আপনার মেসেজ' : 'You') : (i18n.isBangla ? 'কেয়ার টিম (সাপোর্ট)' : 'Support Care Team'))}
				
				<div class="flex flex-col {isMerchant ? 'items-end' : 'items-start'}">
					<!-- Sender label -->
					<div class="flex items-center gap-1.5 mb-1 px-1 text-[10px] text-slate-400 font-semibold">
						{#if !isMerchant}
							<div class="w-4 h-4 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center text-[9px] font-bold">
								<Headphones class="w-2.5 h-2.5" />
							</div>
						{/if}
						<span>{senderName}</span>
						<span>•</span>
						<span class="font-mono">{new Date(msg.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</span>
					</div>

					<!-- Message Bubble -->
					<div
						class="max-w-[85%] sm:max-w-[75%] rounded-2xl p-3.5 text-xs shadow-xs leading-relaxed space-y-2 {isMerchant
							? 'bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white rounded-tr-xs'
							: 'bg-white text-slate-800 border border-slate-200/90 rounded-tl-xs'}"
					>
						<p class="whitespace-pre-wrap select-text">{msg.message}</p>

						<!-- Attachments inside message -->
						{#if Array.isArray(msg.attachments) && msg.attachments.length > 0}
							<div class="flex flex-wrap gap-2 pt-1">
								{#each msg.attachments as att}
									<button
										type="button"
										onclick={() => onViewImage(att)}
										class="group relative rounded-xl overflow-hidden border border-white/20 bg-black/10 hover:opacity-90 transition-opacity cursor-pointer"
										title={i18n.isBangla ? 'বড় করে দেখুন' : 'Click to zoom'}
									>
										<img
											src={att}
											alt="Attachment"
											class="w-24 h-24 sm:w-28 sm:h-28 object-cover"
										/>
										<div class="absolute inset-0 bg-black/30 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center text-white">
											<ImageIcon class="w-5 h-5 drop-shadow" />
										</div>
									</button>
								{/each}
							</div>
						{/if}
					</div>
				</div>
			{/each}
		{/if}

		<!-- Closed or Solved Announcement Banner -->
		{#if isClosed}
			<div class="p-4 rounded-2xl bg-slate-100 border border-slate-200 text-center space-y-2 my-2 animate-in fade-in duration-200">
				<p class="text-xs font-bold text-slate-700">
					{i18n.isBangla
						? 'এই টিকেটটি সম্পূর্ণ সমাধানপূর্বক বন্ধ করা হয়েছে।'
						: 'This ticket has been marked as closed and resolved.'}
				</p>
				<p class="text-[11px] text-slate-500">
					{i18n.isBangla
						? 'আপনার কি এখনো অন্য কোনো বিষয়ে সহায়তা প্রয়োজন?'
						: 'If you still need assistance, you can open a new ticket or rate your experience.'}
				</p>
				<div class="flex items-center justify-center gap-2 pt-1">
					<button
						type="button"
						onclick={onOpenRating}
						class="px-3.5 py-1.5 rounded-xl bg-amber-50 hover:bg-amber-100 text-amber-800 border border-amber-200 text-xs font-bold transition-colors cursor-pointer flex items-center gap-1.5"
					>
						<Star class="w-3.5 h-3.5 fill-amber-500 text-amber-500" />
						<span>{i18n.isBangla ? 'সেবা মূল্যায়ন করুন' : 'Rate Us'}</span>
					</button>

					<button
						type="button"
						onclick={onOpenNewTicket}
						class="px-3.5 py-1.5 rounded-xl bg-[#5B4DFF] hover:bg-indigo-600 text-white text-xs font-bold transition-colors cursor-pointer flex items-center gap-1.5 shadow-xs"
					>
						<Plus class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'নতুন টিকেট' : 'New Ticket'}</span>
					</button>
				</div>
			</div>
		{/if}
	</div>

	<!-- Attachment Preview before Sending -->
	{#if attachmentUrl}
		<div class="px-5 py-2.5 bg-violet-50/70 border-t border-violet-100 flex items-center justify-between">
			<div class="flex items-center gap-2">
				<img
					src={attachmentUrl}
					alt="Preview"
					class="w-10 h-10 object-cover rounded-lg border border-violet-200"
				/>
				<span class="text-xs font-bold text-violet-900">
					{i18n.isBangla ? 'ছবি পাঠানো হবে' : 'Image ready to send'}
				</span>
			</div>
			<button
				type="button"
				onclick={() => (attachmentUrl = null)}
				class="p-1.5 rounded-lg text-rose-500 hover:bg-rose-100 transition-colors cursor-pointer"
				title={i18n.isBangla ? 'মুছুন' : 'Remove'}
			>
				<Trash2 class="w-4 h-4" />
			</button>
		</div>
	{/if}

	<!-- Hidden File Input for Paperclip -->
	<input
		type="file"
		accept="image/*"
		class="hidden"
		bind:this={fileInputRef}
		onchange={handleFileUpload}
	/>

	<!-- Message Input Form -->
	<div class="p-3 bg-white border-t border-slate-100 flex items-end gap-2">
		<!-- Paperclip button -->
		<button
			type="button"
			disabled={isClosed || uploadingImage}
			onclick={() => fileInputRef?.click()}
			class="p-2.5 rounded-xl text-slate-400 hover:text-[#5B4DFF] hover:bg-slate-100 transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed shrink-0"
			title={i18n.isBangla ? 'ছবি বা স্ক্রিনশট সংযুক্ত করুন' : 'Attach screenshot'}
		>
			{#if uploadingImage}
				<div class="w-4 h-4 border-2 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
			{:else}
				<Paperclip class="w-4 h-4" />
			{/if}
		</button>

		<!-- Textarea -->
		<textarea
			bind:value={replyText}
			onkeydown={handleKeydown}
			disabled={isClosed || sending}
			rows="1"
			placeholder={isClosed
				? (i18n.isBangla ? 'এই টিকেটটি বন্ধ করা হয়েছে' : 'This ticket is closed')
				: (i18n.isBangla ? 'একটি মেসেজ লিখুন... (Enter চাপলে পাঠানো হবে)' : 'Write a message... (Enter to send, Shift+Enter for new line)')}
			class="flex-1 p-2.5 max-h-24 min-h-[40px] rounded-xl border border-slate-200 text-xs text-slate-900 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 resize-none disabled:bg-slate-100 disabled:text-slate-400 leading-relaxed font-medium"
		></textarea>

		<!-- Send Button -->
		<Button
			size="sm"
			disabled={isClosed || sending || (!replyText.trim() && !attachmentUrl)}
			onclick={handleSendReply}
			class="h-10 px-4 rounded-xl bg-gradient-to-r from-[#5B4DFF] to-indigo-600 hover:from-indigo-600 hover:to-indigo-700 text-white text-xs font-bold shadow-xs cursor-pointer disabled:opacity-40 shrink-0"
		>
			{#if sending}
				<div class="w-3.5 h-3.5 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
			{:else}
				<Send class="w-3.5 h-3.5" />
			{/if}
		</Button>
	</div>
</div>
