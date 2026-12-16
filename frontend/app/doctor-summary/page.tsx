"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { AlertTriangle, Download, HeartPulse, Printer, ShieldCheck, Stethoscope } from "lucide-react";
import { api, type DoctorSummaryResponse, type SummaryIndicator } from "@/lib/api";
import { cn } from "@/lib/utils";

function DeviationChip({ value }: { value: SummaryIndicator["deviation"] }) {
  const label = value === "above" ? "Выше референса" : value === "below" ? "Ниже референса" : value === "within" ? "В пределах референса" : "Референс не указан";
  const color = value === "above" || value === "below" ? "border-warning/25 bg-warning/10 text-warning" : value === "within" ? "border-success/25 bg-success/10 text-success" : "border-border bg-muted text-muted-foreground";
  return <span className={cn("status-chip", color)}>{label}</span>;
}

export default function DoctorSummaryPage() {
  const [data, setData] = useState<DoctorSummaryResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    api.get<DoctorSummaryResponse>("/api/doctor-summary")
      .then(setData)
      .catch((e) => setError(e instanceof Error ? e.message : "Не удалось загрузить сводку"))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <div className="app-page"><p className="text-sm text-muted-foreground">Подготавливаем сводку…</p></div>;
  if (error || !data) return <div className="app-page"><p className="text-sm text-destructive">{error || "Сводка недоступна"}</p></div>;

  return (
    <main className="app-page app-page-narrow print:p-0">
      <header className="mb-8 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between print:mb-5">
        <div>
          <p className="mb-2 text-xs font-black uppercase tracking-[0.14em] text-primary">Для планового визита</p>
          <h1 className="app-title">Сводка для <span className="serif-accent serif-accent-sky">врача</span></h1>
          <p className="app-subtitle">Сформирована {new Date(data.generated_at).toLocaleString("ru-RU")}. Только подтверждённые пользователем данные.</p>
        </div>
        <div className="flex gap-3 print:hidden">
          <button onClick={() => window.print()} className="btn-ceramic inline-flex items-center gap-2 px-4 py-2.5 text-sm font-extrabold"><Printer className="h-4 w-4" />Печать / PDF</button>
          <Link href="/profile" className="btn-clay inline-flex items-center gap-2 px-4 py-2.5 text-sm font-extrabold text-white"><Download className="h-4 w-4" />Изменить данные</Link>
        </div>
      </header>

      {data.pending_count > 0 && <div className="mb-6 flex gap-3 rounded-2xl border border-warning/25 bg-warning/10 p-4 text-sm text-warning print:hidden"><AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" /><p><strong>Не включено в сводку:</strong> {data.pending_count} непроверенных OCR-показател{data.pending_count === 1 ? "ь" : "я"}. Подтвердите их в разделе «Анализы», если они верны.</p></div>}

      {data.empty ? <section className="surface p-8 text-center"><HeartPulse className="mx-auto mb-3 h-8 w-8 text-muted-foreground" /><h2 className="font-display text-xl font-black">Пока недостаточно данных</h2><p className="mt-2 text-sm text-muted-foreground">Добавьте анализы, измерения или данные профиля перед визитом.</p></section> : <div className="space-y-6">
        <section className="surface overflow-hidden">
          <div className="flex items-center gap-3 border-b border-border/50 px-5 py-4"><span className="well flex h-10 w-10 items-center justify-center rounded-2xl bg-primary/10"><Stethoscope className="h-4 w-4 text-primary" /></span><div><h2 className="font-display text-lg font-black">Контекст пациента</h2><p className="text-xs text-muted-foreground">Данные, введённые пользователем</p></div></div>
          <dl className="grid gap-x-6 gap-y-3 p-5 text-sm sm:grid-cols-2">
            {[["Дата рождения", data.profile.birth_date], ["Пол", data.profile.sex === "male" ? "Мужской" : data.profile.sex === "female" ? "Женский" : "Не указан"], ["Вес", data.profile.weight_kg ? `${data.profile.weight_kg} кг` : "Не указан"], ["Факторы риска", data.profile.risk_factors], ["Сердечно-сосудистый анамнез", data.profile.cardiovascular_history]].map(([term, description]) => description && <div key={term}><dt className="text-xs font-bold text-muted-foreground">{term}</dt><dd className="mt-0.5 font-medium text-foreground">{description}</dd></div>)}
          </dl>
        </section>

        <section className="surface overflow-hidden"><div className="border-b border-border/50 px-5 py-4"><h2 className="font-display text-lg font-black">Лабораторные показатели</h2><p className="text-xs text-muted-foreground">Референсы приведены из исходных бланков.</p></div><div className="overflow-x-auto"><table className="w-full text-sm"><thead><tr className="border-b border-border/50 text-left text-xs text-muted-foreground"><th className="px-5 py-3">Показатель</th><th className="px-5 py-3">Значение</th><th className="px-5 py-3">Референс</th><th className="px-5 py-3">Дата</th><th className="px-5 py-3">Статус</th></tr></thead><tbody className="divide-y divide-border/50">{data.indicators.length === 0 ? <tr><td colSpan={5} className="px-5 py-6 text-muted-foreground">Подтверждённых лабораторных показателей пока нет.</td></tr> : data.indicators.map((item) => <tr key={item.id}><td className="px-5 py-3 font-bold">{item.name}</td><td className="px-5 py-3 font-black">{item.value} {item.unit}</td><td className="px-5 py-3">{item.reference_range || "Не указан"}</td><td className="px-5 py-3">{item.test_date || "Не указана"}</td><td className="px-5 py-3"><DeviationChip value={item.deviation} /></td></tr>)}</tbody></table></div></section>

        <div className="grid gap-6 md:grid-cols-2"><section className="surface p-5"><h2 className="font-display text-lg font-black">Диагнозы и лекарства</h2><div className="mt-4 space-y-4 text-sm">{data.diagnoses.map((item, index) => <p key={`d-${index}`}><strong>{item.name}</strong>{item.comment ? ` — ${item.comment}` : ""}</p>)}{data.medications.map((item, index) => <p key={`m-${index}`}><strong>{item.name}</strong>{[item.drug_class, item.frequency].filter(Boolean).length ? ` — ${[item.drug_class, item.frequency].filter(Boolean).join(", ")}` : ""}</p>)}{data.diagnoses.length + data.medications.length === 0 && <p className="text-muted-foreground">Данные не указаны.</p>}</div></section><section className="surface p-5"><h2 className="font-display text-lg font-black">Рекомендации врача</h2><div className="mt-4 space-y-4 text-sm">{data.recommendations.length ? data.recommendations.map((item) => <div key={item.id}><p className="font-medium">{item.text}</p><p className="mt-1 text-xs text-muted-foreground">{item.recommendation_date}{item.specialty ? ` · ${item.specialty}` : ""}{item.control_date ? ` · контроль: ${item.control_date}` : ""}</p></div>) : <p className="text-muted-foreground">Рекомендации не добавлены.</p>}</div></section></div>
      </div>}
      <p className="mt-8 text-xs text-muted-foreground">Эта сводка не является диагнозом или назначением лечения. Решения о лечении принимает врач.</p>
    </main>
  );
}
