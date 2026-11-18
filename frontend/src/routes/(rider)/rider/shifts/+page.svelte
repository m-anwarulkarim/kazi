<script lang="ts">
  import { onMount } from "svelte";
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import {
    Calendar,
    Clock,
    Zap,
    CheckCircle2,
    MapPin,
    ShieldCheck,
  } from "lucide-svelte";

  interface ShiftSlot {
    id: string;
    dayKey: "today" | "tomorrow";
    dateLabel: string;
    dateLabelBn: string;
    window: string;
    windowBn: string;
    zone: string;
    zoneBn: string;
    bonus: string;
    bonusBn: string;
    isPeak: boolean;
    spotsLeft: number;
    booked: boolean;
  }

  const STORAGE_KEY = "kazi_rider_booked_shifts_v1";

  let shifts = $state<ShiftSlot[]>([
    {
      id: "s1",
      dayKey: "today",
      dateLabel: "Morning Shift",
      dateLabelBn: "সকাল শিফট",
      window: "08:00 AM – 12:00 PM",
      windowBn: "সকাল ৮:০০ – দুপুর ১২:০০",
      zone: "Dhanmondi & Mohammadpur",
      zoneBn: "ধানমন্ডি ও মোহাম্মদপুর",
      bonus: "+৳150",
      bonusBn: "+৳১৫০",
      isPeak: false,
      spotsLeft: 6,
      booked: false,
    },
    {
      id: "s2",
      dayKey: "today",
      dateLabel: "Lunch Peak",
      dateLabelBn: "লাঞ্চ পিক",
      window: "12:00 PM – 04:00 PM",
      windowBn: "দুপুর ১২:০০ – বিকাল ৪:০০",
      zone: "Gulshan & Banani",
      zoneBn: "গুলশান ও বনানী",
      bonus: "+৳350 (1.3x)",
      bonusBn: "+৳৩৫০ (১.৩x)",
      isPeak: true,
      spotsLeft: 3,
      booked: true,
    },
    {
      id: "s3",
      dayKey: "today",
      dateLabel: "Dinner Super Peak",
      dateLabelBn: "ডিনার সুপার পিক",
      window: "07:00 PM – 11:00 PM",
      windowBn: "সন্ধ্যা ৭:০০ – রাত ১১:০০",
      zone: "Dhanmondi & Uttara",
      zoneBn: "ধানমন্ডি ও উত্তরা",
      bonus: "+৳500 (1.5x)",
      bonusBn: "+৳৫০০ (১.৫x)",
      isPeak: true,
      spotsLeft: 2,
      booked: false,
    },
    {
      id: "s4",
      dayKey: "tomorrow",
      dateLabel: "Lunch Peak",
      dateLabelBn: "লাঞ্চ পিক",
      window: "12:00 PM – 04:00 PM",
      windowBn: "দুপুর ১২:০০ – বিকাল ৪:০০",
      zone: "Mirpur 10 & 11",
      zoneBn: "মিরপুর ১০ ও ১১",
      bonus: "+৳300 (1.25x)",
      bonusBn: "+৳৩০০ (১.২৫x)",
      isPeak: true,
      spotsLeft: 5,
      booked: false,
    },
    {
      id: "s5",
      dayKey: "tomorrow",
      dateLabel: "Evening Snacks",
      dateLabelBn: "বিকাল স্ন্যাকস",
      window: "04:00 PM – 07:00 PM",
      windowBn: "বিকাল ৪:০০ – সন্ধ্যা ৭:০০",
      zone: "Bashundhara R/A",
      zoneBn: "বসুন্ধরা আবাসিক এলাকা",
      bonus: "+৳200",
      bonusBn: "+৳২০০",
      isPeak: false,
      spotsLeft: 8,
      booked: false,
    },
    {
      id: "s6",
      dayKey: "tomorrow",
      dateLabel: "Dinner Super Peak",
      dateLabelBn: "ডিনার সুপার পিক",
      window: "07:00 PM – 11:30 PM",
      windowBn: "সন্ধ্যা ৭:০০ – রাত ১১:৩০",
      zone: "Gulshan & Baridhara",
      zoneBn: "গুলশান ও বারিধারা",
      bonus: "+৳550 (1.5x)",
      bonusBn: "+৳৫৫০ (১.৫x)",
      isPeak: true,
      spotsLeft: 4,
      booked: false,
    },
  ]);

  let filterDay = $state<"all" | "today" | "tomorrow">("all");
  let visibleShifts = $derived(
    filterDay === "all" ? shifts : shifts.filter((s) => s.dayKey === filterDay),
  );
  let bookedCount = $derived(shifts.filter((s) => s.booked).length);

  function dayLabel(key: "all" | "today" | "tomorrow") {
    if (i18n.isBangla) {
      return key === "all" ? "সব" : key === "today" ? "আজ" : "আগামীকাল";
    }
    return key === "all" ? "All" : key === "today" ? "Today" : "Tomorrow";
  }

  function toggleShift(id: string) {
    shifts = shifts.map((s) => {
      if (s.id !== id) return s;
      const next = !s.booked;
      const label = i18n.isBangla ? s.dateLabelBn : s.dateLabel;
      const win = i18n.isBangla ? s.windowBn : s.window;
      toast.success(
        next
          ? i18n.isBangla
            ? `${label} (${win}) শিফট বুক করা হয়েছে!`
            : `Booked ${label} (${win}) shift!`
          : i18n.isBangla
            ? `${label} শিফট বাতিল করা হয়েছে`
            : `Cancelled ${label} shift`,
      );
      return {
        ...s,
        booked: next,
        spotsLeft: next ? Math.max(0, s.spotsLeft - 1) : s.spotsLeft + 1,
      };
    });
    if (typeof window !== "undefined") {
      const bookedIds = shifts.filter((s) => s.booked).map((s) => s.id);
      localStorage.setItem(STORAGE_KEY, JSON.stringify(bookedIds));
    }
  }

  onMount(() => {
    if (typeof window !== "undefined") {
      try {
        const raw = localStorage.getItem(STORAGE_KEY);
        if (raw) {
          const ids: string[] = JSON.parse(raw);
          shifts = shifts.map((s) => ({ ...s, booked: ids.includes(s.id) }));
        }
      } catch {
        // ignore
      }
    }
  });
