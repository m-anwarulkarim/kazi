<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { AlertCircle, ArrowLeft, Loader2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import CampaignForm, {
		type AdminCampaign,
		type CampaignSubmitPayload,
		type LinkedCouponMeta
	} from '../../_components/CampaignForm.svelte';

	interface CouponItem {
		code: string;
		title_bn?: string;
		applicable_to?: string;
	}

	const campaignId = $derived(page.params.id ?? '');

	let campaign = $state<AdminCampaign | null>(null);
	let linkedCoupon = $state<LinkedCouponMeta | null>(null);
	let loading = $state(true);
	let saving = $state(false);

	onMount(async () => {
		loading = true;
		try {
			const [campRes, couponRes] = await Promise.all([
				api.get<AdminCampaign[]>('/admin/campaigns'),
				api.get<{ coupons: CouponItem[] }>('/promotions/coupons?limit=200&offset=0').catch(() => null)
			]);
			if (campRes.success && Array.isArray(campRes.data)) {
				const found = campRes.data.find((c) => c.id === campaignId) ?? null;
				campaign = found;
				if (found?.coupon_code && couponRes?.success && couponRes.data?.coupons) {
					const upper = found.coupon_code.toUpperCase();
					const match = couponRes.data.coupons.find(
						(cp) => (cp.code || '').toUpperCase() === upper
					);
					if (match) {
						linkedCoupon = {
							title_bn: match.title_bn,
							applicable_to: match.applicable_to
						};
					}
				}
			}
		} catch {
			toast.error('Failed to load campaign.');
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(payload: CampaignSubmitPayload) {
		if (!campaignId) return;
		saving = true;
		try {
			const res = await api.put(`/admin/campaigns/${campaignId}`, payload);
			if (res.success) {
				toast.success('Campaign updated and synced to checkout.');
				await goto('/admin/campaigns');
			} else {
				toast.error(res.error || 'Failed to update campaign.');
			}
		} catch {
			toast.error('Server error while updating campaign.');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Edit Campaign | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400 gap-2 text-xs font-bold">
		<Loader2 class="h-4 w-4 animate-spin" />
		<span>Loading campaign...</span>
	</div>
{:else if !campaign}
	<div class="mx-auto max-w-xl rounded-2xl border border-slate-200 bg-white p-8 text-center space-y-4">
		<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-rose-50 text-rose-600">
			<AlertCircle class="h-6 w-6" />
		</div>
		<div>
			<h1 class="text-lg font-black text-slate-900">Campaign Not Found</h1>
			<p class="mt-1 text-xs text-slate-500">
				The campaign you are trying to edit may have been deleted.
			</p>
		</div>
		<a href="/admin/campaigns">
			<Button variant="outline" class="rounded-xl text-xs font-bold gap-1.5">
				<ArrowLeft class="h-3.5 w-3.5" />
				<span>Back to Campaigns</span>
			</Button>
		</a>
	</div>
{:else}
	<CampaignForm
		mode="edit"
		initial={campaign}
		{linkedCoupon}
		{saving}
		onsubmit={handleUpdate}
	/>
{/if}
