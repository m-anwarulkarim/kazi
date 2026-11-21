<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { describeAuthFailure, type AuthFeedback } from '$lib/auth/login-feedback';
	import { Loader2 } from 'lucide-svelte';

	interface Props {
		onSuccess: () => void;
		onFeedback: (f: AuthFeedback | null) => void;
	}

	let { onSuccess, onFeedback }: Props = $props();

	const bn = $derived(i18n.isBangla);
	let clientId = $state<string>(
		(typeof import.meta !== 'undefined' && (import.meta.env?.PUBLIC_GOOGLE_CLIENT_ID || import.meta.env?.VITE_GOOGLE_CLIENT_ID)) || ''
	);
	let enabled = $state(true); // admin switch (settings → social-login); fails open
	let ready = $state(false); // config loaded
	let busy = $state(false);
	let rendered = $state(false);
	let wrapper = $state<HTMLDivElement>();
	let timer: ReturnType<typeof setTimeout> | null = null;
	let tries = 0;

	function claimsOf(token: string): Record<string, string> | null {
		try {
			const b64 = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/');
			return JSON.parse(decodeURIComponent(atob(b64).split('').map((c) => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2)).join('')));
		} catch {
			return null;
		}
	}

	async function onCredential(response: { credential?: string }) {
		const idToken = response?.credential;
		if (!idToken) {
			onFeedback(describeAuthFailure({ code: 'google_auth_failed' }, bn));
			return;
		}
		busy = true;
		try {
			const c = claimsOf(idToken);
			const result = await auth.googleLogin({
				id_token: idToken,
				email: c?.email || '',
				full_name: c?.name || c?.given_name || '',
				avatar_url: c?.picture || ''
			});
			if (result.success) {
				toast.success(bn ? 'Google দিয়ে লগইন হয়েছে!' : 'Signed in with Google!');
				onSuccess();
			} else {
				onFeedback(describeAuthFailure({ status: result.status, code: result.code ?? 'google_auth_failed', message: result.error }, bn));
			}
		} catch {
			onFeedback(describeAuthFailure({ status: 0, code: 'google_auth_failed' }, bn));
		} finally {
			busy = false;
		}
	}

	function setup() {
		const google = (window as any).google;
		if (!google?.accounts?.id) {
			// the Google script loads async; try for ~10 s, then give up quietly
			if (++tries < 20) timer = setTimeout(setup, 500);
			return;
		}
		try {
			google.accounts.id.initialize({ client_id: clientId, callback: onCredential, auto_select: false, cancel_on_tap_outside: true });
			if (wrapper) {
				wrapper.innerHTML = '';
				google.accounts.id.renderButton(wrapper, { theme: 'outline', size: 'large', width: 340, text: 'continue_with', shape: 'rectangular', logo_alignment: 'left' });
				rendered = true;
			}
		} catch (e) {
			console.warn('Google Sign-In init error:', e);
		}
	}

	onMount(() => {
		(async () => {
			if (!clientId) {
				try {
					const res = await api.get<{ google_client_id: string }>('/auth/config');
					if (res.success && res.data?.google_client_id) clientId = res.data.google_client_id;
				} catch {
					/* no Google */
				}
			}
			try {
				const s = await api.get<Record<string, Record<string, any>>>('/settings/public');
				if (s.success && s.data?.['social-login']) enabled = s.data['social-login'].google_enabled !== false;
			} catch {
				/* keep default */
			}
			ready = true;
			if (clientId && enabled) setup();
		})();
		return () => {
			if (timer) clearTimeout(timer);
		};
	});

	// Nothing is shown unless Google can actually work: no Client ID means no button (and no developer hint for customers).
	const show = $derived(ready && enabled && Boolean(clientId));
</script>

{#if show}
	<div class="relative my-6">
		<div class="absolute inset-0 flex items-center"><div class="w-full border-t border-slate-200 dark:border-white/10"></div></div>
		<div class="relative flex justify-center text-xs">
			<span class="bg-white px-3 font-bold text-slate-400 dark:bg-slate-900 dark:text-slate-500">{bn ? 'অথবা' : 'or'}</span>
		</div>
	</div>
	<div class="flex min-h-[44px] w-full items-center justify-center" aria-busy={busy}>
		<div bind:this={wrapper} class="flex w-full justify-center"></div>
		{#if busy}
			<span class="ml-2 inline-flex items-center gap-2 text-xs font-semibold text-slate-500" role="status">
				<Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />{bn ? 'Google-এর সাথে সংযোগ হচ্ছে…' : 'Connecting to Google…'}
			</span>
		{:else if !rendered}
			<span class="text-xs text-slate-400">{bn ? 'Google বোতাম লোড হচ্ছে…' : 'Loading Google button…'}</span>
		{/if}
	</div>
{/if}
