<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import {
		Card,
		CardHeader,
		CardTitle,
		CardContent
	} from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Mail,
		Server,
		ShieldCheck,
		Send,
		Save,
		ArrowLeft,
		Eye,
		EyeOff,
		CheckCircle2,
		AlertCircle,
		Sparkles,
		Loader2,
		Lock,
		User,
		Bell
	} from 'lucide-svelte';

	interface EmailSettingsResponse {
		enabled: boolean;
		host: string;
		port: number;
		username: string;
		has_password: boolean;
		from_email: string;
		from_name: string;
		encryption: 'starttls' | 'ssl' | 'none';
		send_welcome: boolean;
		send_order_confirmation: boolean;
		send_status_updates: boolean;
		is_configured: boolean;
	}

	let loading = $state(true);
	let saving = $state(false);
	let testing = $state(false);
	let showPassword = $state(false);

	let enabled = $state(false);
	let host = $state('smtp.gmail.com');
	let port = $state(587);
	let encryption = $state<'starttls' | 'ssl' | 'none'>('starttls');
	let username = $state('');
	let password = $state('');
	let hasSavedPassword = $state(false);
	let fromEmail = $state('');
	let fromName = $state('KAZI SuperApp');
	let sendWelcome = $state(true);
	let sendOrderConfirmation = $state(true);
	let sendStatusUpdates = $state(true);
	let isConfigured = $state(false);

	let testEmailTo = $state('');
	let lastTestResult = $state<{ ok: boolean; msg: string } | null>(null);

	const PRESETS = [
		{ name: 'Gmail (App Password)', host: 'smtp.gmail.com', port: 587, encryption: 'starttls' as const },
		{ name: 'cPanel / Custom Domain', host: 'mail.yourdomain.com', port: 465, encryption: 'ssl' as const },
		{ name: 'Zoho Mail', host: 'smtp.zoho.com', port: 465, encryption: 'ssl' as const },
		{ name: 'Brevo (Sendinblue)', host: 'smtp-relay.brevo.com', port: 587, encryption: 'starttls' as const },
		{ name: 'Mailtrap (Sandbox)', host: 'sandbox.smtp.mailtrap.io', port: 587, encryption: 'starttls' as const }
	];

	function applyPreset(preset: (typeof PRESETS)[number]) {
		host = preset.host;
		port = preset.port;
		encryption = preset.encryption;
		enabled = true;
		toast.info(`${preset.name} preset applied`);
	}

	async function loadSettings() {
		try {
			loading = true;
			const res = await api.get<EmailSettingsResponse>('/admin/email/settings');
			if (res.success && res.data) {
				const d = res.data;
				enabled = d.enabled;
				host = d.host || 'smtp.gmail.com';
				port = d.port || 587;
				encryption = (d.encryption as any) || 'starttls';
				username = d.username || '';
				hasSavedPassword = !!d.has_password;
				fromEmail = d.from_email || '';
				fromName = d.from_name || 'KAZI SuperApp';
				sendWelcome = d.send_welcome;
				sendOrderConfirmation = d.send_order_confirmation;
				sendStatusUpdates = d.send_status_updates;
				isConfigured = d.is_configured;
			}
		} catch {
			toast.error(t('p4_toast_e25e7dbf'));
		} finally {
			loading = false;
		}
	}

	async function saveSettings(e?: Event) {
		if (e) e.preventDefault();
		if (enabled && !host.trim()) {
			toast.error(t('p4_toast_3561c5a9'));
			return;
		}
		try {
			saving = true;
			const res = await api.put('/admin/email/settings', {
				enabled,
				host: host.trim(),
				port: Number(port) || 587,
				encryption,
				username: username.trim(),
				password: password.trim(),
				from_email: fromEmail.trim() || username.trim(),
				from_name: fromName.trim() || 'KAZI SuperApp',
				send_welcome: sendWelcome,
				send_order_confirmation: sendOrderConfirmation,
				send_status_updates: sendStatusUpdates
			});
			if (res.success) {
				toast.success(t('p4_toast_5db291a9'));
				if (password.trim()) {
					hasSavedPassword = true;
					password = '';
				}
				isConfigured = enabled && host.trim().length > 0;
			} else {
				toast.error(res.message || 'Problem saving settings');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Server error');
		} finally {
			saving = false;
		}
	}

	async function sendTestEmail() {
		if (!testEmailTo.trim() || !testEmailTo.includes('@')) {
			toast.error(t('p4_toast_8ea6f01a'));
			return;
		}
		try {
			testing = true;
			lastTestResult = null;
			const res = await api.post('/admin/email/test', { to: testEmailTo.trim() });
			if (res.success) {
				lastTestResult = { ok: true, msg: `Test email sent successfully to ${testEmailTo.trim()}!` };
				toast.success(t('p4_toast_7dbebf0c'));
			} else {
				lastTestResult = { ok: false, msg: res.message || 'Could not send test email' };
				toast.error(res.message || 'Test email failed');
			}
		} catch (err: any) {
			const msg = err?.message || 'Could not connect to SMTP server';
			lastTestResult = { ok: false, msg };
			toast.error(msg);
		} finally {
			testing = false;
		}
	}

	onMount(loadSettings);
</script>

<svelte:head>
	<title>SMTP Email Settings | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto pb-16">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div class="flex items-center gap-3">
			<a href="/admin/settings">
				<Button variant="outline" size="icon" class="rounded-xl h-10 w-10 cursor-pointer">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight">
						SMTP Email Configuration
					</h1>
					{#if isConfigured}
						<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
							<CheckCircle2 class="w-3 h-3 mr-1" /> Active
						</Badge>
					{:else}
						<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] font-bold">
							<AlertCircle class="w-3 h-3 mr-1" /> Not Configured
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					Send welcome emails and order confirmations via Gmail, cPanel, Zoho, or any SMTP server
				</p>
			</div>
		</div>
	</div>

	{#if loading}
		<div class="py-20 text-center space-y-3">
			<Loader2 class="w-8 h-8 text-[#5B4DFF] animate-spin mx-auto" />
			<p class="text-xs text-slate-500">Loading SMTP settings...</p>
		</div>
	{:else}
		<!-- Quick Provider Presets -->
		<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
			<CardContent class="p-4 space-y-2.5">
				<div class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300">
					<Sparkles class="w-3.5 h-3.5 text-[#5B4DFF]" />
					<span>Quick SMTP Presets (Set Host & Port in 1 click)</span>
				</div>
				<div class="flex flex-wrap gap-2">
					{#each PRESETS as preset}
						<button
							type="button"
							onclick={() => applyPreset(preset)}
							class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {host === preset.host
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
								: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
						>
							{preset.name}
						</button>
					{/each}
				</div>
			</CardContent>
		</Card>

		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- Main SMTP Form -->
			<form onsubmit={saveSettings} class="lg:col-span-2 space-y-6">
				<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
					<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
						<div class="flex items-center justify-between">
							<CardTitle class="text-sm font-black flex items-center gap-2">
								<Server class="w-4 h-4 text-[#5B4DFF]" />
								<span>SMTP Server Details</span>
							</CardTitle>
							<div class="flex items-center gap-2">
								<span class="text-xs font-bold {enabled ? 'text-emerald-600' : 'text-slate-400'}">
									{enabled ? 'Email Enabled' : 'Email Disabled'}
								</span>
								<Switch bind:checked={enabled} />
							</div>
						</div>
					</CardHeader>

					<CardContent class="p-5 space-y-4">
						<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
							<div class="sm:col-span-2 space-y-1.5">
								<label for="smtp_host" class="text-xs font-bold text-slate-700 dark:text-slate-300">
									SMTP Host *
								</label>
								<Input
									id="smtp_host"
									bind:value={host}
									placeholder="smtp.gmail.com"
									class="rounded-xl text-sm"
								/>
							</div>
							<div class="space-y-1.5">
								<label for="smtp_port" class="text-xs font-bold text-slate-700 dark:text-slate-300">
									Port *
								</label>
								<Input
									id="smtp_port"
									type="number"
									bind:value={port}
									placeholder="587"
									class="rounded-xl text-sm"
								/>
							</div>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
							<div class="space-y-1.5">
								<label for="smtp_enc" class="text-xs font-bold text-slate-700 dark:text-slate-300">
									Encryption
								</label>
								<select
									id="smtp_enc"
									bind:value={encryption}
									class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm font-medium"
								>
									<option value="starttls">STARTTLS (Port 587)</option>
									<option value="ssl">SSL / TLS (Port 465)</option>
									<option value="none">None (Port 25 / Local)</option>
								</select>
							</div>
							<div class="sm:col-span-2 space-y-1.5">
								<label for="smtp_user" class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1">
									<User class="w-3.5 h-3.5 text-slate-400" />
									<span>SMTP Username (Email)</span>
								</label>
								<Input
									id="smtp_user"
									bind:value={username}
									placeholder="yourname@gmail.com"
									class="rounded-xl text-sm"
								/>
							</div>
						</div>

						<div class="space-y-1.5">
							<label for="smtp_pass" class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center justify-between">
								<span class="flex items-center gap-1">
									<Lock class="w-3.5 h-3.5 text-slate-400" />
									<span>SMTP Password / App Password</span>
								</span>
								{#if hasSavedPassword}
									<span class="text-[10px] text-emerald-600 font-bold">Password saved (leave blank to keep unchanged)</span>
								{/if}
							</label>
							<div class="relative">
								<Input
									id="smtp_pass"
									type={showPassword ? 'text' : 'password'}
									bind:value={password}
									placeholder={hasSavedPassword ? '••••••••••••••••' : '16-character App Password or SMTP password'}
									class="rounded-xl text-sm pr-10"
								/>
								<button
									type="button"
									onclick={() => (showPassword = !showPassword)}
									class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 cursor-pointer"
								>
									{#if showPassword}
										<EyeOff class="w-4 h-4" />
									{:else}
										<Eye class="w-4 h-4" />
									{/if}
								</button>
							</div>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100 dark:border-slate-800">
							<div class="space-y-1.5">
								<label for="from_name" class="text-xs font-bold text-slate-700 dark:text-slate-300">
									From Name
								</label>
								<Input
									id="from_name"
									bind:value={fromName}
									placeholder="KAZI SuperApp"
									class="rounded-xl text-sm"
								/>
							</div>
							<div class="space-y-1.5">
								<label for="from_email" class="text-xs font-bold text-slate-700 dark:text-slate-300">
									From Email
								</label>
								<Input
									id="from_email"
									type="email"
									bind:value={fromEmail}
									placeholder="noreply@yourdomain.com"
									class="rounded-xl text-sm"
								/>
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- Auto-email toggles -->
				<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
					<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-black flex items-center gap-2">
							<Bell class="w-4 h-4 text-[#5B4DFF]" />
							<span>Automated Email Triggers</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-5 space-y-4">
						<div class="flex items-center justify-between gap-4">
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">New User Welcome Email</p>
								<p class="text-[11px] text-slate-500">Automatically send a welcome email when a customer registers with email</p>
							</div>
							<Switch bind:checked={sendWelcome} />
						</div>
						<div class="flex items-center justify-between gap-4 pt-3 border-t border-slate-100 dark:border-slate-800">
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">Order Confirmation & Invoice</p>
								<p class="text-[11px] text-slate-500">Send an email receipt with itemized list and total bill when an order is placed</p>
							</div>
							<Switch bind:checked={sendOrderConfirmation} />
						</div>
						<div class="flex items-center justify-between gap-4 pt-3 border-t border-slate-100 dark:border-slate-800">
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">Order Status Updates</p>
								<p class="text-[11px] text-slate-500">Send status notification email when delivery is completed</p>
							</div>
							<Switch bind:checked={sendStatusUpdates} />
						</div>
					</CardContent>
				</Card>

				<div class="flex justify-end">
					<Button
						type="submit"
						disabled={saving}
						class="bg-[#5B4DFF] hover:bg-indigo-700 text-white rounded-xl h-11 px-6 text-xs font-bold shadow-sm cursor-pointer"
					>
						{#if saving}
							<Loader2 class="w-4 h-4 mr-2 animate-spin" />
							Saving...
						{:else}
							<Save class="w-4 h-4 mr-2" />
							Save SMTP Settings
						{/if}
					</Button>
				</div>
			</form>

			<!-- Right Sidebar: Test Email & Setup Guide -->
			<div class="space-y-6">
				<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
					<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-black flex items-center gap-2">
							<Send class="w-4 h-4 text-emerald-600" />
							<span>Send Live Test Email</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-5 space-y-3">
						<p class="text-xs text-slate-500 leading-relaxed">
							Save your SMTP settings on the left first, then enter an email below to verify the connection.
						</p>
						<div class="space-y-1.5">
							<label for="test_to" class="text-xs font-bold text-slate-700 dark:text-slate-300">
								Recipient Email
							</label>
							<Input
								id="test_to"
								type="email"
								bind:value={testEmailTo}
								placeholder="test@example.com"
								class="rounded-xl text-sm"
							/>
						</div>
						<Button
							type="button"
							onclick={sendTestEmail}
							disabled={testing}
							class="w-full bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl h-10 text-xs font-bold cursor-pointer"
						>
							{#if testing}
								<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
								Sending...
							{:else}
								<Mail class="w-4 h-4 mr-1.5" />
								Send Test Email
							{/if}
						</Button>

						{#if lastTestResult}
							<div class="p-3 rounded-xl text-xs leading-relaxed border {lastTestResult.ok
								? 'bg-emerald-50 text-emerald-800 border-emerald-200'
								: 'bg-rose-50 text-rose-800 border-rose-200'}">
								<p class="font-bold mb-0.5">{lastTestResult.ok ? 'Succeeded' : 'Failed'}</p>
								<p class="break-words">{lastTestResult.msg}</p>
							</div>
						{/if}
					</CardContent>
				</Card>

				<Card class="rounded-2xl border-indigo-200/70 bg-indigo-50/40 dark:bg-indigo-950/20 shadow-2xs">
					<CardContent class="p-5 space-y-3">
						<div class="flex items-center gap-2 text-xs font-black text-indigo-900 dark:text-indigo-200">
							<ShieldCheck class="w-4 h-4 text-[#5B4DFF]" />
							<span>Gmail SMTP Setup Guide</span>
						</div>
						<ol class="text-[11px] text-slate-600 dark:text-slate-300 space-y-1.5 list-decimal list-inside leading-relaxed">
							<li>Enable <strong>2-Step Verification</strong> on your Google Account.</li>
							<li>Go to <strong>Security → App Passwords</strong> and generate a new 16-character password.</li>
							<li>Set Host: <code>smtp.gmail.com</code>, Port: <code>587</code>, Encryption: <code>STARTTLS</code>.</li>
							<li>Enter your Gmail as Username and the 16-character App Password as Password, then save.</li>
						</ol>
					</CardContent>
				</Card>
			</div>
		</div>
	{/if}
</div>
