<script lang="ts">
	import { onMount } from 'svelte';
	import { ArrowLeft, Loader2, UserPlus } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { z } from 'zod';
	import { api, formatApiError } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Card from '$lib/components/ui/card/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { NativeSelect, NativeSelectOption } from '$lib/components/ui/native-select/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { parseForm } from '$lib/validation/zod-form';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import type { AreaRow } from '../_lib/area';

	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);
	let searchQuery = $state('');
	const q = $derived(searchQuery.trim().toLowerCase());

	interface Staff {
		user_id: string;
		full_name: string;
		phone: string;
		email: string;
		access: 'read' | 'write';
		active: boolean;
		zone_ids: string[];
	}

	const schema = z
		.object({
			contact: z.string().trim().min(5),
			access: z.enum(['read', 'write']),
			active: z.boolean(),
			zone_ids: z.array(z.string())
		})
		.refine((v) => !v.active || v.zone_ids.length > 0, { path: ['zone_ids'] });

	let staff = $state<Staff[]>([]);
	let zones = $state<AreaRow[]>([]);
	let loading = $state(true);

	const filteredStaff = $derived(
		q.length === 0
			? staff
			: staff.filter(
					(s) =>
						(s.user_id ?? '').toLowerCase().includes(q) ||
						(s.full_name ?? '').toLowerCase().includes(q) ||
						(s.phone ?? '').toLowerCase().includes(q) ||
						(s.email ?? '').toLowerCase().includes(q) ||
						(s.access ?? '').toLowerCase().includes(q) ||
						(s.active ? 'active' : 'off').includes(q) ||
						(s.zone_ids ?? []).map(zoneName).join(' ').toLowerCase().includes(q)
				)
	);
	let saving = $state(false);
	let errors = $state<Record<string, string>>({});
	let form = $state({ contact: '', access: 'read' as 'read' | 'write', active: true, zone_ids: [] as string[] });

	const zoneName = (id: string) => zones.find((z) => z.zone_id === id)?.zone ?? '—';

	async function load() {
		try {
			const [list, areas] = await Promise.all([api.get<Staff[]>('/admin/dispatch-staff'), api.get<AreaRow[]>('/admin/dispatch/areas')]);
			staff = list.data ?? [];
			zones = areas.data ?? [];
		} catch (err) {
			toast.error(formatApiError(err));
		} finally {
			loading = false;
		}
	}
	onMount(load);

	function edit(s: Staff) {
		form = { contact: s.phone || s.email, access: s.access, active: s.active, zone_ids: [...s.zone_ids] };
		errors = {};
		document.getElementById('dispatcher-contact')?.focus();
	}

	function toggleZone(id: string, on: boolean) {
		form.zone_ids = on ? [...form.zone_ids, id] : form.zone_ids.filter((z) => z !== id);
	}

	async function save(e: SubmitEvent) {
		e.preventDefault();
		const result = parseForm(schema, form);
		errors = result.errors;
		if (!result.ok) return;
		saving = true;
		try {
			await api.put('/admin/dispatch-staff', result.data);
			toast.success('Saved');
			form = { contact: '', access: 'read', active: true, zone_ids: [] };
			await load();
		} catch (err) {
			toast.error(formatApiError(err));
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>{'Dispatchers'} | KAZI Admin</title></svelte:head>

<div class="mx-auto max-w-6xl space-y-4">
	<div class="flex flex-wrap items-center gap-3">
		<Button variant="outline" size="sm" href="/admin/dispatch"><ArrowLeft />{'Back to dispatch'}</Button>
		<h1 class="text-lg font-black">{'Dispatchers'}</h1>
	</div>
	<p class="text-xs text-muted-foreground">
		{'A dispatcher sees only their zones (at /dispatcher) and can never reveal PIN/OTP codes or cancel a job.'}
	</p>

	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search dispatchers by name, phone, email, zone, or access..."
		compact
		resultCount={filteredStaff.length}
		totalCount={staff.length}
	/>

	<div class="grid items-start gap-4 lg:grid-cols-5">
		<Card.Root class="lg:col-span-2">
			<Card.Header><Card.Title class="text-base">{'Add or change'}</Card.Title></Card.Header>
			<Card.Content>
				<form class="space-y-4" novalidate onsubmit={save}>
					<div class="space-y-1">
						<label class="text-sm font-medium" for="dispatcher-contact">{'Account phone or email'}</label>
						<Input id="dispatcher-contact" bind:value={form.contact} aria-invalid={!!errors.contact} />
						{#if errors.contact}<p class="text-xs text-destructive">{'Enter a phone number or email'}</p>{/if}
					</div>
					<div class="space-y-1">
						<label class="text-sm font-medium" for="dispatcher-access">{'Access'}</label>
						<NativeSelect id="dispatcher-access" bind:value={form.access}>
							<NativeSelectOption value="read">{'Read only'}</NativeSelectOption>
							<NativeSelectOption value="write">{'Read and write'}</NativeSelectOption>
						</NativeSelect>
					</div>
					<fieldset class="space-y-1">
						<legend class="text-sm font-medium">{'Zones'}</legend>
						<div class="max-h-56 space-y-1 overflow-y-auto rounded-md border border-border p-2">
							{#each zones as z (z.zone_id)}
								<label class="flex items-center gap-2 text-sm">
									<input type="checkbox" class="size-4 accent-primary" checked={form.zone_ids.includes(z.zone_id)} onchange={(e) => toggleZone(z.zone_id, e.currentTarget.checked)} />
									{z.zone}, {z.city}
								</label>
							{:else}
								<p class="text-xs text-muted-foreground">{'There are no active zones'}</p>
							{/each}
						</div>
						{#if errors.zone_ids}<p class="text-xs text-destructive">{'Choose at least one zone'}</p>{/if}
					</fieldset>
					<label class="flex items-center gap-2 text-sm"><Switch bind:checked={form.active} />{'Active'}</label>
					<Button type="submit" disabled={saving}>
						{#if saving}<Loader2 class="animate-spin" />{:else}<UserPlus />{/if}{'Save'}
					</Button>
				</form>
			</Card.Content>
		</Card.Root>

		<div class="space-y-2 lg:col-span-3">
			{#if loading}
				<Loader2 class="mx-auto size-6 animate-spin text-muted-foreground" />
			{:else}
				{#each filteredStaff as s (s.user_id)}
					<Card.Root>
						<Card.Content class="flex flex-wrap items-center justify-between gap-3 p-4">
							<div class="min-w-0">
								<p class="truncate text-sm font-bold">{s.full_name || s.phone || s.email}</p>
								<p class="truncate text-xs text-muted-foreground">{s.phone || s.email}</p>
								<p class="text-xs text-muted-foreground">{s.zone_ids.map(zoneName).join(', ') || 'No zones'}</p>
							</div>
							<div class="flex items-center gap-2">
								<Badge variant="outline">{s.access === 'write' ? 'Read-Write' : 'Read'}</Badge>
								{#if !s.active}<Badge variant="destructive">{'Off'}</Badge>{/if}
								<Button size="sm" variant="outline" onclick={() => edit(s)}>{'Change'}</Button>
							</div>
						</Card.Content>
					</Card.Root>
				{:else}
					<div class="py-8 text-center space-y-2">
						<p class="text-sm text-muted-foreground">
							{q.length > 0 ? 'No matching dispatchers found' : 'No dispatchers yet'}
						</p>
						{#if q.length > 0}
							<Button variant="outline" size="sm" onclick={() => (searchQuery = '')}>
								Clear search
							</Button>
						{/if}
					</div>
				{/each}
			{/if}
		</div>
	</div>
</div>
