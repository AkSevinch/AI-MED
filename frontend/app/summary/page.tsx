"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import {
  HeartPulse,
  Upload,
  Activity,
  Stethoscope,
  Pill,
  FlaskConical,
  ShieldCheck,
  RefreshCw,
} from "lucide-react";
import { api, type SummaryResponse, type SummaryIndicator, type SummaryMeasurement } from "@/lib/api";
import { cn } from "@/lib/utils";
import { AiChat } from "@/components/custom/AiChat";
import { AiOverviewCard } from "@/components/custom/AiOverviewCard";
import { TrendsCard } from "@/components/custom/TrendsCard";

function DeviationChip({ d }: { d: SummaryIndicator["deviation"] }) {
  const map: Record<string, { label: string; cls: string }> = {
    above: { label: "Выше нормы", cls: "border-warning/25 bg-warning/10 text-warning" },
    below: { label: "Ниже нормы", cls: "border-warning/25 bg-warning/10 text-warning" },
    within: { label: "В норме", cls: "border-success/25 bg-success/10 text-success" },
    unknown: {
      label: "Референс не указан",
      cls: "border-border bg-muted text-muted-foreground",
    },
  };
  const s = map[d] ?? map.unknown;
  return <span className={cn("status-chip", s.cls)}>{s.label}</span>;
}

const KIND_LABEL: Record<string, string> = {
  pressure: "Давление",
  pulse: "Пульс",
  weight: "Вес",
};

function fmtMeasurement(m: SummaryMeasurement): string {
  if (m.kind === "pressure")
    return `${m.systolic ?? "н/д"}/${m.diastolic ?? "н/д"} мм рт. ст.`;
  if (m.kind === "pulse") return `${m.pulse ?? "н/д"} уд/мин`;
  if (m.kind === "weight") return `${m.weight ?? "н/д"} кг`;
  return "н/д";
}

