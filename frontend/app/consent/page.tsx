"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { ShieldCheck } from "lucide-react";
import { api } from "@/lib/api";
import { useAuth } from "@/components/custom/AuthGate";
import { Button } from "@/components/ui/button";

const CONSENT_POINTS = [
  "AI MED собирает и обрабатывает медицинские данные, которые вы загружаете или вводите сами.",
  "Сервис формирует информационную сводку и не является медицинским заключением, диагнозом или назначением.",
  "Сервис не анализирует снимки (ЭКГ, УЗИ, КТ, МРТ, рентген) и не даёт рекомендаций по лечению или отмене препаратов.",
  "Значения, распознанные автоматически, попадают в сводку только после вашего подтверждения.",
  "Сервис собирает обезличенную статистику использования (без медицинских значений) для улучшения работы.",
  "Вы можете в любой момент выгрузить или удалить свои данные и аккаунт.",
];

export default function ConsentPage() {
  const router = useRouter();
  const { me, refresh } = useAuth();
  const [agreed, setAgreed] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const accept = async () => {
    if (!agreed) return;
    setError("");
    setBusy(true);
    try {
      await api.post("/api/consent", { version: "1.1" });
      await refresh();
      router.replace("/");
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const logout = async () => {
    try {
      await api.post("/api/auth/logout");
    } catch {}
    await refresh();
    router.replace("/login");
  };

  return (
    <div className="relative flex min-h-screen items-center justify-center bg-background px-4 py-12 sm:px-6">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-[radial-gradient(700px_420px_at_80%_0%,rgba(204,138,143,.16),transparent_65%),radial-gradient(600px_380px_at_0%_100%,rgba(107,163,214,.11),transparent_65%)]"
      />
      <div className="relative w-full max-w-3xl">
        <div className="surface grain overflow-hidden">
          <div className="flex items-center justify-between gap-4 border-b border-border/55 bg-[#f0e8de]/70 px-6 py-5 dark:bg-white/[0.04] sm:px-8">
            <div className="flex items-center gap-3.5">
              <span className="well flex h-12 w-12 items-center justify-center rounded-2xl">
                <ShieldCheck className="h-5 w-5 text-primary" />
              </span>
              <div>
                <span className="eyebrow block">Перед началом</span>
                <h1 className="mt-1 text-xl font-black tracking-[-0.02em] text-foreground sm:text-2xl">
                  Согласие на обработку данных
                </h1>
                <p className="mt-1 text-sm text-muted-foreground">
                  {me?.email ? `Аккаунт: ${me.email}` : "Перед началом работы"}
                </p>
              </div>
            </div>
            <img
              src="/brand/aivita/mascot-128.jpg"
              alt=""
              width={128}
              height={128}
              className="hidden h-16 w-16 rounded-2xl object-cover object-[50%_18%] shadow-[0_0_0_1px_rgba(150,134,116,.18)] sm:block"
            />
          </div>

          <div className="p-6 sm:p-8">
            <p className="mb-5 text-sm leading-relaxed text-muted-foreground">
              Чтобы начать пользоваться сервисом, ознакомьтесь с условиями и
              подтвердите согласие.
            </p>

            <ul className="mb-6 grid gap-3">
              {CONSENT_POINTS.map((point, i) => (
                <li key={i} className="flex items-start gap-3">
                  <span className="mt-1.5 h-1.5 w-1.5 flex-shrink-0 rounded-full bg-primary" />
                  <span className="text-sm font-medium leading-relaxed text-foreground/86">
                    {point}
                  </span>
                </li>
              ))}
            </ul>

            <label className="mb-6 flex cursor-pointer items-start gap-3 rounded-2xl bg-[#f0e8de]/70 p-4 shadow-[inset_0_0_0_1px_rgba(168,106,114,.18)] dark:bg-white/[0.045]">
              <input
                type="checkbox"
                checked={agreed}
                onChange={(e) => setAgreed(e.target.checked)}
                className="mt-0.5 h-4 w-4 cursor-pointer accent-primary"
              />
              <span className="text-sm font-bold leading-relaxed text-foreground">
                Я прочитал(а) и принимаю условия обработки медицинских данных
                (версия 1.1).
              </span>
            </label>

            {error && (
              <p className="mb-4 rounded-2xl border border-destructive/20 bg-destructive/5 px-4 py-3 text-sm font-bold text-destructive">
                {error}
              </p>
            )}

            <div className="flex flex-col-reverse items-stretch justify-between gap-4 sm:flex-row sm:items-center">
              <button
                type="button"
                onClick={logout}
                className="cursor-pointer px-2 py-2 text-sm font-bold text-muted-foreground transition-colors hover:text-foreground"
              >
                Выйти
              </button>
              <Button
                onClick={accept}
                size="lg"
                disabled={!agreed || busy}
                className="px-8"
              >
                {busy ? "Сохранение…" : "Принять и продолжить"}
              </Button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