</script>

<svelte:head>
  <title
    >{i18n.isBangla ? "শিফট বুকিং ও ক্যালেন্ডার" : "Shift Booking & Calendar"} |
    KAZI Rider</title
  >
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto">
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
    <div>
      <h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
        <Calendar class="w-6 h-6 text-emerald-600" />
        <span
          >{i18n.isBangla
            ? "শিফট বুকিং ও পিক-আওয়ার ক্যালেন্ডার"
            : "Shift Booking & Peak-Hour Calendar"}</span
        >
      </h1>
      <p class="text-xs text-slate-500 mt-1">
        {i18n.isBangla
          ? "পিক-আওয়ার শিফট আগে থেকে বুক করে নিশ্চিত সার্জ বোনাস ও অগ্রাধিকার অর্ডার পান"
          : "Pre-book peak-hour shifts for guaranteed surge bonuses and priority dispatch"}
      </p>
    </div>
    <Badge
      class="bg-emerald-100 text-emerald-800 px-3 py-1.5 text-xs font-bold"
    >
      <ShieldCheck class="w-4 h-4 mr-1.5" />
      {i18n.isBangla
        ? `বুকড শিফট: ${formatNumber(bookedCount)} টি`
        : `Booked Shifts: ${bookedCount}`}
    </Badge>
  </div>

  <div class="flex items-center gap-2">
    {#each ["all", "today", "tomorrow"] as d}
      <button
        type="button"
        onclick={() => (filterDay = d as "all" | "today" | "tomorrow")}
        class="px-4 py-1.5 rounded-full text-xs font-bold cursor-pointer transition-all {filterDay ===
        d
          ? 'bg-emerald-600 text-white shadow-xs'
          : 'bg-white border border-slate-200/80 text-slate-600 hover:bg-slate-50'}"
      >
        {dayLabel(d as "all" | "today" | "tomorrow")}
      </button>
    {/each}
  </div>

  <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
    {#each visibleShifts as shift}
      <Card
        class="rounded-2xl border {shift.booked
          ? 'border-emerald-300 bg-emerald-50/30'
          : 'border-slate-200/80'}"
      >
        <CardContent class="p-5 space-y-3">
          <div class="flex items-start justify-between gap-2">
            <div>
              <div class="flex items-center gap-2">
                <Badge variant="outline" class="text-[10px] font-bold"
                  >{dayLabel(shift.dayKey)}</Badge
                >
                {#if shift.isPeak}
                  <Badge
                    class="bg-rose-100 text-rose-700 text-[10px] font-bold"
                  >
                    <Zap class="w-3 h-3 mr-0.5" />
                    {i18n.isBangla ? "পিক আওয়ার" : "Peak Hour"}
                  </Badge>
                {/if}
              </div>
              <h3 class="text-base font-black text-slate-900 mt-1.5">
                {i18n.isBangla ? shift.dateLabelBn : shift.dateLabel}
              </h3>
            </div>
            <div class="text-right">
              <div class="text-xs font-black text-emerald-600">
                {i18n.isBangla ? shift.bonusBn : shift.bonus}
              </div>
              <div class="text-[10px] text-slate-400">
                {i18n.isBangla ? "গ্যারান্টিড বোনাস" : "Guaranteed Bonus"}
              </div>
            </div>
          </div>

          <div class="space-y-1 text-xs text-slate-600">
            <div class="flex items-center gap-1.5">
              <Clock class="w-3.5 h-3.5 text-slate-400" />
              <span class="font-semibold"
                >{i18n.isBangla ? shift.windowBn : shift.window}</span
              >
            </div>
            <div class="flex items-center gap-1.5">
              <MapPin class="w-3.5 h-3.5 text-slate-400" />
              <span>{i18n.isBangla ? shift.zoneBn : shift.zone}</span>
            </div>
          </div>

          <div
            class="flex items-center justify-between pt-2 border-t border-slate-100"
          >
            <span class="text-[11px] font-semibold text-slate-500">
              {i18n.isBangla
                ? `বাকি স্লট: ${formatNumber(shift.spotsLeft)} টি`
                : `${shift.spotsLeft} spots left`}
            </span>
            <Button
              size="sm"
              variant={shift.booked ? "outline" : "default"}
              onclick={() => toggleShift(shift.id)}
              class="rounded-xl text-xs font-bold cursor-pointer {shift.booked
                ? 'border-emerald-300 text-emerald-700'
                : 'bg-emerald-600 hover:bg-emerald-700 text-white'}"
            >
              {#if shift.booked}
                <CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
                {i18n.isBangla ? "বুকড — বাতিল করুন" : "Booked — Cancel"}
              {:else}
                {i18n.isBangla ? "শিফট বুক করুন" : "Book Shift"}
              {/if}
            </Button>
          </div>
        </CardContent>
      </Card>
    {/each}
  </div>
</div>