export default function SummaryPage() {
  const [data, setData] = useState<SummaryResponse | null>(null);
  const [loading, setLoading] = useState(true);

  const load = () => {
    setLoading(true);
    api
      .get<SummaryResponse>("/api/summary")
      .then(setData)
      .catch(() => setData(null))
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
  }, []);

  const abnormal = data?.abnormal ?? [];

  return (
    <div className="app-page">
      {/* Заголовок */}
      <div className="mb-8 flex flex-col gap-5 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="app-title">
            Медицинская{" "}
            <span className="serif-accent serif-accent-sky">сводка</span>
          </h1>
          <p className="app-subtitle">Только подтверждённые данные.</p>
        </div>
        <div className="flex flex-wrap gap-3">
          <button
            type="button"
            onClick={load}
            disabled={loading}
            className="btn-ceramic inline-flex h-11 cursor-pointer items-center justify-center gap-2 px-5 text-sm font-extrabold text-foreground disabled:cursor-default disabled:opacity-50"
          >
            <RefreshCw className={cn("h-4 w-4", loading && "animate-spin")} />
            Обновить
          </button>
          <Link
            href="/doctor-summary"
            className="btn-clay inline-flex h-11 items-center justify-center gap-2 px-5 text-sm font-extrabold text-white"
          >
            <Stethoscope className="h-4 w-4" /> Для врача
          </Link>
        </div>
      </div>

      {!( !loading && data?.empty) && (
        <>
      {/* ИИ-обзор */}
      <div className="mb-6">
        <AiOverviewCard showSummaryLink={false} />
      </div>

      <div className="grid gap-6 lg:grid-cols-3">
        {/* Левая колонка: данные */}
        <div className="space-y-6 lg:col-span-2">
          {/* Отклонения от референса (FR8) */}
          <div className="surface overflow-hidden">
            <div className="flex items-center gap-2.5 border-b border-border/50 px-5 py-4">
              <span className="well flex h-10 w-10 items-center justify-center rounded-2xl bg-warning/10">
                <HeartPulse className="h-4 w-4 text-warning" />
              </span>
              <div>
                <h2 className="font-display text-lg font-black tracking-[-0.02em] text-foreground">
                  Отклонения от референса
                </h2>
                <p className="text-xs font-bold text-muted-foreground">
                  {loading
                    ? "Загрузка…"
                    : abnormal.length > 0
                      ? `${abnormal.length} вне нормы`
                      : "Отклонений нет"}
                </p>
              </div>
            </div>
            <div className="divide-y divide-border/50">
              {loading && (
                <div className="p-5 text-sm text-muted-foreground">Загрузка…</div>
              )}
              {!loading && abnormal.length === 0 && (
                <div className="flex items-center gap-3 px-5 py-6 text-sm font-bold text-muted-foreground">
                  <ShieldCheck className="h-4 w-4 text-success" />
                  Отклонений нет.
                </div>
              )}
              {abnormal.map((ind) => (
                <div key={ind.id} className="flex items-center gap-4 px-5 py-3.5">
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-extrabold text-foreground">
                      {ind.name}
                    </p>
                    <p className="text-xs font-bold text-muted-foreground">
                      Референс: {ind.reference_range || "не указан"}
                      {ind.test_date ? ` · ${ind.test_date}` : ""}
                    </p>
                  </div>
                  <span className="text-sm font-black text-foreground">
                    {ind.value} {ind.unit}
                  </span>
                  <DeviationChip d={ind.deviation} />
                </div>
              ))}
            </div>
          </div>

          {/* Все подтверждённые показатели */}
          <div className="surface overflow-hidden">
            <div className="flex items-center gap-2.5 border-b border-border/50 px-5 py-4">
              <span className="well flex h-10 w-10 items-center justify-center rounded-2xl bg-primary/10">
                <FlaskConical className="h-4 w-4 text-primary" />
              </span>
              <div>
                <h2 className="font-display text-lg font-black tracking-[-0.02em] text-foreground">
                  Показатели анализов
                </h2>

              </div>
            </div>
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-border/50 text-left text-[0.68rem] font-black uppercase tracking-[0.12em] text-muted-foreground">
                    <th className="px-5 py-3 font-bold">Показатель</th>
                    <th className="px-5 py-3 font-bold">Значение</th>
                    <th className="px-5 py-3 font-bold">Референс</th>
                    <th className="px-5 py-3 font-bold">Статус</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border/50">
                  {loading && (
                    <tr>
                      <td colSpan={4} className="px-5 py-5 text-muted-foreground">
                        Загрузка…
                      </td>
                    </tr>
                  )}
                  {!loading && (data?.indicators.length ?? 0) === 0 && (
                    <tr>
                      <td colSpan={4} className="px-5 py-8 text-center text-muted-foreground">
                        Пока нет данных.
                      </td>
                    </tr>
                  )}
                  {data?.indicators.map((ind) => (
                    <tr key={ind.id}>
                      <td className="px-5 py-3">
                        <p className="font-extrabold text-foreground">{ind.name}</p>
                        {ind.test_date && (
                          <p className="text-xs font-bold text-muted-foreground">{ind.test_date}</p>
                        )}
                      </td>
                      <td className="px-5 py-3 font-black text-foreground">
                        {ind.value} <span className="text-xs font-bold text-muted-foreground">{ind.unit}</span>
                      </td>
                      <td className="px-5 py-3 text-muted-foreground">
                        {ind.reference_range || "н/д"}
                      </td>
                      <td className="px-5 py-3">
                        <DeviationChip d={ind.deviation} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          {/* Измерения + Диагнозы/Лекарства */}
          <div className="grid gap-6 sm:grid-cols-2">
            <TrendsCard />
            <div className="surface overflow-hidden">
              <div className="flex items-center gap-2.5 border-b border-border/50 px-5 py-4">
                <Activity className="h-4 w-4 text-success" />
                <h2 className="font-display text-lg font-black tracking-[-0.02em] text-foreground">
                  Измерения
                </h2>
              </div>
              <div className="divide-y divide-border/50">
                {loading && (
                  <div className="px-5 py-4 text-sm text-muted-foreground">Загрузка…</div>
                )}
                {!loading && (data?.measurements.length ?? 0) === 0 && (
                  <div className="px-5 py-6 text-sm text-muted-foreground">
                    Пока нет данных.
                  </div>
                )}
                {data?.measurements.slice(0, 6).map((m, i) => (
                  <div key={i} className="flex items-center justify-between px-5 py-3">
                    <div>
                      <p className="text-sm font-medium text-foreground">
                        {KIND_LABEL[m.kind] ?? m.kind}
                      </p>
                      <p className="text-xs font-bold text-muted-foreground">{m.measured_at}</p>
                    </div>
                    <span className="text-sm font-black text-foreground">
                      {fmtMeasurement(m)}
                    </span>
                  </div>
                ))}
              </div>
            </div>

            <div className="surface overflow-hidden">
              <div className="flex items-center gap-2.5 border-b border-border/50 px-5 py-4">
                <Stethoscope className="h-4 w-4 text-primary" />
                <h2 className="font-display text-lg font-black tracking-[-0.02em] text-foreground">
                  Диагнозы и лекарства
                </h2>
              </div>
              <div className="divide-y divide-border/50">
                {loading && (
                  <div className="px-5 py-4 text-sm text-muted-foreground">Загрузка…</div>
                )}
                {!loading &&
                  (data?.diagnoses.length ?? 0) === 0 &&
                  (data?.medications.length ?? 0) === 0 && (
                    <div className="px-5 py-6 text-sm text-muted-foreground">
                      Пока нет данных.
                    </div>
                  )}
                {data?.diagnoses.map((d, i) => (
                  <div key={`d${i}`} className="flex items-center gap-3 px-5 py-3">
                    <Stethoscope className="h-4 w-4 flex-shrink-0 text-primary" />
                    <div className="min-w-0">
                      <p className="truncate text-sm font-extrabold text-foreground">
                        {d.name}
                      </p>
                      {d.comment && (
                        <p className="truncate text-xs text-muted-foreground">
                          {d.comment}
                        </p>
                      )}
                    </div>
                  </div>
                ))}
                {data?.medications.map((m, i) => (
                  <div key={`m${i}`} className="flex items-center gap-3 px-5 py-3">
                    <Pill className="h-4 w-4 flex-shrink-0 text-muted-foreground" />
                    <div className="min-w-0">
                      <p className="truncate text-sm font-extrabold text-foreground">
                        {m.name}
                      </p>
                      <p className="truncate text-xs text-muted-foreground">
                        {[m.drug_class, m.frequency].filter(Boolean).join(" · ") ||
                          "н/д"}
                      </p>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>

        </div>

        {/* Правая колонка: ИИ-чат */}
        <div className="lg:col-span-1">
          <AiChat className="h-[560px] lg:sticky lg:top-6" />
        </div>
      </div>
        </>
      )}

      {!loading && data?.empty && (
        <div className="surface flex flex-col items-center gap-4 px-6 py-10 text-center">
          <span className="well flex h-14 w-14 items-center justify-center rounded-full">
            <HeartPulse className="h-5 w-5 text-muted-foreground" />
          </span>
          <div>
            <p className="font-display text-xl font-black text-foreground">Сводка пока пуста</p>
            <p className="mt-1 text-sm text-muted-foreground">
              Загрузите анализы или заполните профиль.
            </p>
          </div>
          <div className="flex flex-wrap justify-center gap-3">
            <Link
              href="/analysis"
              className="btn-clay flex items-center gap-2 px-5 py-2.5 text-sm font-extrabold text-white"
            >
              <Upload className="h-4 w-4" /> Загрузить анализы
            </Link>
            <Link
              href="/profile"
              className="btn-ceramic flex items-center gap-2 px-5 py-2.5 text-sm font-extrabold text-foreground"
            >
              <Stethoscope className="h-4 w-4" /> Заполнить профиль
            </Link>
          </div>
        </div>
      )}
    </div>
  );
}
