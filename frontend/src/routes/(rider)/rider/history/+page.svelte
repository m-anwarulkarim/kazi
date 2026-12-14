<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '$lib/api';
  import { i18n, formatPrice, t} from '$lib/i18n/index.svelte.js';
  import { toast } from 'svelte-sonner';
  import { ArrowLeft, CheckCircle2, History } from 'lucide-svelte';

  interface DeliveryHistory {
    id: string;
    order_number: string;
    delivery_address: string;
    merchant?: { business_name?: string };
    grand_total: number;
    total_amount?: number;
    created_at: string;
    delivered_at?: string;
    status: string;
    tip_amount?: number;
  }

  let history = $state<DeliveryHistory[]>([]);
  let loading = $state(true);

  async function load() {
    try {
      const res = await api.get<DeliveryHistory[]>('/logistics/drivers/deliveries?limit=50');
      if (res.success && Array.isArray(res.data)) history = res.data;
      else toast.error(res.message || (t('failed_to_load_history')));
    } catch {
      toast.error(t('server_connection_failed'));
    } finally {
      loading = false;
    }
  }

  onMount(load);

  const bn = $derived(i18n.isBangla);
</script>

<svelte:head>
  <title>{t('delivery_history')} | KAZI Rider</title>
</svelte:head>

<div class="space-y-6 max-w-5xl">
  <div class="flex items-center gap-3">
    <a href="/rider" class="flex items-center gap-1.5 text-xs font-bold text-muted-foreground hover:text-foreground transition-colors">
      <ArrowLeft class="w-3.5 h-3.5" />
      {t('back_to_dashboard')}
    </a>
  </div>

  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-black text-foreground flex items-center gap-2">
        <History class="w-6 h-6 text-primary" />
        {t('delivery_history')}
      </h1>
      <p class="text-xs text-muted-foreground mt-1">{t('your_completed_deliveries')}</p>
    </div>
    {#if !loading}
      <span class="text-xs font-bold text-muted-foreground">{history.length} {t('deliveries')}</span>
    {/if}
  </div>

  <div class="rounded-2xl border border-border bg-background shadow-xs overflow-hidden">
    {#if loading}
      <div class="divide-y divide-border">
        {#each [1,2,3,4,5] as _}
          <div class="p-4 flex items-center gap-3">
            <div class="w-8 h-8 rounded-xl bg-muted animate-pulse shrink-0"></div>
            <div class="flex-1 space-y-2">
              <div class="h-3 w-32 rounded-full bg-muted animate-pulse"></div>
              <div class="h-3 w-48 rounded-full bg-muted animate-pulse"></div>
            </div>
            <div class="h-4 w-16 rounded-full bg-muted animate-pulse"></div>
          </div>
        {/each}
      </div>
    {:else if history.length === 0}
      <div class="py-16 text-center space-y-2">
        <History class="w-10 h-10 text-muted-foreground/70 mx-auto" />
        <p class="text-sm font-bold text-muted-foreground">{t('no_deliveries_yet_18')}</p>
      </div>
    {:else}
      <div class="divide-y divide-border">
        {#each history as hist (hist.id)}
          {@const histTotal = hist.grand_total ?? hist.total_amount ?? 0}
          <div class="p-4 flex items-center justify-between gap-3 hover:bg-muted/60 transition-colors">
            <div class="flex items-center gap-3 min-w-0">
              <div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
                <CheckCircle2 class="w-4 h-4" />
              </div>
              <div class="min-w-0">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="text-xs font-mono font-bold text-foreground">#{hist.order_number}</span>
                  {#if hist.merchant?.business_name}
                    <span class="text-[11px] font-semibold text-primary">{hist.merchant.business_name}</span>
                  {/if}
                  <span class="text-[10px] text-muted-foreground font-mono">
                    {new Date(hist.delivered_at ?? hist.created_at).toLocaleDateString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US')}
                  </span>
                </div>
                <p class="text-[11px] text-muted-foreground truncate mt-0.5">{hist.delivery_address}</p>
              </div>
            </div>
            <div class="text-right shrink-0">
              <div class="text-xs font-mono font-bold text-foreground">{formatPrice(Math.round(histTotal / 100))}</div>
              {#if hist.tip_amount && hist.tip_amount > 0}
                <div class="text-[10px] text-primary font-bold">+{formatPrice(Math.round(hist.tip_amount / 100))} {t('tip')}</div>
              {/if}
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</div>
