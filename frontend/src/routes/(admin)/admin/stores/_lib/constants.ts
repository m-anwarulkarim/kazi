import type { BusinessTypeMeta, StoreStatus } from "./types";

export const BUSINESS_TYPES: BusinessTypeMeta[] = [
  {
    value: "restaurant",
    label: "Restaurant",
    badgeClass:
      "bg-orange-50 text-orange-700 border-orange-200 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/30",
    avatarClass:
      "bg-orange-50 text-orange-600 dark:bg-orange-500/15 dark:text-orange-300",
  },
  {
    value: "grocery",
    label: "Grocery",
    badgeClass:
      "bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30",
    avatarClass:
      "bg-emerald-50 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-300",
  },
  {
    value: "pharmacy",
    label: "Pharmacy",
    badgeClass:
      "bg-cyan-50 text-cyan-700 border-cyan-200 dark:bg-cyan-500/15 dark:text-cyan-300 dark:border-cyan-500/30",
    avatarClass:
      "bg-cyan-50 text-cyan-600 dark:bg-cyan-500/15 dark:text-cyan-300",
  },
  {
    value: "fashion",
    label: "Fashion",
    badgeClass:
      "bg-pink-50 text-pink-700 border-pink-200 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/30",
    avatarClass:
      "bg-pink-50 text-pink-600 dark:bg-pink-500/15 dark:text-pink-300",
  },
  {
    value: "electronics",
    label: "Electronics",
    badgeClass:
      "bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/30",
    avatarClass:
      "bg-blue-50 text-blue-600 dark:bg-blue-500/15 dark:text-blue-300",
  },
  {
    value: "retail",
    label: "Retail Shop",
    badgeClass:
      "bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-500/15 dark:text-indigo-300 dark:border-indigo-500/30",
    avatarClass:
      "bg-indigo-50 text-indigo-600 dark:bg-indigo-500/15 dark:text-indigo-300",
  },
  {
    value: "cloud_kitchen",
    label: "Cloud Kitchen",
    badgeClass:
      "bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30",
    avatarClass:
      "bg-amber-50 text-amber-600 dark:bg-amber-500/15 dark:text-amber-300",
  },
  {
    value: "dark_store",
    label: "Dark Store",
    badgeClass:
      "bg-purple-50 text-purple-700 border-purple-200 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/30",
    avatarClass:
      "bg-purple-50 text-purple-600 dark:bg-purple-500/15 dark:text-purple-300",
  },
];

export const BUSINESS_TYPE_MAP = new Map<string, BusinessTypeMeta>(
  BUSINESS_TYPES.map((item) => [item.value, item]),
);

export const STATUS_META: Record<
  StoreStatus,
  { label: string; badgeClass: string; dotClass: string }
> = {
  active: {
    label: "Active",
    badgeClass:
      "bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30",
    dotClass: "bg-emerald-500",
  },
  pending: {
    label: "Pending",
    badgeClass:
      "bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30",
    dotClass: "bg-amber-500",
  },
  suspended: {
    label: "Suspended",
    badgeClass:
      "bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30",
    dotClass: "bg-rose-500",
  },
  closed: {
    label: "Closed",
    badgeClass:
      "bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700",
    dotClass: "bg-slate-400",
  },
};
