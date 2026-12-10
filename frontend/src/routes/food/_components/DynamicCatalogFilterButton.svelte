<script module lang="ts">
  export type { CatalogFilterItem } from "$lib/components/shared/DynamicCatalogFilterButton.svelte";
</script>

<script lang="ts">
  import SharedDynamicCatalogFilterButton, {
    type CatalogFilterItem,
  } from "$lib/components/shared/DynamicCatalogFilterButton.svelte";

  let {
    selectedSlugs = $bindable<string[]>([]),
    onchange,
  }: {
    selectedSlugs?: string[];
    onchange?: (slugs: string[], activeItems: CatalogFilterItem[]) => void;
  } = $props();
</script>

<SharedDynamicCatalogFilterButton
  vertical="food"
  bind:selectedSlugs
  {onchange}
/>
