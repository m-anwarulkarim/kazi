<!--
  Dine-in review page: a customer leaves feedback after a completed reservation.
  Reached from the "Rate your visit" button on the My Bookings tab.
  Posts to /dine-in/reservations/{id}/review.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Star, UtensilsCrossed, Users, Sparkles, ArrowLeft,
		Loader2, CheckCircle2, ChefHat, Heart, Sofa,
		MessageSquare, Send, Frown, Meh, Smile, Laugh, Award
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let resId = $derived(page.params.id ?? '');

	// State
	let loading = $state(true);
	let reservation = $state<any>(null);
	let notFound = $state(false);
	let submitting = $state(false);
	let submitted = $state(false);

	// Rating state
	let overallRating = $state(0);
	let foodRating = $state(0);
	let serviceRating = $state(0);
	let ambienceRating = $state(0);
	let comment = $state('');

	// Hover states
	let overallHover = $state(0);
	let foodHover = $state(0);
	let serviceHover = $state(0);
	let ambienceHover = $state(0);

	const ratingLabels: Record<number, { en: string; bn: string }> = {
		1: { en: 'Poor', bn: 'খারাপ' },
		2: { en: 'Below Average', bn: 'গড়ের নিচে' },
		3: { en: 'Average', bn: 'মোটামুটি' },
		4: { en: 'Good', bn: 'ভালো' },
		5: { en: 'Excellent', bn: 'চমৎকার' }
	};

	const ratingIcons: Record<number, any> = {
		1: Frown, 2: Meh, 3: Smile, 4: Laugh, 5: Award
	};

	async function loadReservation() {
		if (!auth.isLoggedIn) {
			goto(`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`);
			return;
		}
		loading = true;
		try {
			const res = await api.get<any[]>('/dine-in/reservations');
			if (res.success && res.data) {
				reservation = res.data.find((r: any) => r.id === resId && r.status === 'completed');
				if (!reservation) notFound = true;
			} else {
				notFound = true;
			}
		} catch {
			notFound = true;
		} finally {
			loading = false;
		}
	}

	async function submitReview() {
		if (overallRating < 1) {
			toast.error(isBn ? 'সামগ্রিক রেটিং দিন' : 'Please give an overall rating');
			return;
		}
		submitting = true;
		try {
			const body: any = {
				rating: overallRating,
				comment: comment.trim() || undefined
			};
			if (foodRating > 0) body.food_rating = foodRating;
			if (serviceRating > 0) body.service_rating = serviceRating;
			if (ambienceRating > 0) body.ambience_rating = ambienceRating;

			const res = await api.post(`/dine-in/reservations/${resId}/review`, body);
			if (res.success) {
				submitted = true;
				toast.success(isBn ? 'ধন্যবাদ! আপনার রিভিউ সেভ হয়েছে' : 'Thank you! Your review has been saved');
			} else {
				toast.error(res.error || (isBn ? 'রিভিউ দেওয়া যায়নি' : 'Could not submit review'));
			}
		} catch (e) {
			if (e instanceof ApiError && e.status === 409) {
				toast.error(isBn ? 'আপনি ইতিমধ্যে রিভিউ দিয়েছেন' : 'You have already reviewed this visit');
				submitted = true;
			} else {
				toast.error(e instanceof ApiError ? e.message : isBn ? 'কিছু একটা সমস্যা হয়েছে' : 'Something went wrong');
			}
		} finally {
			submitting = false;
		}
	}

	function fmtDate(iso: string) {
		return new Date(iso).toLocaleString(isBn ? 'bn-BD' : 'en-US', { dateStyle: 'medium', timeStyle: 'short' });
	}

	onMount(loadReservation);
</script>

<svelte:head>
	<title>{isBn ? 'রিভিউ দিন' : 'Leave a Review'} — KAZI</title>
</svelte:head>

