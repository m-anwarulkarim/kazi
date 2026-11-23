<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Star,
		ArrowLeft,
		MessageSquare,
		Loader2,
		LogIn,
		CheckCircle,
		Store,
		ImagePlus,
		X
	} from 'lucide-svelte';
	import type { Review, Order } from '$lib/types';

	interface PendingReview {
		order: Order;
	}

	let myReviews = $state<Review[]>([]);
	let pendingOrders = $state<PendingReview[]>([]);
	let loading = $state(true);
	let activeTab = $state<'pending' | 'done'>('pending');

	let reviewingOrder = $state<Order | null>(null);
	let rating = $state(0);
	let hoverRating = $state(0);
	let comment = $state('');
	let reviewPhotos = $state<File[]>([]);
	let photoPreviews = $state<string[]>([]);
	let submitting = $state(false);

	async function fetchData() {
		loading = true;
		try {
			const [reviewRes, ordersRes] = await Promise.all([
				api.get<{ reviews: Review[]; total: number }>('/reviews/my').catch(() => null),
				api.get<Order[]>('/orders/customer?status=delivered&limit=20').catch(() => null)
			]);

			if (reviewRes?.success && reviewRes.data) {
				myReviews = reviewRes.data.reviews ?? [];
			}

			if (ordersRes?.success && ordersRes.data) {
				const reviewedOrderIds = new Set(myReviews.map((r) => r.order_id));
				pendingOrders = ordersRes.data
					.filter((o) => !reviewedOrderIds.has(o.id))
					.map((order) => ({ order }));
			}
		} catch {
			toast.error(t('failed_to_load_reviews'));
		} finally {
			loading = false;
		}
	}

	function openReviewForm(order: Order) {
		reviewingOrder = order;
		rating = 0;
		hoverRating = 0;
		comment = '';
	}

	function closeReviewForm() {
		reviewingOrder = null;
		rating = 0;
		comment = '';
		photoPreviews.forEach((u) => URL.revokeObjectURL(u));
		reviewPhotos = [];
		photoPreviews = [];
	}

	function handlePhotoSelect(e: Event) {
		const input = e.target as HTMLInputElement;
		if (!input.files) return;
		const files = Array.from(input.files);
		for (const f of files) {
			if (reviewPhotos.length >= 3) {
				toast.error(t('you_can_attach_up_to_3_photos'));
				break;
			}
			if (f.size > 5 * 1024 * 1024) {
				toast.error(i18n.isBangla ? `${f.name} — ৫MB এর বেশি` : `${f.name} exceeds 5MB`);
				continue;
			}
			if (!['image/jpeg', 'image/png', 'image/webp'].includes(f.type)) {
				toast.error(i18n.isBangla ? `${f.name} — শুধু JPEG/PNG/WebP` : `${f.name} — JPEG/PNG/WebP only`);
				continue;
			}
			reviewPhotos = [...reviewPhotos, f];
			photoPreviews = [...photoPreviews, URL.createObjectURL(f)];
		}
		input.value = '';
	}

	function removePhoto(index: number) {
		URL.revokeObjectURL(photoPreviews[index]);
		reviewPhotos = reviewPhotos.filter((_, i) => i !== index);
		photoPreviews = photoPreviews.filter((_, i) => i !== index);
	}

	async function submitReview() {
		if (!reviewingOrder || rating === 0) {
			toast.error(t('please_select_a_star_rating'));
			return;
		}
		submitting = true;
		try {
			const photoUrls: string[] = [];
			for (const file of reviewPhotos) {
				const fd = new FormData();
				fd.append('file', file);
				const upRes = await api.upload<{ url: string }>('/upload?folder=reviews', fd);
				if (upRes.success && upRes.data?.url) {
					photoUrls.push(upRes.data.url);
				}
			}

			const res = await api.post<Review>('/reviews', {
				order_id: reviewingOrder.id,
				merchant_id: reviewingOrder.merchant_id,
				target_type: 'merchant',
				target_id: reviewingOrder.merchant_id,
				rating,
				comment: comment.trim() || undefined,
				photo_urls: photoUrls.length > 0 ? photoUrls : undefined
			});
			if (res.success && res.data) {
				myReviews = [res.data, ...myReviews];
				pendingOrders = pendingOrders.filter((p) => p.order.id !== reviewingOrder!.id);
				toast.success(t('review_submitted_successfully'));
				closeReviewForm();
				activeTab = 'done';
			}
		} catch {
			toast.error(t('failed_to_submit_review'));
		} finally {
			submitting = false;
		}
	}

	function formatDate(iso: string): string {
		return new Date(iso).toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			year: 'numeric',
			month: 'short',
			day: 'numeric'
		});
	}

	onMount(() => {
		if (auth.user) fetchData();
		else loading = false;
	});
