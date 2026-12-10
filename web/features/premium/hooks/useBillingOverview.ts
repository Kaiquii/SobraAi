"use client";

import { useEffect, useState } from "react";

import { premiumApi } from "@/features/premium/api/premiumApi";
import { usePremiumAccessStore } from "@/features/premium/store/usePremiumAccessStore";
import type { BillingOverview } from "@/features/premium/types/premium";
import { getBrowserAuthSessionEpoch } from "@/lib/auth-cookie";

export function useBillingOverview() {
  const [overview, setOverview] = useState<BillingOverview | null>(null);
  const [error, setError] = useState(false);
  const [revision, setRevision] = useState(0);

  function refresh() {
    setError(false);
    setOverview(null);
    setRevision((value) => value + 1);
  }

  useEffect(() => {
    const controller = new AbortController();
    const epoch = getBrowserAuthSessionEpoch();
    const isCurrent = () => !controller.signal.aborted && epoch === getBrowserAuthSessionEpoch();
    void premiumApi.getBilling(controller.signal).then((data) => {
      if (!isCurrent()) return;
      usePremiumAccessStore.getState().accept(data.access, epoch);
      setOverview(data);
    }, () => {
      if (isCurrent()) setError(true);
    });
    function refreshRestoredPage(event: PageTransitionEvent) {
      if (event.persisted) setRevision((value) => value + 1);
    }
    function refreshVisiblePage() {
      if (document.visibilityState === "visible") setRevision((value) => value + 1);
    }
    window.addEventListener("pageshow", refreshRestoredPage);
    document.addEventListener("visibilitychange", refreshVisiblePage);
    return () => {
      controller.abort();
      window.removeEventListener("pageshow", refreshRestoredPage);
      document.removeEventListener("visibilitychange", refreshVisiblePage);
    };
  }, [revision]);

  return { overview, error, refresh };
}
