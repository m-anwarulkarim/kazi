<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { ArrowLeft, CheckCircle2, Loader2, Wallet } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api, formatApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Card from '$lib/components/ui/card/index.js';
	import * as AlertDialog from '$lib/components/ui/alert-dialog/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { auth } from '$lib/stores/auth.svelte';

	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);

	interface Share {
		group_name: string;
		order_number: string;
		host_name: string;
		amount: number;
		currency: string;
		paid: boolean;
		wallet_balance: number;
		wallet_usable: boolean;
		blocked?: string;
	}

	const id = $derived(page.params.id ?? '');
	let share = $state<Share | null>(null);
	let error = $state('');
	let loading = $state(true);
	let paying = $state(false);
	let confirming = $state(false);

	const money = (minor: number) => i18n.formatMinorPrice(minor, share?.currency || 'BDT');
	const short = $derived(share ? !share.wallet_usable || share.wallet_balance < share.amount : false);

	async function load() {
		loading = true;
		error = '';
		try {
			const res = await api.get<Share>(`/orders/group-orders/${id}/my-share`);
			share = res.data ?? null;
		} catch (err) {
			error = formatApiError(err);
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		if (!auth.isLoggedIn) {
			void goto(`/auth/login?redirect=${encodeURIComponent(page.url.pathname)}`, { replace: true });
			return;
		}
		void load();
	});

	async function pay() {
		if (paying) return;
		paying = true;
		try {
			await api.post(`/orders/group-orders/${id}/pay-share`, {});
			toast.success(tr('আপনার ভাগ দেওয়া হয়েছে', 'Your share is paid'));
		} catch (err) {
			toast.error(formatApiError(err));
		} finally {
			confirming = false;
			await load();
			paying = false;
		}
	}
</script>

<svelte:head><title>{tr('আমার ভাগ দিন', 'Pay my share')} | KAZI</title></svelte:head>

<div class="mx-auto max-w-md space-y-4 px-4 py-6">
	<Button variant="outline" size="sm" href="/group-orders/{id}"><ArrowLeft />{tr('গ্রুপ অর্ডারে ফিরুন', 'Back to group order')}</Button>

	{#if loading && !share}
		<div class="py-16 text-center" role="status"><Loader2 class="mx-auto size-7 animate-spin text-primary" /></div>
	{:else if error || !share}
		<div class="rounded-2xl border border-destructive/40 bg-card p-6 text-center" role="alert">
			<p class="text-sm font-bold">{error || tr('তথ্য আনা যায়নি', 'Could not load your share')}</p>
			<Button variant="link" onclick={load}>{tr('আবার চেষ্টা করুন', 'Try again')}</Button>
		</div>
	{:else}
		<Card.Root>
			<Card.Header>
				<Card.Title class="text-base">{share.group_name || share.order_number}</Card.Title>
				<Card.Description>
					{tr(`অর্ডার ${share.order_number} · হোস্ট ${share.host_name}`, `Order ${share.order_number} · host ${share.host_name}`)}
				</Card.Description>
			</Card.Header>
			<Card.Content class="space-y-4">
				<div class="text-center">
					<p class="text-xs text-muted-foreground">{tr('আপনার ভাগ', 'Your share')}</p>
					<p class="text-4xl font-black tracking-tight">{money(share.amount)}</p>
				</div>
				{#if share.paid}
					<p class="flex items-center justify-center gap-2 text-sm font-bold text-primary"><CheckCircle2 class="size-5" />{tr('দেওয়া হয়ে গেছে', 'Paid')}</p>
				{:else if share.blocked}
					<p class="text-center text-sm text-muted-foreground">{share.blocked}</p>
				{:else}
					<div class="flex items-center justify-between rounded-xl border border-border p-3 text-sm">
						<span class="flex items-center gap-2"><Wallet class="size-4" />{tr('ওয়ালেট ব্যালেন্স', 'Wallet balance')}</span>
						<span class="font-bold">{share.wallet_usable ? money(share.wallet_balance) : '—'}</span>
					</div>
					{#if short}
						<p class="text-xs text-destructive">
							{share.wallet_usable ? tr('ওয়ালেটে যথেষ্ট টাকা নেই', 'Your wallet balance is too low') : tr('এই কারেন্সির ওয়ালেট নেই', 'You have no wallet in this currency')}
						</p>
						<Button class="w-full" variant="outline" href="/wallet">{tr('ওয়ালেটে যান', 'Open wallet')}</Button>
					{:else}
						<Button class="w-full" disabled={paying} onclick={() => (confirming = true)}>
							{#if paying}<Loader2 class="animate-spin" />{/if}{tr('ওয়ালেট থেকে দিন', 'Pay from wallet')}
						</Button>
					{/if}
				{/if}
			</Card.Content>
		</Card.Root>
	{/if}
</div>

<AlertDialog.Root bind:open={confirming}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>{tr('টাকা পাঠাবেন?', 'Send the money?')}</AlertDialog.Title>
			<AlertDialog.Description>
				{share
					? tr(`${money(share.amount)} আপনার ওয়ালেট থেকে ${share.host_name}-এর ওয়ালেটে যাবে।`, `${money(share.amount)} will move from your wallet to ${share.host_name}'s wallet.`)
					: ''}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={paying}>{tr('না', 'Cancel')}</AlertDialog.Cancel>
			<AlertDialog.Action disabled={paying} onclick={pay}>{tr('হ্যাঁ, দিন', 'Yes, pay')}</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
