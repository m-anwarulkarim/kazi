<script lang="ts">
  import InviteWidget from "$lib/components/shared/invite-widget.svelte";
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
  }

  let { activeTab }: Props = $props();
</script>

<!-- ================================================ -->
<!-- TAB 8: REFER & EARN                              -->
<!-- ================================================ -->
{#if activeTab === 'referrals'}
	<div class="max-w-md mx-auto">
		<InviteWidget role="customer" />
	</div>
{/if}
