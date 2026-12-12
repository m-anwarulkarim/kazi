<script lang="ts">
	import { page } from '$app/state';
	import AdminProductForm from '../../_components/AdminProductForm.svelte';
</script>

<AdminProductForm mode="edit" catalogKind="store" productId={page.params.id} />
