<script lang="ts">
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
		toast.info(`${preset.name} প্রিসেট সেট করা হয়েছে`);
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
			toast.error('SMTP ইমেইল সেটিংস লোড করা যায়নি');
		} finally {
			loading = false;
		}
	}

	async function saveSettings(e?: Event) {
		if (e) e.preventDefault();
		if (enabled && !host.trim()) {
			toast.error('SMTP Host অবশ্যই দিতে হবে');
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
				toast.success('SMTP ইমেইল কনফিগারেশন সফলভাবে সংরক্ষিত হয়েছে!');
				if (password.trim()) {
					hasSavedPassword = true;
					password = '';
				}
				isConfigured = enabled && host.trim().length > 0;
			} else {
				toast.error(res.message || 'সেটিংস সেভ করতে সমস্যা হয়েছে');
			}
		} catch (err: any) {
			toast.error(err?.message || 'সার্ভার ত্রুটি');
		} finally {
			saving = false;
		}
	}

	async function sendTestEmail() {
		if (!testEmailTo.trim() || !testEmailTo.includes('@')) {
			toast.error('সঠিক ইমেইল ঠিকানা লিখুন');
			return;
		}
		try {
			testing = true;
			lastTestResult = null;
			const res = await api.post('/admin/email/test', { to: testEmailTo.trim() });
			if (res.success) {
				lastTestResult = { ok: true, msg: `${testEmailTo.trim()} ঠিকানায় টেস্ট ইমেইল সফলভাবে পাঠানো হয়েছে!` };
				toast.success('টেস্ট ইমেইল সফলভাবে পাঠানো হয়েছে!');
			} else {
				lastTestResult = { ok: false, msg: res.message || 'টেস্ট ইমেইল পাঠানো যায়নি' };
				toast.error(res.message || 'টেস্ট ইমেইল ব্যর্থ');
			}
		} catch (err: any) {
			const msg = err?.message || 'SMTP সার্ভারের সাথে সংযোগ করা যায়নি';
			lastTestResult = { ok: false, msg };
			toast.error(msg);
		} finally {
			testing = false;
		}
	}

	onMount(loadSettings);
</script>

