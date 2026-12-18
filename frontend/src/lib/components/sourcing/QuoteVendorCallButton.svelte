<script lang="ts">
	import { Phone, PhoneCall } from '@lucide/svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';

	let {
		mode = 'admin_to_vendor',
		orderId,
		orderCode,
		merchantId = '',
		assignedAgentId = '',
		assignedAgentName = '',
		vendorName = '',
		vendorPhone = ''
	}: {
		mode?: 'admin_to_vendor' | 'vendor_to_agent';
		orderId: string;
		orderCode: string;
		merchantId?: string | null;
		assignedAgentId?: string | null;
		assignedAgentName?: string;
		vendorName?: string;
		vendorPhone?: string;
	} = $props();

	let calling = $state(false);

	const canCallLiveKit = $derived(
		mode === 'admin_to_vendor' ? Boolean(merchantId) : Boolean(assignedAgentId || orderId)
	);

	async function initiateScopedCall() {
		if (callStore.callState !== 'idle' || calling) return;
		calling = true;
		try {
			if (mode === 'admin_to_vendor') {
				if (merchantId) {
					await callStore.startCall({
						caller_name: auth.user?.full_name || 'KAZI Quote Agent',
						caller_phone: auth.user?.phone || '',
						caller_role: 'admin',
						target_type: 'merchant',
						target_merchant_id: merchantId,
						target_name: vendorName || `Vendor · ${orderCode}`,
						order_id: orderId,
						order_ref: orderCode,
						topic: `Quotation ${orderCode}`
					});
					return;
				}
				if (vendorPhone) {
					window.open(`tel:${vendorPhone}`, '_self');
					return;
				}
				toast.info('No linked merchant store or phone number on this quotation yet.');
			} else {
				await callStore.startCall({
					caller_name: auth.user?.full_name || vendorName || 'Merchant',
					caller_phone: auth.user?.phone || '',
					caller_role: 'merchant',
					target_type: 'admin',
					target_user_id: assignedAgentId || undefined,
					target_name: assignedAgentName || 'KAZI Quote Agent',
					order_id: orderId,
					order_ref: orderCode,
					topic: `Quotation ${orderCode}`
				});
			}
		} catch (e: any) {
			toast.error(e?.message || 'Unable to start scoped call');
		} finally {
			calling = false;
		}
	}
</script>

{#if mode === 'admin_to_vendor'}
	<div class="inline-flex items-center gap-1.5">
		<Button
			type="button"
			size="sm"
			onclick={initiateScopedCall}
			disabled={callStore.callState !== 'idle' || calling || (!canCallLiveKit && !vendorPhone)}
			class="h-8 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white px-3 text-xs font-bold shadow-xs cursor-pointer gap-1.5"
			title="Strictly scoped 1-to-1 call between assigned Quote Agent and this Vendor"
		>
			<PhoneCall class="h-3.5 w-3.5" />
			<span>Call Vendor</span>
		</Button>
		{#if vendorPhone && merchantId}
			<Button
				variant="outline"
				size="sm"
				href="tel:{vendorPhone}"
				class="h-8 gap-1 rounded-xl border-emerald-200 dark:border-emerald-800 px-2.5 text-[11px] font-bold text-emerald-700 dark:text-emerald-300 hover:bg-emerald-50 dark:hover:bg-emerald-950/50"
				title="Direct fallback phone dial"
			>
				<Phone class="h-3 w-3" />
				<span>SIM</span>
			</Button>
		{/if}
	</div>
{:else}
	<Button
		type="button"
		size="sm"
		onclick={initiateScopedCall}
		disabled={callStore.callState !== 'idle' || calling}
		class="h-8 rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white px-3 text-xs font-bold shadow-xs cursor-pointer gap-1.5"
		title="Scoped 1-to-1 call with your assigned KAZI Quote Agent"
	>
		<PhoneCall class="h-3.5 w-3.5" />
		<span>Call Quote Agent</span>
	</Button>
{/if}
