<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Tag, ArrowLeft, Trash2, Loader2 } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import PromoForm from '../../_components/PromoForm.svelte';
	import {
		defaultPromoForm,
		toLocalDatetimeInput,
		type PromoFormState,
		type Promotion
	} from '../../_lib/promotions';

	const isBn = $derived(i18n.isBangla);
	const promoId = $derived(page.params.id);

	let loading = $state(true);
	let saving = $state(false);
	let deleting = $state(false);
	let form = $state<PromoFormState>(defaultPromoForm());
	let originalPromo = $state<Promotion | null>(null);

	async function loadPromotion() {
		loading = true;
		try {
			// Try single promotion endpoint, fall back to list lookup
			let promo: Promotion | null = null;
			try {
				const singleRes = await api.get<Promotion>(`/restaurants/my/promotions/${promoId}`);
				if (singleRes.success && singleRes.data) {
					promo = singleRes.data;
				}
			} catch {}

			if (!promo) {
				const listRes = await api.get<Promotion[]>('/restaurants/my/promotions');
				if (listRes.success && Array.isArray(listRes.data)) {
					promo = listRes.data.find((p) => p.id === promoId) || null;
				}
			}

			if (!promo) {
				toast.error(isBn ? 'প্রমোশন পাওয়া যায়নি' : 'Promotion not found');
				goto('/merchant/promotions');
				return;
			}

			originalPromo = promo;
			form = {
				title: promo.title,
				promo_type: promo.promo_type,
				discount_value: promo.discount_value,
				min_order_bdt: Math.round((promo.min_order || 0) / 100),
				max_discount_bdt: promo.max_discount ? Math.round(promo.max_discount / 100) : null,
				usage_limit: promo.usage_limit,
				applies_to: promo.applies_to || 'all',
				starts_at: toLocalDatetimeInput(new Date(promo.starts_at)),
				ends_at: toLocalDatetimeInput(new Date(promo.ends_at))
			};
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'লোড করতে ব্যর্থ' : 'Failed to load promotion'));
			goto('/merchant/promotions');
		} finally {
			loading = false;
		}
	}

	async function handleUpdate(e: SubmitEvent) {
		e.preventDefault();
		const title = form.title.trim();
		if (!title) {
			toast.error(isBn ? 'প্রমোশনের নাম দিন' : 'Please enter a promotion title');
			return;
		}
		if (!form.starts_at || !form.ends_at) {
			toast.error(isBn ? 'শুরু ও শেষের সময় নির্ধারণ করুন' : 'Please provide start and end dates');
			return;
		}
		const startMs = new Date(form.starts_at).getTime();
		const endMs = new Date(form.ends_at).getTime();
		if (endMs <= startMs) {
			toast.error(isBn ? 'শেষের সময় অবশ্যই শুরুর সময়ের পরে হতে হবে' : 'End date must be after start date');
			return;
		}

		saving = true;
		try {
			const payload = {
				title,
				promo_type: form.promo_type,
				discount_value: Math.max(1, Math.round(Number(form.discount_value) || 1)),
				min_order: Math.max(0, Math.round((Number(form.min_order_bdt) || 0) * 100)),
				max_discount: form.max_discount_bdt ? Math.round(Number(form.max_discount_bdt) * 100) : null,
				usage_limit: form.usage_limit ? Number(form.usage_limit) : null,
				applies_to: form.applies_to || 'all',
				starts_at: new Date(form.starts_at).toISOString(),
				ends_at: new Date(form.ends_at).toISOString()
			};

			const res = await api.put<any>(`/restaurants/my/promotions/${promoId}`, payload);
			if (res.success) {
				toast.success(isBn ? 'প্রমোশন সফলভাবে আপডেট হয়েছে!' : 'Promotion updated successfully!');
				goto('/merchant/promotions');
			} else {
				toast.error(res.error || res.message || (isBn ? 'আপডেট ব্যর্থ হয়েছে' : 'Failed to update promotion'));
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'সমস্যা হয়েছে' : 'An error occurred'));
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!confirm(isBn ? 'আপনি কি নিশ্চিতভাবে এই প্রমোশনটি মুছে ফেলতে চান?' : 'Are you sure you want to delete this promotion?')) {
			return;
		}
		deleting = true;
		try {
			const res = await api.delete(`/restaurants/my/promotions/${promoId}`);
			if (res.success) {
				toast.success(isBn ? 'প্রমোশন মুছে ফেলা হয়েছে' : 'Promotion deleted successfully');
				goto('/merchant/promotions');
			} else {
				toast.error(res.error || (isBn ? 'মুছে ফেলা যায়নি' : 'Failed to delete'));
			}
		} catch {
			toast.error(isBn ? 'মুছে ফেলা যায়নি' : 'Failed to delete');
		} finally {
			deleting = false;
		}
	}

	onMount(loadPromotion);
</script>

<svelte:head>
	<title>{isBn ? 'প্রমোশন সম্পাদনা করুন' : 'Edit Promotion'} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto pb-12">
	<!-- Page Header with Back Button and Delete Button -->
	<div class="flex items-center justify-between flex-wrap gap-4 pb-4 border-b border-slate-200/80">
		<div class="flex items-center gap-3">
			<a
				href="/merchant/promotions"
				class="w-10 h-10 rounded-2xl bg-white border border-slate-200 text-slate-700 hover:bg-slate-50 flex items-center justify-center transition-all shadow-2xs"
				title={isBn ? 'প্রমোশন তালিকায় ফিরুন' : 'Back to Promotions'}
			>
				<ArrowLeft class="w-5 h-5" />
			</a>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
					<Tag class="w-6 h-6 text-[#5B4DFF]" />
					<span>{isBn ? 'প্রমোশন সম্পাদনা করুন' : 'Edit Promotion'}</span>
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">
					{originalPromo?.title ? `"${originalPromo.title}" ${isBn ? 'এর শর্ত ও সময়সূচি পরিবর্তন করুন' : 'campaign details'}` : ''}
				</p>
			</div>
		</div>

		<Button
			type="button"
			variant="outline"
			onclick={handleDelete}
			disabled={deleting}
			class="rounded-2xl border-rose-200 text-rose-600 hover:bg-rose-50 hover:text-rose-700 h-10 px-4 text-xs font-bold gap-1.5 cursor-pointer"
		>
			<Trash2 class="w-4 h-4" />
			<span>{isBn ? 'প্রমোশন মুছুন' : 'Delete Promotion'}</span>
		</Button>
	</div>

	{#if loading}
		<div class="py-24 text-center bg-white rounded-3xl border border-slate-200/80 shadow-xs">
			<Loader2 class="w-8 h-8 text-[#5B4DFF] animate-spin mx-auto mb-3" />
			<p class="text-xs font-bold text-slate-500">{isBn ? 'প্রমোশন লোড হচ্ছে…' : 'Loading promotion details…'}</p>
		</div>
	{:else}
		<!-- Form & Live Preview Component -->
		<PromoForm bind:form {saving} onSubmit={handleUpdate} isEditing={true} />
	{/if}
</div>
