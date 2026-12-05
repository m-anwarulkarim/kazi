<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { toast } from 'svelte-sonner';
	import { Loader2, LogOut } from 'lucide-svelte';
	import { removeCurrentPushToken } from '$lib/utils/push-notifications';
	import { getRefreshTokenValue } from '$lib/auth/tab-session';

	onMount(async () => {
		try {
			const refreshToken = getRefreshTokenValue();
			if (auth.token) {
				await removeCurrentPushToken().catch(() => {});
				await api.post('/auth/logout', { refresh_token: refreshToken || '' }).catch(() => {});
			}
		} finally {
			auth.logout();
			toast.success(t('p4_toast_0c1510eb'));
			goto('/auth/login', { replaceState: true });
		}
	});
</script>

<svelte:head>
	<title>লগআউট হচ্ছে... | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-[60vh] flex flex-col items-center justify-center gap-4 px-4">
	<div class="w-14 h-14 rounded-2xl bg-violet-100 dark:bg-violet-500/20 flex items-center justify-center text-violet-600 dark:text-violet-400">
		<LogOut class="w-7 h-7" />
	</div>
	<div class="flex items-center gap-2 text-slate-700 dark:text-slate-200 font-bold text-base">
		<Loader2 class="w-4 h-4 animate-spin text-violet-600" />
		<span>সেশন নিরাপদে লগআউট হচ্ছে...</span>
	</div>
</div>
