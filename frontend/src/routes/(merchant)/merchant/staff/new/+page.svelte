<script lang="ts">
	import { goto } from '$app/navigation';
	import { api, formatApiError } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import StaffForm, { type StaffFormPayload } from '../_components/StaffForm.svelte';

	let saving = $state(false);

	async function handleCreate(payload: StaffFormPayload) {
		if (!payload.user_id) {
			toast.error('Please provide a staff phone number, email, or user ID.');
			return;
		}
		saving = true;
		try {
			const res = await api.post<any>('/restaurants/my/staff', {
				user_id: payload.user_id,
				role: payload.role,
				permissions: payload.permissions
			});
			if (res.success) {
				toast.success('Staff member added successfully.');
				await goto('/merchant/staff');
			} else {
				toast.error(res.error || res.message || 'Could not add staff member.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not add staff member.'));
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Add Staff Member - Kazi Merchant</title>
</svelte:head>

<StaffForm mode="create" {saving} onsubmit={handleCreate} />
