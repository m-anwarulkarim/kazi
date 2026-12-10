<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { adminBranding } from '$lib/stores/admin-branding.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Flame, Upload, Trash2, Save, ArrowLeft, Image as ImageIcon, Loader2, CheckCircle2 } from 'lucide-svelte';

	let logoUrl = $state('');
	let brandName = $state('KAZI SUPERAPP');
	let subtitle = $state('Admin Dashboard');
	let uploading = $state(false);
	let saving = $state(false);
	let savedBadge = $state(false);
	let fileInput = $state<HTMLInputElement | null>(null);

	onMount(async () => {
		await adminBranding.load(true);
		logoUrl = adminBranding.logoUrl;
		brandName = adminBranding.brandName;
		subtitle = adminBranding.subtitle;
	});

	async function handleLogoUpload(event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error('Logo image must be under 5MB');
			return;
		}
		uploading = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=general', fd);
			if (res.success && res.data?.url) {
				logoUrl = res.data.url;
				// Auto-save immediately so the new logo persists across reloads without extra clicks
				const ok = await adminBranding.save({
					logo_url: logoUrl,
					brand_name: brandName,
					subtitle
				});
				if (ok) {
					savedBadge = true;
					toast.success('Logo uploaded and saved!');
				} else {
					toast.error('Logo uploaded, but failed to save branding');
				}
			} else {
				toast.error(res.message || 'Failed to upload logo');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to upload logo');
		} finally {
			uploading = false;
			input.value = '';
		}
	}

	async function handleSave() {
		saving = true;
		try {
			const ok = await adminBranding.save({
				logo_url: logoUrl,
				brand_name: brandName,
				subtitle
			});
			if (ok) {
				savedBadge = true;
				toast.success('Admin panel logo & branding saved!');
			} else {
				toast.error('Failed to save branding');
			}
		} catch {
			toast.error('Failed to save branding');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Logo & Branding | KAZI Admin</title>
</svelte:head>

<div class="max-w-3xl mx-auto space-y-6">
	<div class="flex items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<a
				href="/admin/settings"
				class="w-9 h-9 rounded-xl border border-slate-200 bg-white hover:bg-slate-50 flex items-center justify-center text-slate-600"
				aria-label="Back to settings"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<h1 class="text-xl font-extrabold text-slate-900 dark:text-white">Admin Panel Logo & Branding</h1>
				<p class="text-xs text-slate-500">Customize the sidebar brand logo, name, and subtitle across the Admin Panel</p>
			</div>
		</div>
	</div>

	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800">
		<CardHeader>
			<CardTitle class="text-base font-bold flex items-center gap-2">
				<ImageIcon class="w-4 h-4 text-[#5B4DFF]" />
				<span>Brand Identity</span>
			</CardTitle>
		</CardHeader>
		<CardContent class="space-y-6">
			<!-- Live Preview -->
			<div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-950 border border-slate-200/80 dark:border-slate-800 flex items-center justify-between gap-4 flex-wrap">
				<div class="flex items-center gap-3">
					<div class="w-12 h-12 rounded-2xl overflow-hidden bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shrink-0">
						{#if logoUrl}
							<img src={logoUrl} alt="Brand Logo" class="w-full h-full object-cover" />
						{:else}
							<Flame class="w-6 h-6" />
						{/if}
					</div>
					<div>
						<div class="font-extrabold text-slate-900 dark:text-white text-sm flex items-center gap-1.5">
							<span>{brandName || 'KAZI SUPERAPP'}</span>
							<span class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-violet-100 text-[#5B4DFF] font-black">PRO</span>
						</div>
						<div class="text-[11px] text-slate-400 font-medium">{subtitle || 'Admin Dashboard'}</div>
					</div>
				</div>

				<div class="flex items-center gap-2">
					<input
						bind:this={fileInput}
						type="file"
						accept="image/png,image/jpeg,image/webp"
						class="hidden"
						onchange={handleLogoUpload}
					/>
					<Button
						type="button"
						variant="outline"
						size="sm"
						disabled={uploading}
						onclick={() => fileInput?.click()}
						class="h-9 rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
					>
						{#if uploading}
							<Loader2 class="w-3.5 h-3.5 animate-spin" />
							<span>Uploading...</span>
						{:else}
							<Upload class="w-3.5 h-3.5" />
							<span>Upload Logo</span>
						{/if}
					</Button>
					{#if logoUrl}
						<Button
							type="button"
							variant="outline"
							size="sm"
							onclick={() => (logoUrl = '')}
							class="h-9 rounded-xl text-xs font-bold text-rose-600 hover:text-rose-700 gap-1 cursor-pointer"
						>
							<Trash2 class="w-3.5 h-3.5" />
							<span>Reset</span>
						</Button>
					{/if}
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div class="sm:col-span-2">
					<label for="brand-logo-url" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
						Logo Image URL (or upload above)
					</label>
					<Input
						id="brand-logo-url"
						bind:value={logoUrl}
						placeholder="https://... or /uploads/branding/..."
						class="h-10 rounded-xl text-xs font-mono"
					/>
				</div>
				<div>
					<label for="brand-name" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
						Brand Name
					</label>
					<Input id="brand-name" bind:value={brandName} placeholder="KAZI SUPERAPP" class="h-10 rounded-xl text-xs font-bold" />
				</div>
				<div>
					<label for="brand-subtitle" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
						Dashboard Subtitle
					</label>
					<Input id="brand-subtitle" bind:value={subtitle} placeholder="Admin Dashboard" class="h-10 rounded-xl text-xs" />
				</div>
			</div>

			<div class="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-slate-800">
				<div>
					{#if savedBadge}
						<span class="inline-flex items-center gap-1.5 text-xs font-bold text-emerald-600">
							<CheckCircle2 class="w-4 h-4" />
							Saved & active across Admin Panel
						</span>
					{/if}
				</div>
				<Button onclick={handleSave} disabled={saving} class="h-10 px-5 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold gap-1.5 cursor-pointer">
					<Save class="w-4 h-4" />
					<span>{saving ? 'Saving...' : 'Save Branding'}</span>
				</Button>
			</div>
		</CardContent>
	</Card>
</div>
