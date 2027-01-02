/** Provider-level OpenCode fallback permission preference (absent/false = ask every time). */
export function normalizeAutoApprovePermissions(raw: unknown): Record<string, boolean> {
  if (!raw || typeof raw !== "object") return {};
  const out: Record<string, boolean> = {};
  for (const [provider, value] of Object.entries(raw as Record<string, unknown>)) {
    if (provider && typeof value === "boolean") out[provider] = value;
  }
  return out;
}

export function isOpenCodeProvider(providerId: string | undefined): boolean {
  return (providerId || "").trim().toLowerCase() === "opencode";
}

export function shouldShowFallbackPermission(
  providerId: string | undefined,
  hasNativePermissionOption: boolean,
): boolean {
  return isOpenCodeProvider(providerId) && !hasNativePermissionOption;
}

export function autoApproveForProvider(
  values: Record<string, boolean>,
  providerId: string | undefined,
): boolean {
  if (!providerId) return false;
  if (values[providerId] === true) return true;
  const wanted = providerId.trim().toLowerCase();
  return Object.entries(values).some(([key, value]) => key.trim().toLowerCase() === wanted && value === true);
}
