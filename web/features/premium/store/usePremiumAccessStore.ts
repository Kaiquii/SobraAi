"use client";

import { useEffect } from "react";
import { create } from "zustand";

import { premiumApi } from "@/features/premium/api/premiumApi";
import type { PremiumAccess } from "@/features/premium/types/premium";
import { getBrowserAuthSessionEpoch, getBrowserAuthToken } from "@/lib/auth-cookie";

type AccessState = {
  epoch: number;
  access: PremiumAccess | null;
  error: boolean;
  check: () => Promise<void>;
  accept: (access: PremiumAccess, epoch: number) => void;
};

export const usePremiumAccessStore = create<AccessState>((set) => {
  let pendingEpoch: number | null = null;
  let pending: Promise<void> | null = null;
  let revision = 0;

  return {
    epoch: -1,
    access: null,
    error: false,
    accept(access, epoch) {
      if (epoch !== getBrowserAuthSessionEpoch()) return;
      revision++;
      set({ epoch, access, error: false });
    },
    check() {
      const epoch = getBrowserAuthSessionEpoch();
      if (!getBrowserAuthToken()) return Promise.resolve();
      if (pendingEpoch === epoch && pending) return pending;

      set((state) => ({ epoch, access: state.epoch === epoch ? state.access : null, error: false }));
      pendingEpoch = epoch;
      const requestRevision = revision;
      const isCurrent = () => getBrowserAuthSessionEpoch() === epoch && requestRevision === revision;
      const request = premiumApi.getAccess().then(
        (access) => { if (isCurrent()) set({ access, error: false }); },
        () => { if (isCurrent()) set({ access: null, error: true }); },
      ).finally(() => {
        if (pending !== request) return;
        pendingEpoch = null;
        pending = null;
      });
      pending = request;
      return request;
    },
  };
});

export function usePremiumAccess() {
  const epoch = getBrowserAuthSessionEpoch();
  const access = usePremiumAccessStore((state) => state.epoch === epoch ? state.access : null);
  const error = usePremiumAccessStore((state) => state.epoch === epoch && state.error);
  const check = usePremiumAccessStore((state) => state.check);

  useEffect(() => {
    const refreshWhenVisible = () => {
      if (document.visibilityState === "visible") void check();
    };
    void check();
    document.addEventListener("visibilitychange", refreshWhenVisible);
    return () => document.removeEventListener("visibilitychange", refreshWhenVisible);
  }, [check, epoch]);

  return { access, error, check, showPremiumIndicator: access?.has_access === false };
}
