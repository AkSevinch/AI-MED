"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { Sparkles, RefreshCw, AlertTriangle, ArrowRight } from "lucide-react";
import { api, type OverviewResponse } from "@/lib/api";

type State =
  | { status: "loading" }
  | { status: "ready"; text: string; empty: boolean }
  | { status: "error"; message: string };

function renderLine(line: string, i: number) {
  const clean = line
    .replace(/^#{1,3}\s*/, "")
    .replace(/\*\*(.+?)\*\*/g, "$1")
    .replace(/__(.+?)__/g, "$1")
    .trim();
  const heading =
    /^(Кратко|Отклонения от референса|Что обсудить с врачом|Отклонения|Вопросы врачу)/i.test(
      clean,
    ) && clean.length < 60;
  if (heading) {
    return (
      <h3
        key={i}
        className="mt-4 font-display text-base font-black tracking-[-0.01em] text-foreground first:mt-0"
      >
        {clean.replace(/:$/, "")}
      </h3>
    );
  }
  const bullet = /^([-*•]|\d+[.)])\s+/.test(clean);
  if (bullet) {
    return (
      <p key={i} className="flex gap-2.5 text-sm font-medium text-muted-foreground">
        <span className="mt-1.5 h-1.5 w-1.5 flex-shrink-0 rounded-full bg-primary" />
        <span>{clean.replace(/^([-*•]|\d+[.)])\s+/, "")}</span>
      </p>
    );
  }
  if (!clean) return <div key={i} className="h-1" />;
  return (
    <p key={i} className="text-sm font-medium leading-relaxed text-muted-foreground">
      {clean}
    </p>
  );
}

export function AiOverviewCard({ showSummaryLink = true }: { showSummaryLink?: boolean }) {
  const [state, setState] = useState<State>({ status: "loading" });

  const load = useCallback(async () => {
    setState({ status: "loading" });
    try {
      const res = await api.post<OverviewResponse>("/api/summary/overview");
      setState({ status: "ready", text: res.text, empty: res.empty });
    } catch (e) {
      setState({
        status: "error",
        message: e instanceof Error ? e.message : "Не удалось получить обзор",
      });
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <div className="surface grain overflow-hidden">
      <div className="flex items-center justify-between border-b border-border/50 bg-[#f0e8de]/45 px-5 py-4 dark:bg-white/[0.03]">
        <div className="flex items-center gap-2.5">
          <span className="well flex h-10 w-10 items-center justify-center rounded-2xl bg-primary/10">
            <Sparkles className="h-4 w-4 text-primary" />
          </span>
          <h2 className="font-display text-lg font-black tracking-[-0.02em] text-foreground">
            ИИ-обзор
          </h2>
        </div>
        <button
          type="button"
          onClick={load}
          disabled={state.status === "loading"}
          className="well flex h-9 w-9 cursor-pointer items-center justify-center rounded-full text-muted-foreground transition-colors hover:text-foreground disabled:cursor-default disabled:opacity-50"
          aria-label="Обновить обзор"
        >
          <RefreshCw
            className={`h-4 w-4 ${state.status === "loading" ? "animate-spin" : ""}`}
          />
        </button>
      </div>

      <div className="px-5 py-4">
        {state.status === "loading" && (
          <div className="space-y-2.5">
            <div className="h-3.5 w-3/4 animate-pulse rounded bg-muted" />
            <div className="h-3.5 w-full animate-pulse rounded bg-muted" />
            <div className="h-3.5 w-5/6 animate-pulse rounded bg-muted" />
          </div>
        )}

        {state.status === "error" && (
          <div className="flex flex-col gap-3">
            <div className="flex items-start gap-2.5 rounded-2xl border border-warning/25 bg-warning/10 p-3.5">
              <AlertTriangle className="mt-0.5 h-4 w-4 flex-shrink-0 text-warning" />
              <div className="text-sm text-warning">
                <p className="font-extrabold">ИИ-обзор временно недоступен</p>
                <p className="mt-0.5 text-xs leading-relaxed text-warning/90">
                  {state.message}
                </p>
              </div>
            </div>
            <Link
              href="/summary"
              className="flex items-center gap-1 text-sm font-extrabold text-primary hover:underline"
            >
              Посмотреть сводку без ИИ <ArrowRight className="h-3.5 w-3.5" />
            </Link>
          </div>
        )}

        {state.status === "ready" && (
          <div className="space-y-1.5">
            {state.empty ? (
              <p className="text-sm font-medium leading-relaxed text-muted-foreground">
                Пока нет данных.
              </p>
            ) : (
              state.text
                .split("\n")
                .map((line, i) => renderLine(line, i))
            )}
          </div>
        )}
      </div>

      {showSummaryLink && (
        <div className="flex justify-end border-t border-border/50 bg-muted/30 px-5 py-3">
          <Link
            href="/summary"
            className="flex items-center gap-1 text-sm font-extrabold text-primary hover:underline"
          >
            Открыть сводку <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </div>
      )}
    </div>
  );
}
