import { NextResponse } from "next/server";

import { requireAdminUserTarget } from "@/features/users/server/adminUserTarget";
import type { PremiumAccess } from "@/features/users/types/user";
import { backendApi } from "@/lib/server/backendApi";
import { backendErrorResponse } from "@/lib/server/routeError";

export async function GET(
  request: Request,
  context: { params: Promise<{ id: string }> },
) {
  const { id } = await context.params;
  const target = await requireAdminUserTarget(id);

  if (target.response) return target.response;

  try {
    const response = await backendApi.get<PremiumAccess>(
      `/admin/users/${target.id}/premium-access`,
      {
        headers: { Authorization: `Bearer ${target.token}` },
        signal: request.signal,
      },
    );

    return NextResponse.json(response.data);
  } catch (error) {
    return backendErrorResponse(error, "Não foi possível consultar o acesso Premium.");
  }
}
