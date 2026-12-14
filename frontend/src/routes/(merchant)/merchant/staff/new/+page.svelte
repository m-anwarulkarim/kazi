<script lang="ts">
	import { goto } from '$app/navigation';
	import { api, formatApiError } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { t } from '$lib/i18n';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Copy, Check } from 'lucide-svelte';
	import StaffForm, { type StaffFormPayload } from '../_components/StaffForm.svelte';

	let saving = $state(false);
	let inviteToken = $state<string | null>(null);
	let copied = $state(false);

	async function handleCreate(payload: StaffFormPayload) {
		if (!payload.user_id && !payload.email && !payload.phone) {
			toast.error(t('md_provide_staff_contact'));
			return;
		}
		saving = true;
		try {
			const res = await api.post<any>('/restaurants/my/staff', {
				user_id: payload.user_id,
				email: payload.email,
				phone: payload.phone,
				role: payload.role,
				permissions: payload.permissions,
				status: payload.status
			});
			if (res.success) {
				const token = res.data?.invite_token;
				if (token) {
					inviteToken = token;
					toast.success('Staff invitation created! Share the invite token securely.');
				} else {
					toast.success('Staff member added successfully.');
					await goto('/merchant/staff');
				}
			} else {
				toast.error(res.error || res.message || 'Could not add staff member.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not add staff member.'));
		} finally {
			saving = false;
		}
	}

	async function copyToken() {
		if (!inviteToken) return;
		await navigator.clipboard.writeText(inviteToken);
		copied = true;
		toast.success('Invite token copied.');
		setTimeout(() => (copied = false), 2000);
	}
</script>

<svelte:head>
	<title>Add Staff Member - Kazi Merchant</title>
</svelte:head>

{#if inviteToken}
	<div class="mx-auto max-w-lg rounded-2xl border border-emerald-200 bg-background p-6 space-y-4 shadow-sm">
		<h2 class="text-lg font-black text-foreground">Invitation Created</h2>
		<p class="text-xs text-muted-foreground">
			This user isn't registered yet. Share this one-time secure invite token (expires in 7 days) so they can accept after signing up:
		</p>
		<div class="flex items-center gap-2 rounded-xl bg-muted border border-border p-3">
			<code class="flex-1 truncate text-xs font-mono text-foreground">{inviteToken}</code>
			<Button type="button" size="sm" variant="outline" onclick={copyToken} class="cursor-pointer rounded-lg text-xs">
				{#if copied}
					<Check class="h-3.5 w-3.5 text-emerald-600" />
				{:else}
					<Copy class="h-3.5 w-3.5" />
				{/if}
			</Button>
		</div>
		<div class="flex justify-end">
			<Button type="button" onclick={() => goto('/merchant/staff')} class="cursor-pointer rounded-xl bg-primary text-xs font-bold text-white">
				Done — Back to Staff
			</Button>
		</div>
	</div>
{:else}
	<StaffForm mode="create" {saving} onsubmit={handleCreate} />
{/if}
