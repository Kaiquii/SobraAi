import type { PremiumAccess } from "@/features/premium/types/premium";

export type ProfileBadgeKind = "admin" | "premium" | "user";

export function getProfileAccessBadge(
  role: string | undefined,
  access: PremiumAccess | null,
): { kind: ProfileBadgeKind; label: string } {
  if ((access?.source ?? role) === "admin") {
    return { kind: "admin", label: "Administrador" };
  }

  if (access?.has_access) {
    return { kind: "premium", label: "Premium" };
  }

  return { kind: "user", label: "Usuário" };
}
