<script lang="ts">
  import { ShoppingBag, Store, Bike, Headphones, Truck, Megaphone } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import GlassPanel from "$lib/components/admin/viz/glass-panel.svelte";

  const items = [
    { href: "/admin/orders", icon: ShoppingBag, tone: "violet", label: "dash_qa_orders" },
    { href: "/admin/stores", icon: Store, tone: "amber", label: "dash_qa_stores" },
    { href: "/admin/fleet", icon: Bike, tone: "emerald", label: "dash_qa_fleet" },
    { href: "/admin/support-tickets", icon: Headphones, tone: "blue", label: "dash_qa_support" },
    { href: "/admin/courier-hub", icon: Truck, tone: "cyan", label: "dash_qa_courier" },
    { href: "/admin/campaigns", icon: Megaphone, tone: "fuchsia", label: "dash_qa_campaigns" },
  ];
</script>

<GlassPanel title={t("dash_quick_actions")} bodyClass="p-4 sm:p-5">
  <div class="grid grid-cols-3 sm:grid-cols-6 gap-2 sm:gap-3">
    {#each items as it (it.href)}
      <a href={it.href} class="group flex flex-col items-center gap-2 rounded-2xl p-3 text-center transition-colors hover:bg-slate-50">
        <span class="kz-tile-icon kz-tone-{it.tone} w-12 h-12 rounded-2xl grid place-items-center text-white transition-transform group-hover:-translate-y-0.5"><it.icon class="w-5 h-5" /></span>
        <span class="text-[11px] font-semibold text-slate-700 leading-tight">{t(it.label)}</span>
      </a>
    {/each}
  </div>
</GlassPanel>
