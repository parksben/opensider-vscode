import { Check, Shield } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { Locale } from "../i18n";
import { t } from "../i18n";
import { COMPOSER_ICON_PX } from "../layout";
import { RippleButton } from "./RippleButton";
import { useRipple } from "../useRipple";

/**
 * OpenCode fallback permission control: rendered only when the Agent advertises no native
 * ACP `category: "permissions"` option. OpenCode's ACP currently exposes no permission
 * setting, so OpenSider offers an explicit, default-off one-time-approval preference.
 */
export function FallbackPermissionSelect({
  locale,
  autoApprove,
  iconOnly,
  onChange,
}: {
  locale: Locale;
  autoApprove: boolean;
  iconOnly: boolean;
  onChange: (autoApprove: boolean) => void;
}) {
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const { ripples, spawn, done } = useRipple();

  useEffect(() => {
    if (!open) return;
    const onPointer = (event: PointerEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKey = (event: globalThis.KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("pointerdown", onPointer);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("pointerdown", onPointer);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  const label = t(locale, "permissionMode");
  const options = [
    {
      id: "ask",
      name: t(locale, "permissionAskEveryTime"),
      desc: t(locale, "permissionAskEveryTimeHint"),
      active: !autoApprove,
    },
    {
      id: "auto",
      name: t(locale, "permissionAutoApprove"),
      desc: t(locale, "permissionAutoApproveHint"),
      active: autoApprove,
    },
  ];
  const current = options.find((option) => option.active) ?? options[0];
  const tip = `${label} — ${current.name}`;

  return (
    <div ref={rootRef} className="relative min-w-0 shrink max-w-full">
      <button
        type="button"
        title={tip}
        aria-label={tip}
        aria-expanded={open}
        onClick={() => setOpen((value) => !value)}
        onPointerDown={(event) => spawn(event)}
        className={`relative flex h-7 items-center gap-1 overflow-hidden whitespace-nowrap rounded-full text-[11px] text-[var(--muted)] hover:bg-[var(--hover)] ${
          iconOnly ? "w-7 justify-center px-0" : "w-fit max-w-full min-w-0 px-2"
        }`}
      >
        <Shield size={COMPOSER_ICON_PX} className="shrink-0" />
        {iconOnly ? null : (
          <span className="min-w-0 truncate">
            {label}: {current.name}
          </span>
        )}
        {ripples.map((ripple) => (
          <span
            key={ripple.id}
            className="cs-ripple"
            style={{ left: ripple.x, top: ripple.y, width: ripple.size, height: ripple.size }}
            onAnimationEnd={() => done(ripple.id)}
          />
        ))}
      </button>
      {open ? (
        <div className="absolute bottom-full left-0 z-[80] mb-1.5 w-64 max-w-[calc(100vw-2rem)] rounded-lg cs-edge bg-[var(--panel)] py-1 shadow-xl">
          <p className="px-2.5 py-1 text-[11px] text-[var(--muted)]">{label}</p>
          {options.map((option) => (
            <RippleButton
              key={option.id}
              title={`${option.name} — ${option.desc}`}
              onClick={() => {
                onChange(option.id === "auto");
                setOpen(false);
              }}
              className={`flex w-full items-start gap-1.5 px-2.5 py-1.5 text-left text-[12px] ${
                option.active ? "bg-[var(--hover-strong)] text-[var(--text)]" : "text-[var(--muted)] hover:text-[var(--text)]"
              }`}
            >
              <Check size={COMPOSER_ICON_PX} className={`mt-0.5 shrink-0 ${option.active ? "" : "opacity-0"}`} />
              <span className="min-w-0 flex-1">
                <span className="block truncate">{option.name}</span>
                <span className="mt-0.5 block text-[11px] leading-snug text-[var(--muted)]">{option.desc}</span>
              </span>
            </RippleButton>
          ))}
        </div>
      ) : null}
    </div>
  );
}
