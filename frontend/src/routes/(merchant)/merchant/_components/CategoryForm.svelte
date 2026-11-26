<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { untrack } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';

	interface CategoryFormState {
		name: string;
		name_bn: string;
		sort_order: number | '';
	}

	interface Props {
		initial: CategoryFormState;
		submitLabel: string;
		saving?: boolean;
		onsubmit: (payload: { name: string; name_bn: string; sort_order: number }) => void;
		oncancel: () => void;
	}

	let { initial, submitLabel, saving = false, onsubmit, oncancel }: Props = $props();

	let form = $state<CategoryFormState>(untrack(() => ({ ...initial })));

	const inputCls = 'w-full h-10 px-3 rounded-xl border border-slate-200 text-sm bg-white focus:border-[#5B4DFF] focus:outline-none';
	const labelCls = 'text-xs font-bold text-slate-700 block mb-1';

	function submit(e: Event) {
		e.preventDefault();
		const name = form.name.trim();
		if (name.length < 2) {
			toast.error(t('p4_toast_d63ebab2'));
			return;
		}
		const sort = Number(form.sort_order);
		onsubmit({
			name,
			name_bn: form.name_bn.trim() || name,
			sort_order: form.sort_order === '' || !Number.isFinite(sort) ? 0 : Math.round(sort)
		});
	}
</script>

<form onsubmit={submit} class="max-w-2xl space-y-6">
	<section class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-4 shadow-xs">
		<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
			<div>
				<label for="cf-name" class={labelCls}>ক্যাটাগরির নাম (English) *</label>
				<input id="cf-name" bind:value={form.name} placeholder="e.g. Biryani" class={inputCls} />
			</div>
			<div>
				<label for="cf-name-bn" class={labelCls}>ক্যাটাগরির নাম (বাংলা)</label>
				<input id="cf-name-bn" bind:value={form.name_bn} placeholder="যেমন: বিরিয়ানি" class={inputCls} />
			</div>
		</div>
		<div class="md:w-1/2">
			<label for="cf-sort" class={labelCls}>ক্রম (সংখ্যা যত ছোট, তত আগে দেখাবে)</label>
			<input id="cf-sort" type="number" min="0" bind:value={form.sort_order} class="{inputCls} font-mono" />
		</div>
	</section>

	<div class="flex justify-end gap-2">
		<Button type="button" variant="outline" size="sm" onclick={oncancel} class="rounded-xl text-xs cursor-pointer">
			বাতিল
		</Button>
		<Button
			type="submit"
			size="sm"
			disabled={saving}
			class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
		>
			{saving ? 'সংরক্ষণ হচ্ছে...' : submitLabel}
		</Button>
	</div>
</form>
