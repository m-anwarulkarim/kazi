<script lang="ts">
	import { ShieldCheck } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { BASE_URL_HINTS } from '../_lib/constants';
	import { inputCls, labelCls } from '../_lib/styles';
	import type { Draft, GatewayId, PaymentMethodItem, SecretField } from '../_lib/types';
	import SecretField_ from './SecretField.svelte';

	let {
		draft = $bindable(),
		item,
		gateway
	}: { draft: Draft; item: PaymentMethodItem | null; gateway: GatewayId | null } = $props();

	const isSet = (f: SecretField) => item?.[`${f}_set`] === true;
	const last4 = (f: SecretField) => String(item?.[`${f}_last4`] ?? '');
	const hint = $derived(gateway ? BASE_URL_HINTS[gateway] : undefined);
</script>

<div class="space-y-5 p-5 rounded-xl bg-slate-50 dark:bg-slate-800/50 border border-slate-200 dark:border-slate-700">
	<div class="flex items-center gap-2 pb-3 border-b border-slate-200 dark:border-slate-700">
		<ShieldCheck class="w-5 h-5 text-[#7C3AED]" />
		<h3 class="text-sm font-semibold text-slate-900 dark:text-white">{t('pm_credentials')}</h3>
	</div>

	<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
		{#if gateway === 'sslcommerz'}
			<div>
				<label for="ssl-store-id" class={labelCls}>Store ID *</label>
				<input id="ssl-store-id" type="text" bind:value={draft.store_id} class={inputCls} />
			</div>
			<SecretField_ id="ssl-store-pass" label="Store Password" required isSet={isSet('store_pass')} last4={last4('store_pass')} bind:value={draft.secrets.store_pass} />
		{:else if gateway === 'bkash'}
			<SecretField_ id="bkash-app-key" label="App Key" required isSet={isSet('app_key')} last4={last4('app_key')} bind:value={draft.secrets.app_key} />
			<SecretField_ id="bkash-app-secret" label="App Secret" required isSet={isSet('app_secret')} last4={last4('app_secret')} bind:value={draft.secrets.app_secret} />
			<div>
				<label for="bkash-username" class={labelCls}>Merchant Username</label>
				<input id="bkash-username" type="text" bind:value={draft.username} class={inputCls} />
			</div>
			<SecretField_ id="bkash-password" label="Merchant Password" isSet={isSet('password')} last4={last4('password')} bind:value={draft.secrets.password} />
		{:else if gateway === 'nagad'}
			<div class="sm:col-span-2">
				<label for="nagad-merchant-id" class={labelCls}>Nagad Merchant ID *</label>
				<input id="nagad-merchant-id" type="text" bind:value={draft.merchant_id} class={inputCls} />
			</div>
			<div>
				<label for="nagad-pub-key" class={labelCls}>Nagad Public Key</label>
				<textarea
					id="nagad-pub-key"
					rows="3"
					bind:value={draft.public_key}
					placeholder="-----BEGIN PUBLIC KEY-----"
					class="w-full px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-mono"
				></textarea>
			</div>
			<SecretField_ id="nagad-priv-key" label="Merchant Private Key" required multiline placeholder="-----BEGIN RSA PRIVATE KEY-----" isSet={isSet('private_key')} last4={last4('private_key')} bind:value={draft.secrets.private_key} />
		{:else}
			<div>
				<label for="gen-store-id" class={labelCls}>Store ID / Merchant ID</label>
				<input id="gen-store-id" type="text" bind:value={draft.store_id} class={inputCls} />
			</div>
			<SecretField_ id="gen-secret" label="API Secret / Signature Key" isSet={isSet('store_pass')} last4={last4('store_pass')} bind:value={draft.secrets.store_pass} />
		{/if}

		{#if gateway !== 'nagad'}
			<div class="sm:col-span-2">
				<label for="gw-base-url" class={labelCls}>Base API URL</label>
				<input id="gw-base-url" type="text" bind:value={draft.base_url} class={inputCls} />
				{#if hint}
					<p class="text-[11px] text-slate-500 mt-1">{t('pm_base_url_hint', { sandbox: hint.sandbox, live: hint.live })}</p>
				{/if}
			</div>
		{/if}
	</div>
</div>
