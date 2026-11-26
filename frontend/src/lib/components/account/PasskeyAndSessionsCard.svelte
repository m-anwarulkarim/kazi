<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { isPasskeySupported, createBrowserPasskey } from '$lib/auth/passkey';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Fingerprint,
		KeyRound,
		Laptop,
		Smartphone,
		Trash2,
		ShieldCheck,
		LogOut,
		Plus,
		RefreshCw,
		AlertCircle
	} from 'lucide-svelte';

	interface PasskeyItem {
		id: string;
		device_name: string;
		sign_count: number;
		created_at: string;
		last_used_at?: string | null;
	}

	interface SessionItem {
		id: string;
		device_name: string;
		user_agent: string;
		ip_address?: string | null;
		is_current: boolean;
		expires_at: string;
		created_at: string;
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let passkeys = $state<PasskeyItem[]>([]);
	let sessions = $state<SessionItem[]>([]);
	let webAuthnReady = $state(false);

	let deviceLabel = $state('');
	let registering = $state(false);

	let deletePasskeyTarget = $state<PasskeyItem | null>(null);
	let deletingPasskey = $state(false);

	let revokeSessionTarget = $state<SessionItem | null>(null);
	let revokingOthersOpen = $state(false);
	let revoking = $state(false);

	function formatDateTime(iso?: string | null): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleString(isBn ? 'bn-BD' : 'en-US', {
			dateStyle: 'medium',
			timeStyle: 'short'
		});
	}

	export async function refresh() {
		loading = true;
		try {
			const [pkRes, sesRes] = await Promise.all([
				api.get<PasskeyItem[]>('/auth/passkeys'),
				api.get<SessionItem[]>('/auth/sessions')
			]);
			if (pkRes.success) passkeys = pkRes.data || [];
			if (sesRes.success) sessions = sesRes.data || [];
		} catch {
			toast.error('Failed to load security settings');
		} finally {
			loading = false;
		}
	}

	async function registerPasskey(e: SubmitEvent) {
		e.preventDefault();
		if (!webAuthnReady) {
			toast.error('Passkeys are not supported in this browser');
			return;
		}
		registering = true;
		try {
			const optRes = await api.post<{ challenge_id: string; options: any }>('/auth/passkeys/register/options', {});
			if (!optRes.success || !optRes.data?.options) {
				toast.error(optRes.error || ('Failed to start passkey setup'));
				return;
			}
			const cred = await createBrowserPasskey(optRes.data.options);
			const verifyRes = await api.post('/auth/passkeys/register/verify', {
				challenge_id: optRes.data.challenge_id,
				credential_id: cred.credential_id,
				public_key: cred.public_key,
				client_data_json: cred.client_data_json,
				transports: cred.transports,
				device_name: deviceLabel.trim()
			});
			if (verifyRes.success) {
				toast.success('Passkey added successfully!');
				deviceLabel = '';
				await refresh();
			} else {
				toast.error(verifyRes.error || ('Failed to verify passkey'));
			}
		} catch (err: any) {
			toast.error(err?.message || ('Passkey setup cancelled or failed'));
		} finally {
			registering = false;
		}
	}

	async function confirmDeletePasskey() {
		if (!deletePasskeyTarget) return;
		deletingPasskey = true;
		try {
			const res = await api.delete(`/auth/passkeys/${deletePasskeyTarget.id}`);
			if (res.success) {
				toast.success('Passkey removed');
				deletePasskeyTarget = null;
				await refresh();
			} else {
				toast.error(res.error || ('Failed to remove passkey'));
			}
		} finally {
			deletingPasskey = false;
		}
	}

	async function confirmRevokeSingle() {
		if (!revokeSessionTarget) return;
		revoking = true;
		try {
			const res = await api.delete(`/auth/sessions/${revokeSessionTarget.id}`);
			if (res.success) {
				toast.success('Device signed out');
				revokeSessionTarget = null;
				await refresh();
			} else {
				toast.error(res.error || ('Failed to revoke session'));
			}
		} finally {
			revoking = false;
		}
	}

	async function confirmRevokeOthers() {
		revoking = true;
		try {
			const res = await api.post('/auth/sessions/revoke-others', {});
			if (res.success) {
				toast.success('Signed out all other devices');
				revokingOthersOpen = false;
				await refresh();
			} else {
				toast.error(res.error || ('Failed to sign out other devices'));
			}
		} finally {
			revoking = false;
		}
	}

	onMount(() => {
		webAuthnReady = isPasskeySupported();
		refresh();
	});
</script>

