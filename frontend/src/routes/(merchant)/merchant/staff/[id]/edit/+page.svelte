<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft, Loader2, Trash2 } from 'lucide-svelte';
	import StaffForm, {
		type StaffFormPayload,
		type StaffInitialData
	} from '../../_components/StaffForm.svelte';

	const staffId = $derived(page.params.id ?? '');

	let loading = $state(true);
	let saving = $state(false);
	let deleting = $state(false);
	let notFound = $state(false);
	let initial = $state<StaffInitialData | null>(null);

	function parsePermissions(raw: unknown): string[] {
		if (Array.isArray(raw)) {
			return raw.filter((item): item is string => typeof item === 'string');
		}
		if (typeof raw === 'string' && raw.trim()) {
			try {
				const parsed = JSON.parse(raw);
				if (Array.isArray(parsed)) {
					return parsed.filter((item): item is string => typeof item === 'string');
				}
			} catch {
				return [];
			}
		}
		return [];
	}

	async function loadStaffMember() {
		loading = true;
		notFound = false;
		try {
			const res = await api.get<any>(`/restaurants/my/staff/${staffId}`);
			const member = res.success && res.data ? res.data : null;
			if (member) {
				initial = {
					user_id: member.user_id ?? '',
					displayName: member.user?.full_name || member.user?.name || 'Staff Member',
					email: member.user?.email ?? member.invited_email ?? '',
					phone: member.user?.phone ?? member.invited_phone ?? '',
					role: member.role || 'staff',
					permissions: parsePermissions(member.permissions),
					is_active: member.is_active ?? true,
					status: member.status || (member.is_active ? 'active' : 'suspended')
				};
			} else {
				notFound = true;
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Failed to load staff member.'));
			notFound = true;
		} finally {
			loading = false;
		}
	}

	async function handleUpdate(payload: StaffFormPayload) {
		if (!staffId) return;
		saving = true;
		try {
			const res = await api.put(`/restaurants/my/staff/${staffId}`, {
				role: payload.role,
				permissions: payload.permissions,
				is_active: payload.is_active,
				status: payload.status
			});
			if (res.success) {
				toast.success('Staff member updated successfully.');
				await goto('/merchant/staff');
			} else {
				toast.error(res.error || res.message || 'Could not update staff member.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not update staff member.'));
		} finally {
			saving = false;
		}
	}

	async function handleRemove() {
		if (!staffId) return;
		if (!confirm('Are you sure you want to remove this staff member?')) return;
		deleting = true;
		try {
			const res = await api.delete(`/restaurants/my/staff/${staffId}`);
			if (res.success) {
				toast.success('Staff member removed.');
				await goto('/merchant/staff');
			} else {
				toast.error(res.error || res.message || 'Could not remove staff member.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not remove staff member.'));
		} finally {
			deleting = false;
		}
	}

	onMount(() => {
		loadStaffMember();
	});
</script>

<svelte:head>
	<title>Edit Staff Member - Kazi Merchant</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24">
		<Loader2 class="h-8 w-8 animate-spin text-primary" />
	</div>
{:else if notFound || !initial}
	<div class="mx-auto max-w-lg rounded-2xl border border-border bg-background p-10 text-center space-y-4">
		<h1 class="text-lg font-black text-foreground">Staff Member Not Found</h1>
		<p class="text-sm text-muted-foreground">
			This staff record may have been removed or is no longer accessible.
		</p>
		<a href="/merchant/staff">
			<Button variant="outline" class="rounded-xl text-xs font-bold">
				<ArrowLeft class="mr-1.5 h-3.5 w-3.5" />
				Back to Staff
			</Button>
		</a>
	</div>
{:else}
	<StaffForm mode="edit" {initial} {saving} onsubmit={handleUpdate}>
		{#snippet headerActions()}
			<Button
				type="button"
				variant="outline"
				disabled={deleting || saving}
				onclick={handleRemove}
				class="h-10 cursor-pointer rounded-xl border-rose-200 bg-background px-4 text-xs font-bold text-rose-600 hover:bg-rose-50 hover:text-rose-700"
			>
				{#if deleting}
					<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
				{:else}
					<Trash2 class="mr-1.5 h-4 w-4" />
				{/if}
				Remove
			</Button>
		{/snippet}
	</StaffForm>
{/if}
