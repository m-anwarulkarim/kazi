<script lang="ts">
	import { page } from '$app/state';
	import BrandForm from '../../_components/BrandForm.svelte';
</script>

<BrandForm mode="edit" brandId={page.params.id ?? ''} />