</script>

<svelte:head>
	<title>{t('my_reviews')} | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#04110D] dark:bg-slate-950 py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-3xl mx-auto space-y-6">
		<div class="flex items-center gap-3">
			<a href="/">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<Star class="w-5 h-5 text-amber-500 fill-amber-500" />
					{t('my_reviews')}
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{t('manage_your_ratings_and_feedback')}
				</p>
			</div>
		</div>

		{#if !auth.user}
			<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-12 text-center space-y-4">
				<LogIn class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
				<h3 class="font-bold text-slate-700 dark:text-slate-300">
					{t('sign_in_to_view_your_reviews')}
				</h3>
				<a href="/profile">
					<Button class="bg-[#00EB79] hover:bg-indigo-700 text-[#04110D] rounded-xl px-6 text-sm font-bold mt-2">
						{t('sign_in')}
					</Button>
				</a>
			</div>
		{:else if loading}
			<div class="py-20 text-center">
				<Loader2 class="w-8 h-8 text-[#00EB79] animate-spin mx-auto" />
				<p class="text-sm text-slate-500 mt-3">{t('loading_reviews')}</p>
			</div>
		{:else}
			<div class="flex items-center gap-2 text-sm font-semibold">
				<button
					onclick={() => (activeTab = 'pending')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer {activeTab === 'pending' ? 'bg-[#00EB79] text-[#04110D] shadow-xs' : 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800'}"
				>
					{i18n.isBangla ? `রিভিউ দিন (${pendingOrders.length})` : `To Review (${pendingOrders.length})`}
				</button>
				<button
					onclick={() => (activeTab = 'done')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer {activeTab === 'done' ? 'bg-[#00EB79] text-[#04110D] shadow-xs' : 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800'}"
				>
					{i18n.isBangla ? `দেওয়া হয়েছে (${myReviews.length})` : `Submitted (${myReviews.length})`}
				</button>
			</div>

			{#if reviewingOrder}
				<div class="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4" role="dialog">
					<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-6 w-full max-w-md space-y-5">
						<div>
							<h3 class="font-bold text-slate-900 dark:text-white">{t('write_review')}</h3>
							<p class="text-xs text-slate-500 mt-1">
								{t('ref_col_order')} #{reviewingOrder.order_number}
								{#if reviewingOrder.merchant?.business_name}
									— {reviewingOrder.merchant.business_name}
								{/if}
							</p>
						</div>

						<div class="flex items-center justify-center gap-2">
							{#each [1, 2, 3, 4, 5] as star}
								<button
									onclick={() => (rating = star)}
									onmouseenter={() => (hoverRating = star)}
									onmouseleave={() => (hoverRating = 0)}
									class="cursor-pointer transition-transform hover:scale-110"
								>
									<Star
										class="w-10 h-10 {(hoverRating || rating) >= star
											? 'text-amber-400 fill-amber-400'
											: 'text-slate-200 dark:text-slate-700'} transition-colors"
									/>
								</button>
							{/each}
						</div>
						<p class="text-center text-xs text-slate-500">
							{#if i18n.isBangla}
								{#if rating === 1}খুব খারাপ{:else if rating === 2}খারাপ{:else if rating === 3}ঠিক আছে{:else if rating === 4}ভালো{:else if rating === 5}অসাধারণ!{:else}রেটিং দিন{/if}
							{:else}
								{#if rating === 1}Very Bad{:else if rating === 2}Poor{:else if rating === 3}Okay{:else if rating === 4}Good{:else if rating === 5}Excellent!{:else}Tap a star to rate{/if}
							{/if}
						</p>

						<textarea
							bind:value={comment}
							rows={3}
							placeholder={t('share_your_experience_optional')}
							class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-4 py-3 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/30 focus:border-[#00EB79] resize-none"
						></textarea>

						<div class="space-y-2">
							<p class="text-xs font-medium text-slate-500 dark:text-slate-400">
								{t('add_photos_up_to_3')}
							</p>
							<div class="flex gap-2 flex-wrap">
								{#each photoPreviews as preview, i}
									<div class="relative w-16 h-16 rounded-xl overflow-hidden border border-slate-200 dark:border-slate-700">
										<img src={preview} alt="Review photo" class="w-full h-full object-cover" />
										<button
											onclick={() => removePhoto(i)}
											class="absolute top-0.5 right-0.5 w-5 h-5 bg-red-500 text-white rounded-full flex items-center justify-center"
										>
											<X class="w-3 h-3" />
										</button>
									</div>
								{/each}
								{#if reviewPhotos.length < 3}
									<label class="w-16 h-16 rounded-xl border-2 border-dashed border-slate-300 dark:border-slate-600 flex items-center justify-center cursor-pointer hover:border-[#00EB79] hover:bg-slate-50 dark:hover:bg-slate-800 transition">
										<ImagePlus class="w-5 h-5 text-slate-400" />
										<input type="file" accept="image/jpeg,image/png,image/webp" multiple class="hidden" onchange={handlePhotoSelect} />
									</label>
								{/if}
							</div>
						</div>

						<div class="flex gap-3">
							<Button onclick={closeReviewForm} variant="outline" class="flex-1 rounded-xl border-slate-200 dark:border-slate-700">
								{t('cancel')}
							</Button>
							<Button
								onclick={submitReview}
								disabled={rating === 0 || submitting}
								class="flex-1 rounded-xl bg-[#00EB79] hover:bg-indigo-700 text-[#04110D] font-bold"
							>
								{#if submitting}
									<Loader2 class="w-4 h-4 animate-spin mr-1" />
								{/if}
								{t('submit')}
							</Button>
						</div>
					</div>
				</div>
			{/if}

			{#if activeTab === 'pending'}
				{#if pendingOrders.length === 0}
					<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-12 text-center space-y-3">
						<CheckCircle class="w-12 h-12 text-emerald-400 mx-auto" />
						<h3 class="font-bold text-slate-700 dark:text-slate-300">
							{t('all_delivered_orders_reviewed')}
						</h3>
						<p class="text-xs text-slate-400">
							{t('new_deliveries_will_appear_here_once_completed')}
						</p>
					</div>
				{:else}
					<div class="space-y-3">
						{#each pendingOrders as { order }}
							<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 p-4 flex items-center justify-between gap-4 hover:shadow-sm transition-shadow">
								<div class="min-w-0">
									<div class="flex items-center gap-2 mb-1">
										<Store class="w-4 h-4 text-slate-400 shrink-0" />
										<span class="font-bold text-sm text-slate-900 dark:text-white truncate">
											{order.merchant?.business_name || (t('restaurant'))}
										</span>
									</div>
									<p class="text-xs text-slate-500">{t('ref_col_order')} #{order.order_number}</p>
									<p class="text-[11px] text-slate-400 mt-0.5">{formatDate(order.created_at)}</p>
								</div>
								<Button
									onclick={() => openReviewForm(order)}
									size="sm"
									class="shrink-0 bg-amber-500 hover:bg-amber-600 text-white rounded-xl text-xs font-bold px-4"
								>
									<Star class="w-3.5 h-3.5 mr-1" />
									{t('rate_order')}
								</Button>
							</div>
						{/each}
					</div>
				{/if}
			{/if}

			{#if activeTab === 'done'}
				{#if myReviews.length === 0}
					<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-12 text-center space-y-3">
						<MessageSquare class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
						<h3 class="font-bold text-slate-700 dark:text-slate-300">
							{t('no_reviews_submitted_yet')}
						</h3>
						<p class="text-xs text-slate-400">
							{t('leave_a_review_after_receiving_an_order')}
						</p>
					</div>
				{:else}
					<div class="space-y-3">
						{#each myReviews as review}
							<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 p-4 space-y-2">
								<div class="flex items-center justify-between">
									<div class="flex items-center gap-1">
										{#each [1, 2, 3, 4, 5] as star}
											<Star
												class="w-4 h-4 {review.rating >= star
													? 'text-amber-400 fill-amber-400'
													: 'text-slate-200 dark:text-slate-700'}"
											/>
										{/each}
									</div>
									<span class="text-[11px] text-slate-400">{formatDate(review.created_at)}</span>
								</div>
								{#if review.comment}
									<p class="text-sm text-slate-700 dark:text-slate-300">{review.comment}</p>
								{/if}
								<p class="text-[11px] text-slate-400">
									{t('ref_col_order')} #{review.order_id.slice(0, 8)}...
									{#if review.is_verified}
										<span class="inline-flex items-center gap-0.5 ml-2 text-emerald-600 dark:text-emerald-400">
											<CheckCircle class="w-3 h-3" /> {t('verified')}
										</span>
									{/if}
								</p>
							</div>
						{/each}
					</div>
				{/if}
			{/if}
		{/if}
	</div>
</div>
