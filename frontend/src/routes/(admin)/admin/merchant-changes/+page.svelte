<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import * as Tabs from '$lib/components/ui/tabs/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Check, X, Inbox, Loader2, ArrowRight, Store, Phone } from 'lucide-svelte';

	interface ChangeRequest {
		id: string;
		application_id: string;
		business_name: string;
		applicant_name: string;
		applicant_phone: string;
		status: 'pending' | 'approved' | 'rejected';
		changes: Record<string, { old: string; new: string }>;
		rejection_reason?: string | null;
		created_at: string;
		reviewed_at?: string | null;
	}

	const FIELD_LABELS: Record<string, [string, string]> = {
		business_name: ['Business name', 'ব্যবসার নাম'],
		business_type: ['Business type', 'ব্যবসার ধরন'],
		country_code: ['Country', 'দেশ'],
		store_phone: ['Store phone', 'স্টোর ফোন'],
		full_address: ['Address', 'ঠিকানা'],
		postal_code: ['Postal code', 'পোস্টাল কোড'],
		state_code: ['State', 'স্টেট'],
		latitude: ['Latitude', 'অক্ষাংশ'],
		longitude: ['Longitude', 'দ্রাঘিমাংশ'],
		logo_url: ['Logo', 'লোগো'],
		store_photo_url: ['Store photo', 'স্টোরের ছবি'],
		trade_license: ['Trade license', 'ট্রেড লাইসেন্স'],
		tin_number: ['TIN', 'TIN'],
		nid_number: ['NID', 'NID'],
		bank_name: ['Bank', 'ব্যাংক'],
		bank_account: ['Bank account', 'ব্যাংক অ্যাকাউন্ট'],
		bank_routing: ['Routing', 'রাউটিং'],
		mfs_provider: ['MFS provider', 'MFS প্রোভাইডার'],
		mfs_number: ['MFS number', 'MFS নম্বর']
	};
	// Sensitive fields get a heads-up so the admin double-checks them.
	const SENSITIVE = new Set(['bank_name', 'bank_account', 'bank_routing', 'mfs_provider', 'mfs_number', 'nid_number', 'trade_license', 'store_phone']);
	const IMAGE_FIELDS = new Set(['logo_url', 'store_photo_url']);

	const isBn = $derived(i18n.isBangla);
	let tab = $state<'pending' | 'approved' | 'rejected'>('pending');
	let items = $state<ChangeRequest[]>([]);
	let loading = $state(true);
	let busyId = $state('');
	let rejecting = $state<ChangeRequest | null>(null);
	let rejectOpen = $state(false);
	let reason = $state('');

	const label = (k: string) => (FIELD_LABELS[k] ? FIELD_LABELS[k][isBn ? 1 : 0] : k);
	// latitude + longitude are shown together as one "Location" line.
	const entriesOf = (r: ChangeRequest) => Object.entries(r.changes).filter(([k]) => k !== 'longitude');

	async function load() {
		loading = true;
		try {
			const res = await api.get<ChangeRequest[]>(`/admin/merchant-change-requests?status=${tab}`);
			items = res.success && Array.isArray(res.data) ? res.data : [];
		} catch (e: any) {
			toast.error(e?.message || (isBn ? 'লোড করা যায়নি' : 'Failed to load'));
		} finally {
			loading = false;
		}
	}

	async function approve(r: ChangeRequest) {
		busyId = r.id;
		try {
			const res = await api.post(`/admin/merchant-change-requests/${r.id}/approve`, {});
			if (!res.success) throw new Error(res.error || res.message);
			toast.success(isBn ? 'অনুমোদিত, নতুন তথ্য কার্যকর হয়েছে' : 'Approved — the new details are live');
			await load();
		} catch (e: any) {
			toast.error(e?.message || (isBn ? 'ব্যর্থ হয়েছে' : 'Action failed'));
		} finally {
			busyId = '';
		}
	}

	function startReject(r: ChangeRequest) {
		rejecting = r;
		reason = '';
		rejectOpen = true;
	}

	async function confirmReject() {
		if (!rejecting) return;
		if (!reason.trim()) {
			toast.error(isBn ? 'মার্চেন্টকে একটা কারণ লিখুন' : 'Give the merchant a reason');
			return;
		}
		busyId = rejecting.id;
		try {
			const res = await api.post(`/admin/merchant-change-requests/${rejecting.id}/reject`, { reason: reason.trim() });
			if (!res.success) throw new Error(res.error || res.message);
			toast.success(isBn ? 'প্রত্যাখ্যান করা হয়েছে' : 'Request rejected');
			rejectOpen = false;
			await load();
		} catch (e: any) {
			toast.error(e?.message || (isBn ? 'ব্যর্থ হয়েছে' : 'Action failed'));
		} finally {
			busyId = '';
		}
	}

	const fmt = (iso: string) => new Date(iso).toLocaleString(isBn ? 'bn-BD' : 'en-GB', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });

	onMount(load);
</script>

<svelte:head><title>{isBn ? 'মার্চেন্ট পরিবর্তন অনুরোধ' : 'Merchant Change Requests'} | Admin</title></svelte:head>

