<script lang="ts">
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import { auth } from '$lib/stores/auth.svelte';
	import { api } from '$lib/api';
	import { Users, Unlink, ChevronDown, Plus, Phone } from 'lucide-svelte';

	interface LinkedAccount {
		id: string;
		user_id: string;
		full_name: string;
		phone: string;
		role: string;
		label: string;
	}

	let { dropUp = false, onSwitched }: { dropUp?: boolean; onSwitched?: () => void } = $props();
	let isOpen = $state(false);
	let loading = $state(false);
	let accounts = $state<LinkedAccount[]>([]);
	let showLinkForm = $state(false);
	let linkPhone = $state('');
	let linkPassword = $state('');
	let linkLabel = $state('');

	async function loadAccounts() {
		try {
			const res = await api.get<LinkedAccount[]>('/auth/accounts');
			if (res.success && res.data) {
				accounts = res.data;
			}
		} catch {}
	}

	async function switchAccount(userId: string) {
		if (loading) return;
		loading = true;
		try {
			const res = await api.post<any>('/auth/accounts/switch', { target_user_id: userId });
			if (res.success && res.data) {
				auth.setSession(res.data);
				toast.success('Account switched!');
				isOpen = false;
				onSwitched?.();
				goto('/');
			} else {
				toast.error(res.error || 'Switch failed');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Switch failed');
		} finally {
			loading = false;
		}
	}

	async function linkAccount() {
		if (!linkPhone || !linkPassword || loading) return;
		loading = true;
		try {
			const res = await api.post<any>('/auth/accounts/link', {
				phone: linkPhone,
				password: linkPassword,
				label: linkLabel || undefined,
			});
			if (res.success) {
				toast.success('Account linked!');
				showLinkForm = false;
				linkPhone = '';
				linkPassword = '';
				linkLabel = '';
				await loadAccounts();
			} else {
				toast.error(res.error || 'Link failed');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Link failed');
		} finally {
			loading = false;
		}
	}

	async function unlinkAccount(id: string) {
		if (loading) return;
		loading = true;
		try {
			const res = await api.delete<any>(`/auth/accounts/${id}`);
			if (res.success) {
				toast.success('Account unlinked');
				accounts = accounts.filter(a => a.id !== id);
			} else {
				toast.error(res.error || 'Unlink failed');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Unlink failed');
		} finally {
			loading = false;
		}
	}

	function toggleOpen() {
		isOpen = !isOpen;
		if (isOpen && accounts.length === 0) loadAccounts();
	}
</script>

<div class="account-switcher">
	<button class="toggle-btn" onclick={toggleOpen} disabled={loading}>
		<Users size={16} />
		<span>Accounts</span>
		<ChevronDown size={14} style="color: #9ca3af; transition: transform 0.2s; {isOpen ? 'transform: rotate(180deg)' : ''}" />
	</button>

	{#if isOpen}
		<div class="panel" class:drop-up={dropUp}>
			<div class="current">
				<div class="avatar">{(auth.user?.full_name ?? '?')[0]}</div>
				<div class="info">
					<span class="name">{auth.user?.full_name ?? 'Current'}</span>
					<span class="phone">{auth.user?.phone ?? ''}</span>
				</div>
				<span class="badge-active">Active</span>
			</div>

			{#if accounts.length > 0}
				<div class="divider"></div>
				{#each accounts as acct}
					<div class="account-row">
						<button class="account-btn" onclick={() => switchAccount(acct.user_id)} disabled={loading}>
							<div class="avatar sm">{(acct.full_name ?? '?')[0]}</div>
							<div class="info">
								<span class="name">{acct.full_name}</span>
								<span class="phone">{acct.phone} · {acct.role}</span>
							</div>
						</button>
						<button class="unlink-btn" title="Unlink" onclick={() => unlinkAccount(acct.id)} disabled={loading}>
							<Unlink size={14} />
						</button>
					</div>
				{/each}
			{/if}

			<div class="divider"></div>

			{#if showLinkForm}
				<form class="link-form" onsubmit={(e) => { e.preventDefault(); linkAccount(); }}>
					<div class="field">
						<Phone size={14} />
						<input type="tel" bind:value={linkPhone} placeholder="Phone number" required />
					</div>
					<div class="field">
						<input type="password" bind:value={linkPassword} placeholder="Password" required />
					</div>
					<div class="field">
						<input type="text" bind:value={linkLabel} placeholder="Label (optional)" />
					</div>
					<div class="form-actions">
						<button type="button" class="cancel-btn" onclick={() => { showLinkForm = false; }}>Cancel</button>
						<button type="submit" class="submit-btn" disabled={loading}>
							{loading ? 'Linking...' : 'Link'}
						</button>
					</div>
				</form>
			{:else}
				<button class="add-btn" onclick={() => { showLinkForm = true; }}>
					<Plus size={14} />
					<span>Link another account</span>
				</button>
			{/if}
		</div>
	{/if}
</div>

{#if isOpen}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="backdrop" onclick={() => { isOpen = false; showLinkForm = false; }}></div>
{/if}

<style>
	.account-switcher { position: relative; }
	.toggle-btn {
		display: flex; align-items: center; gap: 8px;
		padding: 8px 12px; border-radius: 8px;
		border: 1px solid #e5e7eb; background: #fff;
		cursor: pointer; width: 100%; font-size: 13px;
		font-weight: 500; color: #111; transition: background 0.15s;
	}
	.toggle-btn span { flex: 1; text-align: left; }
	.toggle-btn:hover { background: #f3f4f6; }
	.panel {
		position: absolute; left: 0; right: 0;
		top: calc(100% + 4px);
		background: #fff; border: 1px solid #e5e7eb;
		border-radius: 10px; box-shadow: 0 4px 16px rgba(0,0,0,0.12);
		z-index: 50; padding: 8px; min-width: 260px;
	}
	.panel.drop-up {
		top: auto; bottom: calc(100% + 4px);
	}
	.current { display: flex; align-items: center; gap: 8px; padding: 8px; }
	.avatar {
		width: 32px; height: 32px; border-radius: 50%;
		background: #2563eb; color: white;
		display: flex; align-items: center; justify-content: center;
		font-weight: 600; font-size: 14px; flex-shrink: 0;
	}
	.avatar.sm { width: 28px; height: 28px; font-size: 12px; }
	.info { flex: 1; display: flex; flex-direction: column; min-width: 0; }
	.name { font-size: 13px; font-weight: 500; color: #111; }
	.phone { font-size: 11px; color: #6b7280; }
	.badge-active {
		font-size: 10px; padding: 2px 6px; border-radius: 4px;
		font-weight: 500; background: #dcfce7; color: #16a34a;
	}
	.account-row { display: flex; align-items: center; gap: 4px; }
	.account-btn {
		flex: 1; display: flex; align-items: center; gap: 8px;
		padding: 8px; border-radius: 6px; border: none;
		background: none; cursor: pointer; text-align: left;
		transition: background 0.1s;
	}
	.account-btn:hover { background: #f3f4f6; }
	.unlink-btn {
		padding: 6px; border-radius: 4px; border: none;
		background: none; cursor: pointer; color: #9ca3af;
		transition: all 0.1s;
	}
	.unlink-btn:hover { background: #fee2e2; color: #ef4444; }
	.divider { height: 1px; background: #e5e7eb; margin: 4px 0; }
	.add-btn {
		display: flex; align-items: center; gap: 8px;
		padding: 8px 12px; border-radius: 6px; border: none;
		background: none; cursor: pointer; width: 100%;
		font-size: 13px; color: #6b7280; transition: background 0.1s;
	}
	.add-btn:hover { background: #f3f4f6; }
	.link-form { display: flex; flex-direction: column; gap: 6px; padding: 4px; }
	.field { display: flex; align-items: center; gap: 8px; }
	.field input {
		flex: 1; padding: 6px 10px; border-radius: 6px;
		border: 1px solid #e5e7eb; font-size: 13px;
		background: #fff; color: #111;
	}
	.form-actions { display: flex; gap: 6px; justify-content: flex-end; }
	.cancel-btn {
		padding: 6px 12px; border-radius: 6px; border: none;
		background: #f3f4f6; cursor: pointer; font-size: 12px;
	}
	.submit-btn {
		padding: 6px 12px; border-radius: 6px; border: none;
		background: #2563eb; color: white; cursor: pointer;
		font-size: 12px; font-weight: 500;
	}
	.submit-btn:disabled { opacity: 0.5; }
	.backdrop { position: fixed; inset: 0; z-index: 40; }
</style>
