<script lang="ts">
	import { page } from '$app/state';
	import AdminProductForm from '../../../products/_components/AdminProductForm.svelte';
</script>

<AdminProductForm mode="edit" catalogKind="master" productId={page.params.id} />
