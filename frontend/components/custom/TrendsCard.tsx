"use client";

import { useEffect, useMemo, useState } from "react";
import { Activity, TrendingUp } from "lucide-react";
import { CartesianGrid, Line, LineChart, XAxis, YAxis } from "recharts";
import { api, type SeriesResponse, type ValueSeries } from "@/lib/api";
import { ChartContainer, ChartTooltip, ChartTooltipContent, type ChartConfig } from "@/components/ui/chart";

const chartConfig = {
  value: { label: "Значение", color: "hsl(var(--primary))" },
} satisfies ChartConfig;

export function TrendsCard() {
  const [data, setData] = useState<SeriesResponse | null>(null);
  const [selected, setSelected] = useState("");

  useEffect(() => {
    api.get<SeriesResponse>("/api/series")
      .then((res) => {
        setData(res);
        const first = [...res.pressure, ...res.indicators][0];
        if (first) setSelected(keyFor(first));
      })
      .catch(() => setData({ indicators: [], pressure: [] }));
  }, []);

  const series = useMemo(() => {
    if (!data) return [];
    return [...data.pressure, ...data.indicators];
  }, [data]);
  const active = series.find((item) => keyFor(item) === selected);

  return (
    <div className="surface overflow-hidden">
      <div className="flex items-center gap-2.5 border-b border-border/50 px-5 py-4">
        <TrendingUp className="h-4 w-4 text-primary" />
        <div>
          <h2 className="font-display text-lg font-black tracking-[-0.02em] text-foreground">Динамика</h2>
          <p className="text-xs font-bold text-muted-foreground">Подтверждённые значения по датам</p>
        </div>
      </div>
      {!data ? <p className="px-5 py-8 text-sm text-muted-foreground">Загрузка…</p> : series.length === 0 ? <div className="px-5 py-8 text-center"><Activity className="mx-auto mb-2 h-5 w-5 text-muted-foreground" /><p className="text-sm text-muted-foreground">Для динамики нужны как минимум одно измерение или подтверждённый анализ.</p></div> : <div className="p-5">
        <label className="mb-4 block text-xs font-bold text-muted-foreground" htmlFor="trend-series">Показатель</label>
        <select id="trend-series" value={selected} onChange={(event) => setSelected(event.target.value)} className="mb-4 h-10 w-full rounded-xl bg-muted px-3 text-sm font-medium text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40">
          {series.map((item) => <option key={keyFor(item)} value={keyFor(item)}>{item.name} {item.unit ? `(${item.unit})` : ""}</option>)}
        </select>
        {active && <>
          <ChartContainer config={chartConfig} className="h-52 w-full">
            <LineChart data={active.points} margin={{ top: 8, right: 8, left: -18, bottom: 0 }}>
              <CartesianGrid vertical={false} />
              <XAxis dataKey="date" tickLine={false} axisLine={false} tickMargin={8} minTickGap={24} />
              <YAxis tickLine={false} axisLine={false} tickMargin={8} width={42} />
              <ChartTooltip content={<ChartTooltipContent indicator="line" labelFormatter={(label) => `Дата: ${label}`} />} />
              <Line type="monotone" dataKey="value" stroke="var(--color-value)" strokeWidth={2} dot={{ r: 4, fill: "var(--color-value)" }} activeDot={{ r: 6 }} />
            </LineChart>
          </ChartContainer>
          <p className="mt-3 text-xs text-muted-foreground">Единицы измерения: {active.unit || "не указаны"}. Точные значения доступны во всплывающей подсказке.</p>
          <details className="mt-3 text-xs text-muted-foreground"><summary className="cursor-pointer font-bold text-primary">Показать данные таблицей</summary><table className="mt-2 w-full text-left"><thead><tr><th className="py-1">Дата</th><th className="py-1">Значение</th></tr></thead><tbody>{active.points.map((point) => <tr key={`${point.date}-${point.value}`}><td className="py-1">{point.date}</td><td className="py-1">{point.value} {active.unit}</td></tr>)}</tbody></table></details>
        </>}
      </div>}
    </div>
  );
}

function keyFor(series: ValueSeries) {
  return `${series.name}\u0000${series.unit}`;
}
