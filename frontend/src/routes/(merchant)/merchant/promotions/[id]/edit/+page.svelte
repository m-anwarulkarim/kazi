<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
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
				toast.error(t('promotion_not_found'));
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
			toast.error(err?.message || (t('failed_to_load_promotion')));
			goto('/merchant/promotions');
		} finally {
			loading = false;
		}
	}

	async function handleUpdate(e: SubmitEvent) {
		e.preventDefault();
		const title = form.title.trim();
		if (!title) {
			toast.error(t('please_enter_a_promotion_title'));
			return;
		}
		if (!form.starts_at || !form.ends_at) {
			toast.error(t('please_provide_start_and_end_dates'));
			return;
		}
		const startMs = new Date(form.starts_at).getTime();
		const endMs = new Date(form.ends_at).getTime();
		if (endMs <= startMs) {
			toast.error(t('end_date_must_be_after_start_date'));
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
				toast.success(t('promotion_updated_successfully'));
				goto('/merchant/promotions');
			} else {
				toast.error(res.error || res.message || (t('failed_to_update_promotion')));
			}
		} catch (err: any) {
			toast.error(err?.message || (t('an_error_occurred')));
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!confirm(t('are_you_sure_you_want_to_delete_this_promotion'))) {
			return;
		}
		deleting = true;
		try {
			const res = await api.delete(`/restaurants/my/promotions/${promoId}`);
			if (res.success) {
				toast.success(t('promotion_deleted_successfully'));
				goto('/merchant/promotions');
			} else {
				toast.error(res.error || (t('failed_to_delete')));
			}
		} catch {
			toast.error(t('failed_to_delete'));
		} finally {
			deleting = false;
		}
	}

	onMount(loadPromotion);
</script>

<svelte:head>
	<title>{t('edit_promotion')} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto pb-12">
	<!-- Page Header with Back Button and Delete Button -->
	<div class="flex items-center justify-between flex-wrap gap-4 pb-4 border-b border-border/80">
		<div class="flex items-center gap-3">
			<a
				href="/merchant/promotions"
				class="w-10 h-10 rounded-2xl bg-background border border-border text-foreground hover:bg-muted flex items-center justify-center transition-all shadow-2xs"
				title={t('back_to_promotions')}
			>
				<ArrowLeft class="w-5 h-5" />
			</a>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight flex items-center gap-2">
					<Tag class="w-6 h-6 text-primary" />
					<span>{t('edit_promotion')}</span>
				</h1>
				<p class="text-xs text-muted-foreground mt-0.5">
					{originalPromo?.title ? `"${originalPromo.title}" ${t('campaign_details')}` : ''}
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
			<span>{t('delete_promotion')}</span>
		</Button>
	</div>

	{#if loading}
		<div class="py-24 text-center bg-background rounded-3xl border border-border/80 shadow-xs">
			<Loader2 class="w-8 h-8 text-primary animate-spin mx-auto mb-3" />
			<p class="text-xs font-bold text-muted-foreground">{t('loading_promotion_details')}</p>
		</div>
	{:else}
		<!-- Form & Live Preview Component -->
		<PromoForm bind:form {saving} onSubmit={handleUpdate} isEditing={true} />
	{/if}
</div>
