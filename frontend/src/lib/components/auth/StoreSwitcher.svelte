<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { Store, ChevronDown, Plus } from 'lucide-svelte';
	import { merchantStore } from '../../../routes/(merchant)/merchant/_lib/merchant.svelte';

	interface StoreItem {
		id: string;
		business_name: string;
		slug: string;
		logo_url: string;
		status: string;
		role: string;
		is_active: boolean;
	}

	let { dropUp = false }: { dropUp?: boolean } = $props();
	let isOpen = $state(false);
	let loading = $state(false);
	let stores = $state<StoreItem[]>([]);
	let loaded = $state(false);

	const currentStore = $derived(merchantStore.profile);

	async function loadStores() {
		if (loaded) return;
		try {
			const res = await api.get<StoreItem[]>('/restaurants/my/stores');
			if (res.success && res.data) {
				stores = res.data;
				loaded = true;
			}
		} catch {}
	}

	async function switchStore(id: string) {
		if (loading || id === currentStore?.id) return;
		loading = true;
		try {
			const res = await api.post<any>(`/restaurants/my/stores/switch/${id}`);
			if (res.success && res.data) {
				toast.success(`Switched to ${res.data.business_name}`);
				isOpen = false;
				// Reload merchant profile
				merchantStore.load(true);
			} else {
				toast.error(res.error || 'Switch failed');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Switch failed');
		} finally {
			loading = false;
		}
	}

	function toggleOpen() {
		isOpen = !isOpen;
		if (isOpen) loadStores();
	}

	const otherStores = $derived(stores.filter(s => s.id !== currentStore?.id));
	const showSwitcher = $derived(otherStores.length > 0 || stores.length === 0);
</script>

{#if currentStore}
	<div class="store-switcher">
		<button class="toggle-btn" onclick={toggleOpen} disabled={loading}>
			{#if currentStore.logo_url}
				<img src={currentStore.logo_url} alt="" class="store-logo" />
			{:else}
				<Store size={16} />
			{/if}
			<span class="store-name">{currentStore.name || 'My Store'}</span>
			<ChevronDown size={14} style="color: #9ca3af; transition: transform 0.2s; {isOpen ? 'transform: rotate(180deg)' : ''}" />
		</button>

		{#if isOpen}
			<div class="dropdown" class:drop-up={dropUp}>
				{#each otherStores as store}
					<button class="dropdown-item" onclick={() => switchStore(store.id)} disabled={loading}>
						<Store size={14} />
						<div class="store-info">
							<span class="name">{store.business_name}</span>
							<span class="meta">{store.status} · {store.role}</span>
						</div>
					</button>
				{/each}
				{#if otherStores.length === 0 && loaded}
					<div class="empty">No other stores</div>
				{/if}
				<div class="divider"></div>
				<a href="/merchant/register" class="dropdown-item add" onclick={() => { isOpen = false; }}>
					<Plus size={14} />
					<span>Add new store</span>
				</a>
			</div>
		{/if}
	</div>

	{#if isOpen}
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<!-- svelte-ignore a11y_no_static_element_interactions -->
		<div class="backdrop" onclick={() => { isOpen = false; }}></div>
	{/if}
{/if}

<style>
	.store-switcher { position: relative; }
	.toggle-btn {
		display: flex; align-items: center; gap: 8px;
		padding: 8px 12px; border-radius: 8px;
		border: 1px solid #e5e7eb; background: #fff;
		cursor: pointer; width: 100%; font-size: 13px;
		font-weight: 500; color: #111; transition: background 0.15s;
	}
	.toggle-btn:hover { background: #f3f4f6; }
	.store-logo { width: 20px; height: 20px; border-radius: 4px; object-fit: cover; }
	.store-name { flex: 1; text-align: left; truncate: true; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
	.dropdown {
		position: absolute; left: 0; right: 0;
		top: calc(100% + 4px);
		background: #fff; border: 1px solid #e5e7eb;
		border-radius: 8px; box-shadow: 0 4px 12px rgba(0,0,0,0.1);
		z-index: 50; padding: 4px;
	}
	.dropdown.drop-up { top: auto; bottom: calc(100% + 4px); }
	.dropdown-item {
		display: flex; align-items: center; gap: 8px;
		padding: 8px 12px; border-radius: 6px; border: none;
		background: none; cursor: pointer; width: 100%;
		font-size: 13px; color: #111; transition: background 0.1s;
		text-decoration: none;
	}
	.dropdown-item:hover { background: #f3f4f6; }
	.dropdown-item.add { color: #6b7280; }
	.store-info { display: flex; flex-direction: column; }
	.store-info .name { font-size: 13px; font-weight: 500; }
	.store-info .meta { font-size: 11px; color: #6b7280; }
	.divider { height: 1px; background: #e5e7eb; margin: 4px 0; }
	.empty { padding: 8px 12px; font-size: 12px; color: #9ca3af; text-align: center; }
	.backdrop { position: fixed; inset: 0; z-index: 40; }
</style>
