"use client";

import { useEffect, useState, type ComponentType } from "react";
import Link from "next/link";
import {
  FlaskConical,
  Stethoscope,
  Activity,
  ClipboardList,
  FileText,
  ArrowRight,
  Upload,
  ShieldCheck,
  Clock,
  FilePlus2,
} from "lucide-react";
import { api } from "@/lib/api";
import { useAuth } from "@/components/custom/AuthGate";
import { Button } from "@/components/ui/button";
import { DocStatusChip } from "@/components/custom/StatusChip";
import { AiOverviewCard } from "@/components/custom/AiOverviewCard";
import Landing from "@/components/custom/Landing";

type Doc = {
  id: number;
  filename: string;
  status: string;
  uploaded_at: string;
  test_date: string | null;
};

type Counts = {
  documents: number;
  pending: number;
  diagnoses: number;
  measurements: number;
};

const EMPTY: Counts = { documents: 0, pending: 0, diagnoses: 0, measurements: 0 };

function StatCard({
  icon: Icon,
  label,
  value,
  tone = "primary",
}: {
  icon: ComponentType<{ className?: string }>;
  label: string;
  value: number | string;
  tone?: "primary" | "warning" | "success";
}) {
  const toneCls =
    tone === "warning"
      ? "bg-warning/10 text-warning"
      : tone === "success"
        ? "bg-success/10 text-success"
        : "bg-primary/10 text-primary";
  return (
    <div className="surface p-5">
      <div className={`well mb-4 flex h-11 w-11 items-center justify-center rounded-2xl ${toneCls}`}>
        <Icon className="h-5 w-5" />
      </div>
      <p className="font-display text-3xl font-black tracking-[-0.04em] text-foreground">
        {value}
      </p>
      <p className="mt-1 text-sm font-bold text-muted-foreground">{label}</p>
    </div>
  );
}

export default function OverviewPage() {
  const { me } = useAuth();
  const [counts, setCounts] = useState<Counts>(EMPTY);
  const [docs, setDocs] = useState<Doc[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let alive = true;
    (async () => {
      const safe = <T,>(p: Promise<T>, fallback: T) => p.catch(() => fallback);
      const [documents, diagnoses, measurements] = await Promise.all([
        safe(api.get<Doc[]>("/api/documents"), []),
        safe(api.get<unknown[]>("/api/diagnoses"), []),
        safe(api.get<unknown[]>("/api/measurements"), []),
      ]);
      if (!alive) return;
      setDocs(documents);
      setCounts({
        documents: documents.length,
        pending: documents.filter((d) => d.status === "needs_review").length,
        diagnoses: diagnoses.length,
        measurements: measurements.length,
      });
      setLoading(false);
    })();
    return () => {
      alive = false;
    };
  }, []);

  const recent = docs.slice(0, 5);

  if (!me?.authenticated) {
    return <Landing />;
  }

  return (
    <div className="app-page">
      <div className="mb-9 flex flex-col gap-6 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="app-title">
            Сводка{" "}
            <span className="serif-accent serif-accent-sky">здоровья</span>
          </h1>
          <p className="app-subtitle">
            Анализы, измерения и история в одном месте.
          </p>
        </div>
        <Button asChild size="lg">
          <Link href="/analysis">
            <Upload className="h-4 w-4" />
            Загрузить анализы
          </Link>
        </Button>
      </div>

      <div className="mb-8 grid grid-cols-2 gap-3 lg:grid-cols-4 lg:gap-4">
        {loading ? (
          Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className="surface h-[148px] animate-pulse bg-muted/40" />
          ))
        ) : (
          <>
            <StatCard icon={FileText} label="Документы" value={counts.documents} />
            <StatCard
              icon={Clock}
              label="На проверке"
              value={counts.pending}
              tone="warning"
            />
            <StatCard
              icon={Stethoscope}
              label="Диагнозы"
              value={counts.diagnoses}
            />
            <StatCard
              icon={Activity}
              label="Измерения"
              value={counts.measurements}
              tone="success"
            />
          </>
        )}
      </div>

      <div className="mb-6">
        <AiOverviewCard />
      </div>

      <div className="mb-8 grid gap-5 lg:grid-cols-3">
        <div className="surface overflow-hidden lg:col-span-2">
          <div className="flex items-center justify-between border-b border-border/50 px-5 py-4 sm:px-6">
            <h2 className="font-display text-lg font-black tracking-[-0.02em] text-foreground">
              Последние документы
            </h2>
            <Link
              href="/analysis"
              className="flex items-center gap-1 text-sm font-extrabold text-primary hover:underline"
            >
              Все анализы <ArrowRight className="h-3.5 w-3.5" />
            </Link>
          </div>
          <div className="divide-y divide-border/45">
            {loading && (
              <div className="p-5 text-sm font-bold text-muted-foreground">
                Загрузка…
              </div>
            )}
            {!loading && recent.length === 0 && (
              <div className="flex flex-col items-center gap-3 px-5 py-12 text-center">
                <span className="well flex h-12 w-12 items-center justify-center rounded-2xl">
                  <FlaskConical className="h-5 w-5 text-muted-foreground" />
                </span>
                <p className="text-sm font-bold text-muted-foreground">
                  Пока нет загруженных документов
                </p>
                <Button asChild variant="outline" size="sm">
                  <Link href="/analysis">
                    <FilePlus2 className="h-4 w-4" /> Загрузить первый бланк
                  </Link>
                </Button>
              </div>
            )}
            {recent.map((d) => (
              <Link
                key={d.id}
                href="/analysis"
                className="flex items-center gap-4 px-5 py-3.5 transition-colors hover:bg-muted/40 sm:px-6"
              >
                <span className="well flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl">
                  <FileText className="h-4 w-4 text-primary" />
                </span>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-extrabold text-foreground">
                    {d.filename}
                  </p>
                  <p className="mt-0.5 text-xs font-bold text-muted-foreground">
                    {new Date(d.uploaded_at).toLocaleDateString("ru-RU")}
                    {d.test_date ? ` · дата анализа ${d.test_date}` : ""}
                  </p>
                </div>
                <DocStatusChip status={d.status} />
              </Link>
            ))}
          </div>
        </div>

        <div className="space-y-5">
          <div className="surface p-5 sm:p-6">
            <h2 className="mb-4 font-display text-lg font-black tracking-[-0.02em] text-foreground">
              Дополнить профиль
            </h2>
            <div className="space-y-2">
              {[
                { icon: ClipboardList, label: "Заполнить анкету" },
                { icon: Stethoscope, label: "Диагнозы и лекарства" },
                { icon: Activity, label: "Добавить измерение" },
              ].map(({ icon: Icon, label }) => (
                <Link
                  key={label}
                  href="/profile"
                  className="flex items-center gap-3 rounded-full bg-white/45 px-4 py-3 text-foreground shadow-[inset_0_0_0_1px_rgba(150,134,116,.14)] transition-colors hover:bg-white/75 dark:bg-white/[0.04] dark:shadow-[inset_0_0_0_1px_rgba(255,255,255,.08)] dark:hover:bg-white/[0.07]"
                >
                  <Icon className="h-4 w-4 text-primary" />
                  <span className="flex-1 text-sm font-extrabold">
                    {label}
                  </span>
                  <ArrowRight className="h-4 w-4 text-muted-foreground" />
                </Link>
              ))}
            </div>
          </div>

        </div>
      </div>
    </div>
  );
}
