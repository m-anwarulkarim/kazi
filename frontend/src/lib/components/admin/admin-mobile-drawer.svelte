<script lang="ts">
	import { goto } from '$app/navigation';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Flame, X, LogOut } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { auth } from '$lib/stores/auth.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import AdminSidebarNav from './admin-sidebar-nav.svelte';
	import type { AdminNavItem, AdminSubNavItem } from './admin-nav';

	interface Props {
		open: boolean;
		openSubmenu: string | null;
		dashboardSubItems: AdminSubNavItem[];
		mainNavItems: AdminNavItem[];
	}

	let {
		open = $bindable(false),
		openSubmenu = $bindable<string | null>(null),
		dashboardSubItems,
		mainNavItems
	}: Props = $props();

	function handleLogout() {
		open = false;
		auth.logout();
		toast.success('অ্যাডমিন প্যানেল থেকে লগআউট সম্পন্ন হয়েছে');
		goto('/admin/login');
	}
</script>

{#if open}
	<div class="lg:hidden fixed inset-0 z-40 bg-slate-900/40 backdrop-blur-xs flex">
		<div class="w-72 bg-white h-full flex flex-col shadow-2xl">
			<div class="h-18 flex items-center justify-between px-5 border-b border-slate-100 shrink-0">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25 shrink-0">
						<Flame class="w-5 h-5" />
					</div>
					<span class="font-extrabold text-slate-900 text-[15px] tracking-tight">{t('admin_select_menu')}</span>
				</div>
				<Button variant="ghost" size="icon" class="w-8 h-8 rounded-lg text-slate-500" onclick={() => (open = false)}>
					<X class="w-4 h-4" />
				</Button>
			</div>

			<AdminSidebarNav
				bind:openSubmenu
				{dashboardSubItems}
				{mainNavItems}
				onNavigate={() => (open = false)}
			/>

			<div class="p-3 border-t border-slate-100 shrink-0">
				<button
					type="button"
					onclick={handleLogout}
					class="w-full flex items-center justify-center gap-2 text-rose-600 hover:bg-rose-50 px-3 py-2.5 rounded-xl text-sm font-bold cursor-pointer"
				>
					<LogOut class="w-4 h-4" />
					<span>{t('logout')}</span>
				</button>
			</div>
		</div>

		<button
			type="button"
			aria-label="Close menu"
			class="flex-1 cursor-default bg-transparent border-0"
			onclick={() => (open = false)}
		></button>
	</div>
{/if}