<svelte:head>
	<title>SMTP ইমেইল সেটিংস | KAZI Admin</title>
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
						SMTP ইমেইল কনফিগারেশন
					</h1>
					{#if isConfigured}
						<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
							<CheckCircle2 class="w-3 h-3 mr-1" /> সক্রিয়
						</Badge>
					{:else}
						<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] font-bold">
							<AlertCircle class="w-3 h-3 mr-1" /> কনফিগার বাকি
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					Gmail, cPanel, Zoho বা যেকোনো SMTP সার্ভার দিয়ে ওয়েলকাম মেইল ও অর্ডার কনফার্মেশন পাঠান
				</p>
			</div>
		</div>
	</div>

	{#if loading}
		<div class="py-20 text-center space-y-3">
			<Loader2 class="w-8 h-8 text-[#5B4DFF] animate-spin mx-auto" />
			<p class="text-xs text-slate-500">SMTP সেটিংস লোড হচ্ছে...</p>
		</div>
	{:else}
		<!-- Quick Provider Presets -->
		<Card class="rounded-2xl border-slate-200/80 shadow-2xs">
			<CardContent class="p-4 space-y-2.5">
				<div class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300">
					<Sparkles class="w-3.5 h-3.5 text-[#5B4DFF]" />
					<span>কুইক SMTP প্রিসেট (১ ক্লিকে Host ও Port সেট করুন)</span>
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
								<span>SMTP সার্ভার বিবরণ</span>
							</CardTitle>
							<div class="flex items-center gap-2">
								<span class="text-xs font-bold {enabled ? 'text-emerald-600' : 'text-slate-400'}">
									{enabled ? 'ইমেইল চালু' : 'ইমেইল বন্ধ'}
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
									<span>SMTP Username (ইমেইল)</span>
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
									<span class="text-[10px] text-emerald-600 font-bold">পাসওয়ার্ড সংরক্ষিত আছে (না বদলালে খালি রাখুন)</span>
								{/if}
							</label>
							<div class="relative">
								<Input
									id="smtp_pass"
									type={showPassword ? 'text' : 'password'}
									bind:value={password}
									placeholder={hasSavedPassword ? '••••••••••••••••' : '১৬ অক্ষরের App Password বা SMTP পাসওয়ার্ড'}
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
									প্রেরকের নাম (From Name)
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
									প্রেরকের ইমেইল (From Email)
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
							<span>স্বয়ংক্রিয় ইমেইল ট্রিগার</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-5 space-y-4">
						<div class="flex items-center justify-between gap-4">
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">নতুন ইউজার ওয়েলকাম মেইল</p>
								<p class="text-[11px] text-slate-500">কাস্টমার ইমেইল দিয়ে রেজিস্টার করলে স্বয়ংক্রিয় স্বাগতম মেইল যাবে</p>
							</div>
							<Switch bind:checked={sendWelcome} />
						</div>
						<div class="flex items-center justify-between gap-4 pt-3 border-t border-slate-100 dark:border-slate-800">
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">অর্ডার কনফার্মেশন ও ইনভয়েস</p>
								<p class="text-[11px] text-slate-500">অর্ডার প্লেস হলে আইটেম তালিকা ও মোট বিলসহ ইমেইল রসিদ যাবে</p>
							</div>
							<Switch bind:checked={sendOrderConfirmation} />
						</div>
						<div class="flex items-center justify-between gap-4 pt-3 border-t border-slate-100 dark:border-slate-800">
							<div>
								<p class="text-xs font-bold text-slate-900 dark:text-white">অর্ডার স্ট্যাটাস আপডেট</p>
								<p class="text-[11px] text-slate-500">ডেলিভারি সম্পন্ন হলে স্ট্যাটাস নোটিফিকেশন ইমেইল</p>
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
							সংরক্ষণ হচ্ছে...
						{:else}
							<Save class="w-4 h-4 mr-2" />
							SMTP সেটিংস সেভ করুন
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
							<span>লাইভ টেস্ট ইমেইল পাঠান</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-5 space-y-3">
						<p class="text-xs text-slate-500 leading-relaxed">
							আগে বাম দিকের ফর্ম থেকে SMTP তথ্য সেভ করুন, তারপর নিচে একটি ইমেইল দিয়ে সংযোগ যাচাই করুন।
						</p>
						<div class="space-y-1.5">
							<label for="test_to" class="text-xs font-bold text-slate-700 dark:text-slate-300">
								প্রাপকের ইমেইল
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
								পাঠানো হচ্ছে...
							{:else}
								<Mail class="w-4 h-4 mr-1.5" />
								টেস্ট ইমেইল পাঠান
							{/if}
						</Button>

						{#if lastTestResult}
							<div class="p-3 rounded-xl text-xs leading-relaxed border {lastTestResult.ok
								? 'bg-emerald-50 text-emerald-800 border-emerald-200'
								: 'bg-rose-50 text-rose-800 border-rose-200'}">
								<p class="font-bold mb-0.5">{lastTestResult.ok ? 'সফল হয়েছে' : 'ব্যর্থ হয়েছে'}</p>
								<p class="break-words">{lastTestResult.msg}</p>
							</div>
						{/if}
					</CardContent>
				</Card>

				<Card class="rounded-2xl border-indigo-200/70 bg-indigo-50/40 dark:bg-indigo-950/20 shadow-2xs">
					<CardContent class="p-5 space-y-3">
						<div class="flex items-center gap-2 text-xs font-black text-indigo-900 dark:text-indigo-200">
							<ShieldCheck class="w-4 h-4 text-[#5B4DFF]" />
							<span>Gmail SMTP সেটআপ গাইড</span>
						</div>
						<ol class="text-[11px] text-slate-600 dark:text-slate-300 space-y-1.5 list-decimal list-inside leading-relaxed">
							<li>আপনার Google Account-এ <strong>2-Step Verification</strong> চালু করুন।</li>
							<li><strong>Security → App Passwords</strong> থেকে একটি নতুন ১৬-অক্ষরের পাসওয়ার্ড তৈরি করুন।</li>
							<li>Host: <code>smtp.gmail.com</code>, Port: <code>587</code>, Encryption: <code>STARTTLS</code> দিন।</li>
							<li>Username-এ আপনার Gmail এবং Password-এ ১৬-অক্ষরের App Password বসিয়ে সেভ করুন।</li>
						</ol>
					</CardContent>
				</Card>
			</div>
		</div>
	{/if}
</div>