<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
	<!-- Passkeys / Biometrics Card -->
	<Card class="rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
		<CardHeader class="border-b border-slate-100 dark:border-slate-800/80 pb-4">
			<div class="flex items-start justify-between gap-3">
				<div>
					<CardTitle class="text-base sm:text-lg font-extrabold flex items-center gap-2 text-slate-900 dark:text-white">
						<Fingerprint class="w-5 h-5 text-[#00EB79]" />
						{'Passkeys & Biometric Login'}
					</CardTitle>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
						{'Sign in passwordlessly using Fingerprint, FaceID, or hardware security keys'}
					</p>
				</div>
				<Badge variant="outline" class="shrink-0 text-[11px] font-bold border-emerald-200 text-emerald-700 dark:text-emerald-300 bg-emerald-50/70 dark:bg-emerald-950/40">
					P-256 WebAuthn
				</Badge>
			</div>
		</CardHeader>

		<CardContent class="p-5 space-y-5">
			{#if !webAuthnReady}
				<div class="rounded-2xl border border-amber-200 bg-amber-50 dark:bg-amber-950/30 dark:border-amber-800 p-3.5 flex items-start gap-2.5 text-xs text-amber-800 dark:text-amber-300">
					<AlertCircle class="w-4 h-4 shrink-0 mt-0.5" />
					<span>
						{'WebAuthn Passkeys require a supported modern browser over HTTPS or localhost.'}
					</span>
				</div>
			{/if}

			<form onsubmit={registerPasskey} class="flex flex-col sm:flex-row gap-2.5">
				<div class="flex-1">
					<Label for="passkey-label" class="sr-only">Device Name</Label>
					<Input
						id="passkey-label"
						bind:value={deviceLabel}
						placeholder={'Device label (e.g. My Laptop TouchID)'}
						class="h-10 rounded-xl text-xs sm:text-sm"
						disabled={registering || !webAuthnReady}
					/>
				</div>
				<Button
					type="submit"
					disabled={registering || !webAuthnReady}
					class="h-10 px-4 rounded-xl bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-bold text-xs gap-1.5 shrink-0 cursor-pointer"
				>
					{#if registering}
						<RefreshCw class="w-3.5 h-3.5 animate-spin" />
						<span>{'Enrolling...'}</span>
					{:else}
						<Plus class="w-3.5 h-3.5" />
						<span>{'Add Passkey'}</span>
					{/if}
				</Button>
			</form>

			{#if loading}
				<div class="space-y-2.5">
					{#each [1, 2] as _}
						<div class="h-16 rounded-2xl bg-slate-100 dark:bg-slate-800 animate-pulse"></div>
					{/each}
				</div>
			{:else if passkeys.length === 0}
				<div class="rounded-2xl border border-dashed border-slate-200 dark:border-slate-700 p-6 text-center space-y-2">
					<KeyRound class="w-8 h-8 text-slate-400 mx-auto" />
					<p class="text-xs font-semibold text-slate-700 dark:text-slate-300">
						{'No passkeys registered yet'}
					</p>
					<p class="text-[11px] text-slate-500">
						{'Register a passkey for fast, phishing-resistant sign-ins.'}
					</p>
				</div>
			{:else}
				<div class="space-y-2.5">
					{#each passkeys as pk (pk.id)}
						<div class="flex items-center justify-between gap-3 p-3.5 rounded-2xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/60">
							<div class="flex items-center gap-3 min-w-0">
								<div class="w-9 h-9 rounded-xl bg-emerald-100 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-300 flex items-center justify-center shrink-0">
									<Fingerprint class="w-4 h-4" />
								</div>
								<div class="min-w-0">
									<p class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white truncate">{pk.device_name}</p>
									<p class="text-[11px] text-slate-500 truncate">
										{'Added:'} {formatDateTime(pk.created_at)} ·
										{'Uses:'} {pk.sign_count}
									</p>
								</div>
							</div>
							<Button
								variant="ghost"
								size="icon-sm"
								onclick={() => (deletePasskeyTarget = pk)}
								aria-label="Remove passkey"
								class="text-rose-600 hover:text-rose-700 hover:bg-rose-50 dark:hover:bg-rose-950/40 shrink-0 cursor-pointer"
							>
								<Trash2 class="w-4 h-4" />
							</Button>
						</div>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>

	<!-- Active Device Sessions Card -->
	<Card class="rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
		<CardHeader class="border-b border-slate-100 dark:border-slate-800/80 pb-4">
			<div class="flex flex-wrap items-center justify-between gap-3">
				<div>
					<CardTitle class="text-base sm:text-lg font-extrabold flex items-center gap-2 text-slate-900 dark:text-white">
						<Laptop class="w-5 h-5 text-indigo-500" />
						{'Active Device Sessions'}
					</CardTitle>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
						{'Review and remotely sign out browsers or devices signed into your account'}
					</p>
				</div>
				{#if sessions.filter((s) => !s.is_current).length > 0}
					<Button
						variant="outline"
						size="sm"
						onclick={() => (revokingOthersOpen = true)}
						class="rounded-xl text-xs font-bold text-rose-600 border-rose-200 hover:bg-rose-50 dark:border-rose-900 dark:hover:bg-rose-950/40 gap-1.5 cursor-pointer"
					>
						<LogOut class="w-3.5 h-3.5" />
						{'Sign Out Others'}
					</Button>
				{/if}
			</div>
		</CardHeader>

		<CardContent class="p-5 space-y-3">
			{#if loading}
				<div class="space-y-2.5">
					{#each [1, 2, 3] as _}
						<div class="h-16 rounded-2xl bg-slate-100 dark:bg-slate-800 animate-pulse"></div>
					{/each}
				</div>
			{:else if sessions.length === 0}
				<div class="rounded-2xl border border-dashed border-slate-200 dark:border-slate-700 p-6 text-center space-y-2">
					<ShieldCheck class="w-8 h-8 text-slate-400 mx-auto" />
					<p class="text-xs text-slate-500">
						{'No active sessions recorded'}
					</p>
				</div>
			{:else}
				<div class="space-y-2.5 max-h-[380px] overflow-y-auto pr-1">
					{#each sessions as ses (ses.id)}
						{@const isMobile = /android|iphone|ipad|mobile/i.test(ses.user_agent || ses.device_name)}
						<div
							class="flex items-center justify-between gap-3 p-3.5 rounded-2xl border transition-colors {ses.is_current
								? 'border-emerald-300 dark:border-emerald-800 bg-emerald-50/40 dark:bg-emerald-950/20'
								: 'border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/60'}"
						>
							<div class="flex items-center gap-3 min-w-0">
								<div class="w-9 h-9 rounded-xl bg-slate-200/70 dark:bg-slate-800 text-slate-700 dark:text-slate-300 flex items-center justify-center shrink-0">
									{#if isMobile}
										<Smartphone class="w-4 h-4" />
									{:else}
										<Laptop class="w-4 h-4" />
									{/if}
								</div>
								<div class="min-w-0">
									<div class="flex items-center gap-2 flex-wrap">
										<p class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white truncate">{ses.device_name}</p>
										{#if ses.is_current}
											<Badge class="bg-[#00EB79] text-[#04110D] text-[10px] font-extrabold px-2 py-0">
												{'Current'}
											</Badge>
										{/if}
									</div>
									<p class="text-[11px] text-slate-500 truncate mt-0.5">
										IP: {ses.ip_address || 'Unknown'} · {'Signed in:'} {formatDateTime(ses.created_at)}
									</p>
								</div>
							</div>
							{#if !ses.is_current}
								<Button
									variant="outline"
									size="sm"
									onclick={() => (revokeSessionTarget = ses)}
									class="rounded-xl text-[11px] font-bold text-rose-600 border-rose-200 hover:bg-rose-50 shrink-0 cursor-pointer"
								>
									{'Revoke'}
								</Button>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>
</div>

<!-- Remove Passkey Dialog -->
<Dialog.Root open={!!deletePasskeyTarget} onOpenChange={(o) => !o && (deletePasskeyTarget = null)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{'Remove Passkey'}</Dialog.Title>
			<Dialog.Description class="text-xs pt-1">
				{isBn
					? `আপনি কি "${deletePasskeyTarget?.device_name}" Passkey-টি মুছে ফেলতে চান? পরে চাইলে আবার যোগ করতে পারবেন।`
					: `Remove passkey "${deletePasskeyTarget?.device_name}"? You will no longer be able to sign in with it unless re-added.`}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="gap-2 pt-2">
			<Button variant="outline" onclick={() => (deletePasskeyTarget = null)} class="rounded-xl text-xs cursor-pointer">
				{'Cancel'}
			</Button>
			<Button variant="destructive" onclick={confirmDeletePasskey} disabled={deletingPasskey} class="rounded-xl text-xs font-bold cursor-pointer">
				{deletingPasskey ? ('Removing...') : ('Remove')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Revoke Single Session Dialog -->
<Dialog.Root open={!!revokeSessionTarget} onOpenChange={(o) => !o && (revokeSessionTarget = null)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{'Sign Out Device'}</Dialog.Title>
			<Dialog.Description class="text-xs pt-1">
				{isBn
					? `"${revokeSessionTarget?.device_name}" ডিভাইসটির সক্রিয় সেশন বন্ধ করতে চান?`
					: `Sign out "${revokeSessionTarget?.device_name}" (${revokeSessionTarget?.ip_address || 'Unknown IP'})?`}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="gap-2 pt-2">
			<Button variant="outline" onclick={() => (revokeSessionTarget = null)} class="rounded-xl text-xs cursor-pointer">
				{'Cancel'}
			</Button>
			<Button variant="destructive" onclick={confirmRevokeSingle} disabled={revoking} class="rounded-xl text-xs font-bold cursor-pointer">
				{revoking ? ('Signing out...') : ('Sign Out')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Revoke All Other Sessions Dialog -->
<Dialog.Root open={revokingOthersOpen} onOpenChange={(o) => (revokingOthersOpen = o)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{'Sign Out All Other Devices?'}</Dialog.Title>
			<Dialog.Description class="text-xs pt-1">
				{'This will immediately terminate every active session except your current device.'}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="gap-2 pt-2">
			<Button variant="outline" onclick={() => (revokingOthersOpen = false)} class="rounded-xl text-xs cursor-pointer">
				{'Cancel'}
			</Button>
			<Button variant="destructive" onclick={confirmRevokeOthers} disabled={revoking} class="rounded-xl text-xs font-bold cursor-pointer">
				{revoking ? ('Revoking...') : ('Sign Out All Others')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
