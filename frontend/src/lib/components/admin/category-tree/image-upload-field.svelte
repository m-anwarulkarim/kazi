<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { toast } from 'svelte-sonner';
	import { ImageIcon, Loader2, Upload, X } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Field from '$lib/components/ui/field/index.js';

	/**
	 * One image field: upload a picture (it is resized and converted on the server) or paste a link.
	 * The result is just a URL string, so it fits any form that stores an image link.
	 */
	let {
		id,
		label,
		value = $bindable(''),
		error = '',
		folder = 'categories',
		isBn = false
	}: {
		id: string;
		label: string;
		value?: string;
		error?: string;
		folder?: string;
		isBn?: boolean;
	} = $props();

	let uploading = $state(false);
	let broken = $state(false);

	$effect(() => {
		void value;
		broken = false;
	});

	async function onFile(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploading = true;
		try {
			const form = new FormData();
			form.append('file', file);
			const res = await api.upload<{ url: string }>(`/upload?folder=${encodeURIComponent(folder)}`, form);
			if (res.success && res.data?.url) {
				value = res.data.url;
				toast.success(t('ui_image_uploaded_2'));
			} else {
				toast.error(res.error || res.message || (t('upload_failed')));
			}
		} catch (err) {
			toast.error(err instanceof Error && err.message ? err.message : t('upload_failed'));
		} finally {
			uploading = false;
			input.value = '';
		}
	}
</script>

<Field.Field data-invalid={error ? 'true' : undefined}>
	<Field.Label for={id}>{label}</Field.Label>
	<div class="flex items-center gap-2">
		<div class="relative size-10 shrink-0 overflow-hidden rounded-lg border border-border bg-muted flex items-center justify-center text-muted-foreground">
			<ImageIcon class="size-4" aria-hidden="true" />
			{#if value && !broken}
				<img src={mediaUrl(value)} alt="" class="absolute inset-0 size-full object-cover" onerror={() => (broken = true)} />
			{/if}
		</div>
		<Input {id} bind:value placeholder={t('ui_paste_a_link_or_upload')} aria-invalid={error ? 'true' : undefined} class="min-w-0 flex-1" />
		<Button type="button" variant="outline" size="sm" class="shrink-0 relative" disabled={uploading}>
			{#if uploading}<Loader2 class="animate-spin" />{:else}<Upload />{/if}
			<span>{t('ui_upload')}</span>
			<input type="file" accept="image/*" class="absolute inset-0 cursor-pointer opacity-0" onchange={onFile} aria-label={t('ui_upload_an_image')} disabled={uploading} />
		</Button>
		{#if value}
			<Button type="button" variant="ghost" size="icon-sm" class="shrink-0 text-muted-foreground" onclick={() => (value = '')} aria-label={t('ui_remove_image')}>
				<X />
			</Button>
		{/if}
	</div>
	{#if error}<Field.Error id="{id}-err" errors={[{ message: error }]} />{/if}
</Field.Field>
