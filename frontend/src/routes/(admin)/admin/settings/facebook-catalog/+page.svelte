<script lang="ts">
	import SettingsEditor from '$lib/components/admin/settings-editor.svelte';
	import { SETTINGS_SCHEMAS } from '$lib/config/settings-schemas';
</script>

<SettingsEditor schema={SETTINGS_SCHEMAS['facebook-catalog']} />
