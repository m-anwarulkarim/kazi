<script lang="ts">
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import { auth } from '$lib/stores/auth.svelte';
	import { api } from '$lib/api';
	import { Store, Truck, ShoppingBag, Shield, ChevronDown, Plus } from 'lucide-svelte';

	let { dropUp = false, onNavigate }: { dropUp?: boolean; onNavigate?: () => void } = $props();
	let isOpen = $state(false);
	let loading = $state(false);

	const roleConfig: Record<string, { label: string; icon: typeof Store; path: string; color: string }> = {
		customer: { label: 'Customer', icon: ShoppingBag, path: '/', color: '#10b981' },
		merchant: { label: 'Merchant', icon: Store, path: '/merchant/dashboard', color: '#f59e0b' },
		driver: { label: 'Rider', icon: Truck, path: '/rider/dashboard', color: '#3b82f6' },
		admin: { label: 'Admin', icon: Shield, path: '/admin', color: '#8b5cf6' },
		super_admin: { label: 'Super Admin', icon: Shield, path: '/admin', color: '#ef4444' },
	};

	const currentRole = $derived(auth.user?.role ?? 'customer');
	const availableRoles = $derived(auth.user?.available_roles ?? [currentRole]);
	const currentConfig = $derived(roleConfig[currentRole] ?? roleConfig.customer);
	const otherRoles = $derived(availableRoles.filter((r: string) => r !== currentRole));
	const applicableRoles = $derived(['merchant', 'driver'].filter((r: string) => !availableRoles.includes(r)));
	const hasDropdown = $derived(otherRoles.length > 0 || applicableRoles.length > 0);

	async function switchTo(role: string) {
		if (role === currentRole || loading) return;
		loading = true;
		try {
			const res = await api.post<any>('/auth/roles/switch', { role });
			if (res.success && res.data) {
				auth.setSession(res.data);
				const cfg = roleConfig[role];
				toast.success(`Switched to ${cfg?.label ?? role}`);
				isOpen = false;
				onNavigate?.();
				goto(cfg?.path ?? '/');
			} else {
				toast.error(res.error || 'Failed to switch role');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Switch failed');
		} finally {
			loading = false;
		}
	}

	async function applyForRole(role: string) {
		loading = true;
		try {
			const res = await api.post<any>('/auth/roles/add', { role });
			if (res.success) {
				toast.success(`Applied as ${roleConfig[role]?.label}!`);
				auth.refreshProfile();
				isOpen = false;
				if (role === 'merchant') goto('/merchant/register');
				else goto('/rider/register');
			} else {
				toast.error(res.error || 'Failed to apply');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Apply failed');
		} finally {
			loading = false;
		}
	}
</script>

<div class="role-switcher">
	<button class="current-role" onclick={() => { isOpen = !isOpen; }} disabled={loading}>
		<span class="role-icon" style="color: {currentConfig.color}">
			<svelte:component this={currentConfig.icon} size={16} />
		</span>
		<span class="role-label">{currentConfig.label}</span>
		{#if hasDropdown}
			<ChevronDown size={14} style="color: #9ca3af; transition: transform 0.2s; {isOpen ? 'transform: rotate(180deg)' : ''}" />
		{/if}
	</button>

	{#if isOpen && hasDropdown}
		<div class="dropdown" class:drop-up={dropUp}>
			{#each otherRoles as role}
				{@const cfg = roleConfig[role] ?? roleConfig.customer}
				<button class="dropdown-item" onclick={() => switchTo(role)} disabled={loading}>
					<span style="color: {cfg.color}"><svelte:component this={cfg.icon} size={16} /></span>
					<span>Switch to {cfg.label}</span>
				</button>
			{/each}
			{#if applicableRoles.length > 0}
				<div class="divider"></div>
				{#each applicableRoles as role}
					{@const cfg = roleConfig[role] ?? roleConfig.customer}
					<button class="dropdown-item apply" onclick={() => applyForRole(role)} disabled={loading}>
						<Plus size={16} />
						<span>Apply as {cfg.label}</span>
					</button>
				{/each}
			{/if}
		</div>
	{/if}
</div>

{#if isOpen}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="backdrop" onclick={() => { isOpen = false; }}></div>
{/if}

<style>
	.role-switcher { position: relative; }
	.current-role {
		display: flex; align-items: center; gap: 8px;
		padding: 8px 12px; border-radius: 8px;
		border: 1px solid #e5e7eb; background: #fff;
		cursor: pointer; width: 100%; font-size: 13px; font-weight: 500;
		transition: background 0.15s;
	}
	.current-role:hover { background: #f3f4f6; }
	.role-label { flex: 1; text-align: left; color: #111; }
	.dropdown {
		position: absolute; left: 0; right: 0;
		top: calc(100% + 4px);
		background: #fff; border: 1px solid #e5e7eb;
		border-radius: 8px; box-shadow: 0 4px 12px rgba(0,0,0,0.1);
		z-index: 50; padding: 4px;
	}
	.dropdown.drop-up {
		top: auto; bottom: calc(100% + 4px);
	}
	.dropdown-item {
		display: flex; align-items: center; gap: 8px;
		padding: 8px 12px; border-radius: 6px; border: none;
		background: none; cursor: pointer; width: 100%;
		font-size: 13px; color: #111; transition: background 0.1s;
	}
	.dropdown-item:hover { background: #f3f4f6; }
	.dropdown-item.apply { color: #6b7280; }
	.divider { height: 1px; background: #e5e7eb; margin: 4px 0; }
	.backdrop { position: fixed; inset: 0; z-index: 40; }
</style>
