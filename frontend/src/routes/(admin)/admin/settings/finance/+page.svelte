<script lang="ts">
	import SettingsEditor from '$lib/components/admin/settings-editor.svelte';
	import { SETTINGS_SCHEMAS } from '$lib/config/settings-schemas';
</script>

<svelte:head>
	<title>Payout & Finance Controls | KAZI Admin</title>
</svelte:head>

<SettingsEditor schema={SETTINGS_SCHEMAS['finance']} />
