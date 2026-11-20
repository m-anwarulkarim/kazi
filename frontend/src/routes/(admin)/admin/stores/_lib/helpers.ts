import { ApiError } from "$lib/api";
import { formatNumber } from "$lib/i18n/index.svelte.js";
import type { AdminStoreItem, BusinessTypeMeta, StoreStatus } from "./types";
import { BUSINESS_TYPE_MAP, STATUS_META } from "./constants";

export function extractArray<T>(raw: unknown, fallbackKeys: string[]): T[] {
  if (Array.isArray(raw)) return raw as T[];
  if (raw && typeof raw === "object") {
    const record = raw as Record<string, unknown>;
    for (const key of fallbackKeys) {
      if (Array.isArray(record[key])) {
        return record[key] as T[];
      }
    }
  }
  return [];
}

export function getErrorMessage(err: unknown, fallback: string): string {
  if (err instanceof ApiError && err.message) return err.message;
  if (err instanceof Error && err.message) return err.message;
  return fallback;
}

export function getBusinessTypeMeta(type?: string): BusinessTypeMeta {
  const key = (type || "restaurant").toLowerCase();
  return (
    BUSINESS_TYPE_MAP.get(key) ?? {
      value: key,
      label: type || "অন্যান্য",
      badgeClass:
        "bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700",
      avatarClass:
        "bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300",
    }
  );
}

export function getStatusMeta(status?: string) {
  const key = (status || "pending") as StoreStatus;
  return STATUS_META[key] ?? STATUS_META.pending;
}

export function getStoreZoneLabel(st: AdminStoreItem): string {
  return st.zone?.name || st.zone_name || st.city_name || "নির্ধারিত নয়";
}

export function formatRating(val?: number): string {
  const num = Number(val ?? 0);
  if (!Number.isFinite(num)) return formatNumber("0.0");
  return formatNumber(num.toFixed(1));
}

// Data Loading
