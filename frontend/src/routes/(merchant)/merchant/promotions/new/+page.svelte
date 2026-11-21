<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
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

			const res = await api.post<any>('/restaurants/my/promotions', payload);
			if (res.success) {
				toast.success(isBn ? 'নতুন প্রমোশন সফলভাবে তৈরি হয়েছে!' : 'Promotion created successfully!');
				goto('/merchant/promotions');
			} else {
				toast.error(res.error || res.message || (isBn ? 'সংরক্ষণ ব্যর্থ হয়েছে' : 'Failed to save promotion'));
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'সমস্যা হয়েছে' : 'An error occurred'));
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'নতুন প্রমোশন তৈরি করুন' : 'Create New Promotion'} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto pb-12">
	<!-- Page Header with Back Button -->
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
					<span>{isBn ? 'নতুন প্রমোশন তৈরি করুন' : 'Create New Promotion'}</span>
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">
					{isBn
						? 'ডিসকাউন্ট ও স্পেশাল অফার তৈরি করে গ্রাহকদের আকর্ষণ করুন ও বিক্রি বাড়ান'
						: 'Set up discount campaigns to boost sales and attract customers'}
				</p>
			</div>
		</div>
	</div>

	<!-- Form & Live Preview Component -->
	<PromoForm bind:form {saving} onSubmit={handleSubmit} isEditing={false} />
</div>