<div class="mx-auto max-w-4xl space-y-5 p-4 sm:p-6">
	<div>
		<h1 class="text-2xl font-black tracking-tight">{isBn ? 'মার্চেন্ট পরিবর্তন অনুরোধ' : 'Merchant Change Requests'}</h1>
		<p class="mt-1 text-sm text-muted-foreground">
			{isBn
				? 'অনুমোদিত মার্চেন্টরা তথ্য বদলাতে চাইলে এখানে আসে। অনুমোদন দিলে তথ্য লাইভ হয়, না দিলে আগের তথ্যই থাকে।'
				: 'Approved merchants who want to change their details land here. Approving makes the new details live; otherwise the current ones stay.'}
		</p>
	</div>

	<Tabs.Root value={tab} onValueChange={(v) => { tab = v as typeof tab; void load(); }}>
		<Tabs.List>
			<Tabs.Trigger value="pending">{isBn ? 'অপেক্ষমাণ' : 'Pending'}</Tabs.Trigger>
			<Tabs.Trigger value="approved">{isBn ? 'অনুমোদিত' : 'Approved'}</Tabs.Trigger>
			<Tabs.Trigger value="rejected">{isBn ? 'প্রত্যাখ্যাত' : 'Rejected'}</Tabs.Trigger>
		</Tabs.List>
	</Tabs.Root>

	{#if loading}
		<div class="flex justify-center py-16"><Loader2 class="h-6 w-6 animate-spin text-muted-foreground" /></div>
	{:else if items.length === 0}
		<div class="flex flex-col items-center gap-2 py-16 text-muted-foreground">
			<Inbox class="h-8 w-8" /><p class="text-sm">{isBn ? 'কোনো অনুরোধ নেই' : 'Nothing here'}</p>
		</div>
	{:else}
		<div class="space-y-3">
			{#each items as r (r.id)}
				<Card>
					<CardContent class="space-y-3 p-4">
						<div class="flex flex-wrap items-start justify-between gap-2">
							<div>
								<p class="flex items-center gap-2 font-bold"><Store class="h-4 w-4 text-muted-foreground" />{r.business_name}</p>
								<p class="flex items-center gap-2 text-xs text-muted-foreground">
									{r.applicant_name}{#if r.applicant_phone}<span class="inline-flex items-center gap-1"><Phone class="h-3 w-3" />{r.applicant_phone}</span>{/if} · {fmt(r.created_at)}
								</p>
							</div>
							<Badge variant={r.status === 'pending' ? 'default' : r.status === 'approved' ? 'secondary' : 'outline'} class="capitalize">{r.status}</Badge>
						</div>

						<ul class="divide-y rounded-xl border text-sm">
							{#each entriesOf(r) as [key, c] (key)}
								<li class="grid gap-1 px-3 py-2.5 sm:grid-cols-[9rem_1fr] sm:items-center">
									<span class="flex items-center gap-1.5 text-xs font-bold text-muted-foreground">
										{key === 'latitude' ? (isBn ? 'লোকেশন' : 'Location') : label(key)}
										{#if SENSITIVE.has(key)}<Badge variant="outline" class="px-1.5 py-0 text-[10px] text-amber-600">{isBn ? 'সংবেদনশীল' : 'sensitive'}</Badge>{/if}
									</span>
									<span class="flex flex-wrap items-center gap-2">
										{#if IMAGE_FIELDS.has(key)}
											{#if c.old}<img src={c.old} alt="" class="h-12 w-12 rounded-lg border object-cover" />{:else}<span class="text-muted-foreground">—</span>{/if}
											<ArrowRight class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
											<img src={c.new} alt="" class="h-12 w-12 rounded-lg border object-cover ring-2 ring-emerald-500/40" />
										{:else if key === 'latitude'}
											<span class="font-mono text-xs text-muted-foreground line-through">{c.old || '—'}, {r.changes.longitude?.old || '—'}</span>
											<ArrowRight class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
											<span class="font-mono text-xs font-semibold">{c.new}, {r.changes.longitude?.new}</span>
										{:else}
											<span class="break-all text-muted-foreground line-through">{c.old || '—'}</span>
											<ArrowRight class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
											<span class="break-all font-semibold">{c.new || '—'}</span>
										{/if}
									</span>
								</li>
							{/each}
						</ul>

						{#if r.rejection_reason}<p class="rounded-lg bg-destructive/10 px-3 py-2 text-xs text-destructive">{r.rejection_reason}</p>{/if}

						{#if r.status === 'pending'}
							<div class="flex flex-wrap justify-end gap-2">
								<Button variant="outline" class="gap-1.5 text-destructive" onclick={() => startReject(r)} disabled={busyId === r.id}><X class="h-4 w-4" />{isBn ? 'প্রত্যাখ্যান' : 'Reject'}</Button>
								<Button class="gap-1.5" onclick={() => approve(r)} disabled={busyId === r.id}>
									{#if busyId === r.id}<Loader2 class="h-4 w-4 animate-spin" />{:else}<Check class="h-4 w-4" />{/if}
									{isBn ? 'অনুমোদন ও প্রয়োগ' : 'Approve & apply'}
								</Button>
							</div>
						{/if}
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>

<Dialog.Root bind:open={rejectOpen}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{isBn ? 'অনুরোধ প্রত্যাখ্যান' : 'Reject this request'}</Dialog.Title>
			<Dialog.Description>{isBn ? 'মার্চেন্ট এই কারণটা নিজের পেজে দেখতে পাবেন।' : 'The merchant will see this reason on their onboarding page.'}</Dialog.Description>
		</Dialog.Header>
		<Textarea bind:value={reason} rows={3} placeholder={isBn ? 'যেমন: ট্রেড লাইসেন্সের ছবি অস্পষ্ট' : 'e.g. The trade licence photo is unclear'} />
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (rejectOpen = false)}>{isBn ? 'বাতিল' : 'Cancel'}</Button>
			<Button variant="destructive" onclick={confirmReject} disabled={busyId !== ''}>{isBn ? 'প্রত্যাখ্যান করুন' : 'Reject'}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
