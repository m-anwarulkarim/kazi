<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Tag, ArrowLeft } from 'lucide-svelte';
	import PromoForm from '../_components/PromoForm.svelte';
	import { defaultPromoForm, type PromoFormState } from '../_lib/promotions';

	const isBn = $derived(i18n.isBangla);
	let form = $state<PromoFormState>(defaultPromoForm());
	let saving = $state(false);

	async function handleSubmit(e: SubmitEvent) {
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

			const res = await api.post<any>('/restaurants/my/promotions', payload);
			if (res.success) {
				toast.success(t('promotion_created_successfully'));
				goto('/merchant/promotions');
			} else {
				toast.error(res.error || res.message || (t('failed_to_save_promotion')));
			}
		} catch (err: any) {
			toast.error(err?.message || (t('an_error_occurred')));
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{t('create_new_promotion')} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto pb-12">
	<!-- Page Header with Back Button -->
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
					<span>{t('create_new_promotion')}</span>
				</h1>
				<p class="text-xs text-muted-foreground mt-0.5">
					{t('set_up_discount_campaigns_to_boost_sales_and_attra')}
				</p>
			</div>
		</div>
	</div>

	<!-- Form & Live Preview Component -->
	<PromoForm bind:form {saving} onSubmit={handleSubmit} isEditing={false} />
</div>