<div class="min-h-screen bg-gradient-to-b from-slate-50 via-white to-slate-50 dark:from-slate-950 dark:via-slate-950 dark:to-slate-900">
	<div class="max-w-lg mx-auto pb-8">

		{#if loading}
			<div class="animate-pulse">
				<div class="h-32 bg-gradient-to-br from-slate-200 to-slate-300 dark:from-slate-800 dark:to-slate-700"></div>
				<div class="px-4 py-6 space-y-4">
					<div class="h-20 rounded-3xl bg-slate-100 dark:bg-slate-900"></div>
					<div class="h-32 rounded-3xl bg-slate-100 dark:bg-slate-900"></div>
				</div>
			</div>
		{:else if notFound || !reservation}
			<div class="px-4 py-20 text-center">
				<div class="w-20 h-20 mx-auto rounded-3xl bg-slate-100 dark:bg-slate-900 flex items-center justify-center mb-4">
					<Star class="w-10 h-10 text-slate-300 dark:text-slate-600" />
				</div>
				<h2 class="text-lg font-black text-slate-900 dark:text-white mb-1">
					{isBn ? 'রিজার্ভেশন পাওয়া যায়নি' : 'Reservation Not Found'}
				</h2>
				<p class="text-sm text-slate-500 max-w-xs mx-auto mb-4">
					{isBn ? 'শুধুমাত্র সম্পন্ন হওয়া রিজার্ভেশনে রিভিউ দেওয়া যায়' : 'You can only review completed reservations'}
				</p>
				<Button onclick={() => goto('/dine-in')} class="rounded-xl bg-[#00EB79] text-[#04110D] font-bold cursor-pointer gap-1">
					<ArrowLeft class="w-4 h-4" /> {isBn ? 'ফিরে যান' : 'Go Back'}
				</Button>
			</div>
		{:else if submitted}
			<!-- Success State -->
			<div class="px-4 py-20 text-center">
				<div class="w-24 h-24 mx-auto rounded-3xl bg-gradient-to-br from-emerald-50 to-teal-50 dark:from-emerald-950/30 dark:to-teal-950/30 flex items-center justify-center mb-5 border border-emerald-100 dark:border-emerald-800">
					<CheckCircle2 class="w-12 h-12 text-emerald-500" />
				</div>
				<h2 class="text-xl font-black text-slate-900 dark:text-white mb-2">
					{isBn ? 'ধন্যবাদ!' : 'Thank You!'}
				</h2>
				<p class="text-sm text-slate-500 max-w-xs mx-auto mb-6">
					{isBn ? 'আপনার মতামত রেস্টুরেন্টকে আরও ভালো হতে সাহায্য করবে' : 'Your feedback helps the restaurant improve'}
				</p>
				<Button onclick={() => goto('/dine-in')} class="rounded-xl bg-[#00EB79] text-[#04110D] font-bold cursor-pointer gap-1 h-11 px-6">
					{isBn ? 'ডাইন-ইনে ফিরুন' : 'Back to Dine-In'}
				</Button>
			</div>
		{:else}
			<!-- ═══ Header ═══ -->
			<div class="relative overflow-hidden bg-gradient-to-br from-amber-600 via-orange-500 to-rose-500">
				<div class="absolute inset-0 opacity-10">
					<div class="absolute -top-10 -right-10 w-60 h-60 rounded-full bg-yellow-300 blur-[80px]"></div>
				</div>
				<div class="absolute inset-0 opacity-[0.03]"
					style="background-image: radial-gradient(circle, white 1px, transparent 1px); background-size: 20px 20px;">
				</div>
				<div class="relative px-4 pt-5 pb-6">
					<div class="flex items-center gap-3 mb-4">
						<button onclick={() => goto('/dine-in')} class="w-10 h-10 rounded-xl bg-white/10 backdrop-blur-sm flex items-center justify-center cursor-pointer hover:bg-white/20 transition-colors">
							<ArrowLeft class="w-5 h-5 text-white" />
						</button>
						<div>
							<h1 class="text-lg font-black text-white">
								{isBn ? 'আপনার অভিজ্ঞতা কেমন ছিল?' : 'How was your experience?'}
							</h1>
							<p class="text-xs text-white/60 mt-0.5">{reservation.merchant_name}</p>
						</div>
					</div>

					<!-- Visit summary -->
					<div class="flex gap-3 text-white/60 text-xs">
						<span class="flex items-center gap-1"><Users class="w-3 h-3" /> {reservation.party_size} {isBn ? 'জন' : 'guests'}</span>
						<span class="flex items-center gap-1"><Star class="w-3 h-3" /> {fmtDate(reservation.reservation_time)}</span>
					</div>
				</div>
			</div>

			<div class="px-4 py-5 space-y-5">
				<!-- ═══ Overall Rating ═══ -->
				<div class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 text-center shadow-sm">
					<h3 class="text-sm font-extrabold text-slate-900 dark:text-white mb-1">
						{isBn ? 'সামগ্রিক রেটিং' : 'Overall Rating'}
					</h3>
					<p class="text-xs text-slate-400 mb-4">
						{isBn ? 'আপনার সম্পূর্ণ অভিজ্ঞতা কেমন ছিল?' : 'How was your overall experience?'}
					</p>

					<!-- Stars -->
					<div class="flex items-center justify-center gap-2 mb-3">
						{#each [1, 2, 3, 4, 5] as n}
							<button
								onclick={() => (overallRating = n)}
								onmouseenter={() => (overallHover = n)}
								onmouseleave={() => (overallHover = 0)}
								class="cursor-pointer transition-transform duration-150 hover:scale-125 active:scale-95"
							>
								<Star class="w-10 h-10 {n <= (overallHover || overallRating) ? 'fill-amber-400 text-amber-400' : 'text-slate-200 dark:text-slate-700'} transition-colors duration-150" />
							</button>
						{/each}
					</div>

					<!-- Rating label -->
					{#if overallRating > 0}
						{@const RatingIcon = ratingIcons[overallRating] || Smile}
						<div class="flex items-center justify-center gap-2">
							<RatingIcon class="w-6 h-6 text-amber-500" />
							<span class="text-sm font-bold text-slate-600 dark:text-slate-300">
								{isBn ? ratingLabels[overallRating].bn : ratingLabels[overallRating].en}
							</span>
						</div>
					{/if}
				</div>

				<!-- ═══ Detailed Ratings ═══ -->
				<div class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 shadow-sm">
					<h3 class="text-sm font-extrabold text-slate-900 dark:text-white mb-4 flex items-center gap-1.5">
						<Sparkles class="w-4 h-4 text-amber-500" />
						{isBn ? 'বিস্তারিত রেটিং' : 'Detailed Ratings'}
						<span class="text-[10px] font-normal text-slate-400 ml-1">({isBn ? 'ঐচ্ছিক' : 'optional'})</span>
					</h3>

					<div class="space-y-5">
						<!-- Food -->
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2.5">
								<div class="w-9 h-9 rounded-xl bg-orange-50 dark:bg-orange-950/30 flex items-center justify-center">
									<ChefHat class="w-4.5 h-4.5 text-orange-500" />
								</div>
								<div>
									<span class="text-sm font-bold text-slate-900 dark:text-white">{isBn ? 'খাবার' : 'Food'}</span>
									{#if foodRating > 0}
										<div class="text-[10px] text-slate-400">{isBn ? ratingLabels[foodRating].bn : ratingLabels[foodRating].en}</div>
									{/if}
								</div>
							</div>
							<div class="flex items-center gap-1">
								{#each [1, 2, 3, 4, 5] as n}
									<button
										onclick={() => (foodRating = foodRating === n ? 0 : n)}
										onmouseenter={() => (foodHover = n)}
										onmouseleave={() => (foodHover = 0)}
										class="cursor-pointer"
									>
										<Star class="w-6 h-6 {n <= (foodHover || foodRating) ? 'fill-amber-400 text-amber-400' : 'text-slate-200 dark:text-slate-700'} transition-colors duration-100" />
									</button>
								{/each}
							</div>
						</div>

						<!-- Service -->
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2.5">
								<div class="w-9 h-9 rounded-xl bg-blue-50 dark:bg-blue-950/30 flex items-center justify-center">
									<Heart class="w-4.5 h-4.5 text-blue-500" />
								</div>
								<div>
									<span class="text-sm font-bold text-slate-900 dark:text-white">{isBn ? 'সেবা' : 'Service'}</span>
									{#if serviceRating > 0}
										<div class="text-[10px] text-slate-400">{isBn ? ratingLabels[serviceRating].bn : ratingLabels[serviceRating].en}</div>
									{/if}
								</div>
							</div>
							<div class="flex items-center gap-1">
								{#each [1, 2, 3, 4, 5] as n}
									<button
										onclick={() => (serviceRating = serviceRating === n ? 0 : n)}
										onmouseenter={() => (serviceHover = n)}
										onmouseleave={() => (serviceHover = 0)}
										class="cursor-pointer"
									>
										<Star class="w-6 h-6 {n <= (serviceHover || serviceRating) ? 'fill-amber-400 text-amber-400' : 'text-slate-200 dark:text-slate-700'} transition-colors duration-100" />
									</button>
								{/each}
							</div>
						</div>

						<!-- Ambience -->
						<div class="flex items-center justify-between">
							<div class="flex items-center gap-2.5">
								<div class="w-9 h-9 rounded-xl bg-purple-50 dark:bg-purple-950/30 flex items-center justify-center">
									<Sofa class="w-4.5 h-4.5 text-purple-500" />
								</div>
								<div>
									<span class="text-sm font-bold text-slate-900 dark:text-white">{isBn ? 'পরিবেশ' : 'Ambience'}</span>
									{#if ambienceRating > 0}
										<div class="text-[10px] text-slate-400">{isBn ? ratingLabels[ambienceRating].bn : ratingLabels[ambienceRating].en}</div>
									{/if}
								</div>
							</div>
							<div class="flex items-center gap-1">
								{#each [1, 2, 3, 4, 5] as n}
									<button
										onclick={() => (ambienceRating = ambienceRating === n ? 0 : n)}
										onmouseenter={() => (ambienceHover = n)}
										onmouseleave={() => (ambienceHover = 0)}
										class="cursor-pointer"
									>
										<Star class="w-6 h-6 {n <= (ambienceHover || ambienceRating) ? 'fill-amber-400 text-amber-400' : 'text-slate-200 dark:text-slate-700'} transition-colors duration-100" />
									</button>
								{/each}
							</div>
						</div>
					</div>
				</div>

				<!-- ═══ Comment ═══ -->
				<div class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 shadow-sm">
					<label class="text-sm font-extrabold text-slate-900 dark:text-white flex items-center gap-1.5 mb-3">
						<MessageSquare class="w-4 h-4 text-slate-400" />
						{isBn ? 'আপনার মন্তব্য' : 'Your Comment'}
						<span class="text-[10px] font-normal text-slate-400 ml-1">({isBn ? 'ঐচ্ছিক' : 'optional'})</span>
					</label>
					<textarea
						bind:value={comment}
						placeholder={isBn ? 'খাবার কেমন ছিল? সেবা? কোনো পরামর্শ?' : 'How was the food? Service? Any suggestions?'}
						rows="3"
						class="w-full rounded-2xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-4 py-3 text-sm resize-none focus:outline-none focus:ring-2 focus:ring-[#00EB79]/30 focus:border-[#00EB79] transition-all"
					></textarea>
					<div class="text-right mt-1">
						<span class="text-[10px] text-slate-400">{comment.length}/500</span>
					</div>
				</div>

				<!-- ═══ Submit Button ═══ -->
				<Button
					onclick={submitReview}
					disabled={submitting || overallRating < 1}
					class="w-full h-13 rounded-2xl bg-gradient-to-r from-amber-500 to-orange-500 hover:from-amber-600 hover:to-orange-600 text-white font-extrabold text-sm gap-2 cursor-pointer shadow-lg shadow-amber-500/20 disabled:opacity-50 disabled:shadow-none transition-all duration-200"
				>
					{#if submitting}
						<Loader2 class="w-5 h-5 animate-spin" />
						{isBn ? 'পাঠানো হচ্ছে...' : 'Submitting...'}
					{:else}
						<Send class="w-5 h-5" />
						{isBn ? 'রিভিউ দিন' : 'Submit Review'}
					{/if}
				</Button>
			</div>
		{/if}
	</div>
</div>
