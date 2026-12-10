<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Loader2, AlertTriangle, ArrowLeft } from 'lucide-svelte';
	import RoleForm, { type AdminRoleData } from '../../_components/RoleForm.svelte';

	const roleId = $derived(page.params.id);

	let loading = $state(true);
	let saving = $state(false);
	let role = $state<AdminRoleData | null>(null);
	let notFound = $state(false);

	async function loadRole() {
		loading = true;
		notFound = false;
		try {
			const res = await api.get<AdminRoleData[]>('/admin/roles');
			const list = Array.isArray(res.data) ? res.data : [];
			const found = list.find((r) => r.id === roleId);
			if (found) {
				role = found;
			} else {
				notFound = true;
			}
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Failed to load role');
			notFound = true;
		} finally {
			loading = false;
		}
	}

	async function handleUpdate(payload: {
		name: string;
		display_name: string;
		description: string;
		permissions: string[];
	}) {
		saving = true;
		try {
			const res = await api.put(`/admin/roles/${roleId}`, {
				display_name: payload.display_name,
				description: payload.description,
				permissions: payload.permissions
			});
			if (res.success) {
				toast.success('Role updated successfully');
				await goto('/admin/roles?tab=roles');
			} else {
				toast.error(res.error || res.message || 'Failed to update role');
			}
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Failed to update role');
		} finally {
			saving = false;
		}
	}

	onMount(loadRole);
</script>

<svelte:head>
	<title>Edit Role | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6">
	{#if loading}
		<div class="mx-auto max-w-6xl py-24 flex flex-col items-center justify-center gap-2 text-slate-500">
			<Loader2 class="w-7 h-7 animate-spin text-[#5B4DFF]" />
			<p class="text-xs font-medium">Loading role details...</p>
		</div>
	{:else if notFound || !role}
		<div class="mx-auto max-w-lg py-16 text-center space-y-4">
			<div class="w-12 h-12 rounded-2xl bg-amber-50 text-amber-600 flex items-center justify-center mx-auto">
				<AlertTriangle class="w-6 h-6" />
			</div>
			<div>
				<h1 class="text-lg font-black text-slate-900">Role Not Found</h1>
				<p class="text-xs text-slate-500 mt-1">The requested role could not be found or may have been deleted.</p>
			</div>
			<a href="/admin/roles?tab=roles">
				<Button variant="outline" class="rounded-xl text-xs font-bold gap-1.5">
					<ArrowLeft class="w-3.5 h-3.5" /> Back to Roles & Admins
				</Button>
			</a>
		</div>
	{:else}
		<RoleForm mode="edit" initial={role} {saving} onSave={handleUpdate} />
	{/if}
</div>
