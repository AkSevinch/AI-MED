"use client";

import {
  useEffect,
  useState,
  type CSSProperties,
  type ComponentType,
} from "react";
import Link from "next/link";
import {
  Activity,
  ArrowRight,
  CheckCircle2,
  ClipboardCheck,
  FileCheck2,
  FileText,
  HeartPulse,
  LineChart,
  Lock,
  Menu,
  MessageSquare,
  ShieldCheck,
  Sparkles,
  Upload,
  UserCheck,
  X,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import ThemeToggle from "@/components/custom/ThemeToggle";
import "./landing.css";

const NAV = [
  { label: "Возможности", href: "#features" },
  { label: "Как это работает", href: "#how-it-works" },
  { label: "Безопасность", href: "#security" },
  { label: "Вопросы", href: "#faq" },
];

type Icon = ComponentType<{ className?: string }>;

const FACTS: { icon: Icon; value: string; label: string }[] = [
  { icon: FileText, value: "PDF, JPG, PNG, DOCX", label: "Форматы бланков" },
  { icon: Sparkles, value: "Mock-ИИ", label: "Работает без ключей" },
  { icon: ClipboardCheck, value: "Ручная проверка", label: "Перед сводкой" },
  { icon: ShieldCheck, value: "Только для вас", label: "Данные привязаны к аккаунту" },
];

const FEATURES: { icon: Icon; title: string; text: string }[] = [
  {
    icon: Upload,
    title: "Загрузка бланков",
    text: "PDF, JPG, JPEG, PNG и DOCX. Оригинал сохраняется и остаётся доступен вам.",
  },
  {
    icon: Sparkles,
    title: "ИИ-распознавание",
    text: "Показатели извлекаются из бланка. По умолчанию работает демо-режим без сетевых вызовов.",
  },
  {
    icon: ClipboardCheck,
    title: "Ручное подтверждение",
    text: "Проверьте, исправьте или удалите показатель. Без вашего подтверждения он не попадёт в сводку.",
  },
  {
    icon: LineChart,
    title: "Отклонения от референса",
    text: "Сводка подсвечивает значения, которые выходят за пределы референсного диапазона.",
  },
  {
    icon: Activity,
    title: "Домашние измерения",
    text: "Давление, пульс и вес — рядом с лабораторными показателями в одной истории.",
  },
  {
    icon: MessageSquare,
    title: "ИИ-обзор и чат",
    text: "Короткий обзор и вопросы по уже подтверждённым данным — без диагнозов и назначений.",
  },
];

const STEPS: { title: string; text: string }[] = [
  {
    title: "Создайте аккаунт",
    text: "Зарегистрируйтесь и дайте согласие на обработку данных.",
  },
  {
    title: "Загрузите бланк",
    text: "PDF, фото или DOCX. Файл сохранится в вашем профиле.",
  },
  {
    title: "Проверьте показатели",
    text: "ИИ предложит значения, вы подтвердите или исправите их.",
  },
  {
    title: "Смотрите сводку",
    text: "Отклонения от референса и короткий обзор в одном месте.",
  },
];

const SECURITY_POINTS: { icon: Icon; text: string }[] = [
  { icon: Lock, text: "Пароли хранятся как bcrypt-хеш, сессии — в подписанной cookie." },
  { icon: UserCheck, text: "Каждая запись привязана к вашему аккаунту и недоступна другим." },
  { icon: FileCheck2, text: "В сводку попадают только подтверждённые или введённые вручную показатели." },
  { icon: ShieldCheck, text: "Основные данные открываются после согласия на обработку." },
];

const NOT_DOING = [
  "Не ставит диагнозы.",
  "Не назначает и не отменяет лекарства.",
  "Не анализирует снимки УЗИ, КТ, МРТ, ЭКГ и рентген.",
  "Не заменяет консультацию врача.",
];

const FAQ: { q: string; a: string }[] = [
  {
    q: "AI MED заменяет врача?",
    a: "Нет. Сервис собирает и структурирует ваши данные, но не ставит диагнозы, не назначает лечение и не заменяет консультацию специалиста.",
  },
  {
    q: "Какие файлы можно загрузить?",
    a: "PDF, JPG, JPEG, PNG и DOCX. Оригинал файла сохраняется и доступен только вам.",
  },
  {
    q: "Нужны ли ключи ИИ?",
    a: "Нет. По умолчанию включён mock-режим: распознавание и ИИ-обзор работают на демо-ответах без сетевых вызовов. Для реального распознавания можно подключить провайдера.",
  },
  {
    q: "Можно ли исправить распознанные показатели?",
    a: "Да. Перед подтверждением показатель можно отредактировать или удалить. В сводку попадают только подтверждённые и введённые вручную значения.",
  },
  {
    q: "Кто видит мои данные?",
    a: "Только вы. Все записи привязаны к аккаунту и недоступны другим пользователям.",
  },
  {
    q: "Как считается отклонение от нормы?",
    a: "Значение сравнивается с референсным диапазоном, указанным в бланке или заданным для показателя. Это справочная информация, а не диагноз.",
  },
];

function delay(value: string): CSSProperties {
  return { "--d": value } as CSSProperties;
}

function Brand() {
  return (
    <Link href="#top" className="flex items-center gap-2.5" aria-label="AI MED">
      <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-primary text-primary-foreground shadow-sm">
        <HeartPulse className="h-5 w-5" />
      </span>
      <span className="font-display text-lg font-semibold tracking-tight text-foreground">
        AI MED
      </span>
    </Link>
  );
}

function SectionHeading({
  eyebrow,
  title,
  text,
}: {
  eyebrow: string;
  title: string;
  text: string;
}) {
  return (
    <div className="mx-auto mb-12 max-w-2xl text-center">
      <p className="mb-2 text-sm font-semibold uppercase tracking-wide text-primary">
        {eyebrow}
      </p>
      <h2 className="font-display text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">
        {title}
      </h2>
      <p className="mt-4 text-muted-foreground">{text}</p>
    </div>
  );
}

function SummaryPreview() {
  const rows = [
    { name: "Гемоглобин", value: "142 г/л", status: "Норма", ok: true },
    { name: "Холестерин ЛПНП", value: "4,1 ммоль/л", status: "Выше нормы", ok: false },
    { name: "Артериальное давление", value: "128/82", status: "Норма", ok: true },
  ];

  return (
    <div className="relative mx-auto w-full max-w-md" aria-hidden="true">
      <div className="absolute -inset-6 rounded-[2rem] bg-gradient-to-tr from-primary/20 via-success/10 to-transparent blur-2xl" />

      <div className="surface relative overflow-hidden p-5 sm:p-6">
        <div className="mb-5 flex items-start justify-between gap-3">
          <div>
            <p className="font-display text-base font-semibold text-foreground">
              Сводка здоровья
            </p>
            <p className="text-xs text-muted-foreground">Обновлено сегодня</p>
          </div>
          <span className="status-chip border-primary/20 bg-primary/10 text-primary">
            Демо
          </span>
        </div>

        <div className="space-y-1">
          {rows.map((row) => (
            <div
              key={row.name}
              className="flex items-center justify-between gap-3 rounded-lg px-2 py-2.5 transition-colors hover:bg-muted/60"
            >
              <div className="min-w-0">
                <p className="truncate text-sm font-medium text-foreground">
                  {row.name}
                </p>
                <p className="text-sm text-muted-foreground">{row.value}</p>
              </div>
              <span
                className={
                  "status-chip shrink-0 " +
                  (row.ok
                    ? "border-success/20 bg-success/10 text-success"
                    : "border-warning/20 bg-warning/10 text-warning")
                }
              >
                {row.status}
              </span>
            </div>
          ))}
        </div>

        <div className="mt-5 rounded-lg border border-border bg-muted/40 p-3">
          <div className="mb-2 flex items-center justify-between text-xs text-muted-foreground">
            <span>Подтверждено вами</span>
            <span className="font-medium text-foreground">9 из 12</span>
          </div>
          <div className="h-1.5 overflow-hidden rounded-full bg-border">
            <div className="h-full w-3/4 rounded-full bg-success" />
          </div>
        </div>
      </div>

      <div className="surface absolute -right-3 top-16 hidden items-center gap-2 px-3 py-2 text-xs font-medium text-foreground sm:flex">
        <ShieldCheck className="h-4 w-4 text-success" />
        Проверено вами
      </div>
      <div className="surface absolute -left-4 bottom-20 hidden items-center gap-2 px-3 py-2 text-xs font-medium text-foreground sm:flex">
        <Sparkles className="h-4 w-4 text-primary" />
        ИИ распознал 12 показателей
      </div>
    </div>
  );
}

export default function Landing() {
  const [menuOpen, setMenuOpen] = useState(false);

  useEffect(() => {
    if (!menuOpen) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setMenuOpen(false);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [menuOpen]);

  useEffect(() => {
    document.body.classList.toggle("lp-menu-open", menuOpen);
    return () => document.body.classList.remove("lp-menu-open");
  }, [menuOpen]);

  useEffect(() => {
    const mq = window.matchMedia("(min-width: 768px)");
    const onChange = () => {
      if (mq.matches) setMenuOpen(false);
    };
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, []);

  return (
    <div id="top" className="lp min-h-screen bg-background text-foreground">
      <header className="sticky top-0 z-50 border-b border-border/70 bg-background/85 backdrop-blur">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-6">
          <Brand />

          <nav aria-label="Основная навигация" className="hidden md:block">
            <ul className="flex items-center gap-1">
              {NAV.map((item) => (
                <li key={item.href}>
                  <a
                    href={item.href}
                    className="inline-flex h-9 items-center rounded-lg px-3 text-sm font-medium text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
                  >
                    {item.label}
                  </a>
                </li>
              ))}
            </ul>
          </nav>

          <div className="hidden items-center gap-2 md:flex">
            <ThemeToggle />
            <Button variant="ghost" asChild>
              <Link href="/login">Войти</Link>
            </Button>
            <Button variant="cta" asChild>
              <Link href="/register">
                Начать бесплатно
                <ArrowRight className="h-4 w-4" />
              </Link>
            </Button>
          </div>

          <div className="flex items-center gap-2 md:hidden">
            <ThemeToggle />
            <Button
              type="button"
              variant="outline"
              size="icon"
              aria-controls="lp-mobile-nav"
              aria-expanded={menuOpen}
              aria-label={menuOpen ? "Закрыть меню" : "Открыть меню"}
              onClick={() => setMenuOpen((v) => !v)}
            >
              {menuOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
            </Button>
          </div>
        </div>

        {menuOpen && (
          <div
            id="lp-mobile-nav"
            className="border-t border-border bg-background md:hidden"
          >
            <nav aria-label="Мобильная навигация" className="mx-auto max-w-6xl px-6 py-4">
              <ul className="space-y-1">
                {NAV.map((item) => (
                  <li key={item.href}>
                    <a
                      href={item.href}
                      onClick={() => setMenuOpen(false)}
                      className="flex h-11 items-center rounded-lg px-3 text-base font-medium text-foreground transition-colors hover:bg-accent"
                    >
                      {item.label}
                    </a>
                  </li>
                ))}
              </ul>
              <div className="mt-4 grid gap-2 border-t border-border pt-4">
                <Button variant="outline" asChild>
                  <Link href="/login">Войти</Link>
                </Button>
                <Button variant="cta" asChild>
                  <Link href="/register">Начать бесплатно</Link>
                </Button>
              </div>
            </nav>
          </div>
        )}
      </header>

      <main>
        <section className="relative overflow-hidden border-b border-border/60">
          <div aria-hidden="true" className="pointer-events-none absolute inset-0 -z-10">
            <div className="lp-grid absolute inset-0" />
            <div className="absolute -top-32 right-0 h-96 w-96 rounded-full bg-primary/15 blur-3xl" />
            <div className="absolute bottom-0 left-1/4 h-72 w-72 rounded-full bg-success/10 blur-3xl" />
          </div>

          <div className="mx-auto grid max-w-6xl items-center gap-14 px-6 py-16 sm:py-20 lg:grid-cols-2 lg:gap-10 lg:py-24">
            <div>
              <div
                className="lp-appear inline-flex items-center gap-2 rounded-full border border-primary/20 bg-primary/10 px-3 py-1 text-xs font-medium text-primary"
                style={delay("0.05s")}
              >
                <HeartPulse className="h-3.5 w-3.5" />
                Личная сводка здоровья
              </div>

              <h1
                className="lp-appear mt-5 font-display text-4xl font-semibold leading-[1.08] tracking-tight text-foreground sm:text-5xl lg:text-6xl"
                style={delay("0.12s")}
              >
                Соберите здоровье в{" "}
                <span className="text-primary">одну понятную сводку.</span>
              </h1>

              <p
                className="lp-appear mt-5 max-w-xl text-base leading-relaxed text-muted-foreground sm:text-lg"
                style={delay("0.2s")}
              >
                Загружайте бланки анализов, проверяйте распознанные показатели и
                следите за отклонениями от референса. В сводку попадает только
                то, что вы подтвердили.
              </p>

              <div
                className="lp-appear mt-7 flex flex-col gap-3 sm:flex-row"
                style={delay("0.28s")}
              >
                <Button variant="cta" size="lg" asChild>
                  <Link href="/register">
                    Начать бесплатно
                    <ArrowRight className="h-4 w-4" />
                  </Link>
                </Button>
                <Button variant="outline" size="lg" asChild>
                  <Link href="/login">Войти</Link>
                </Button>
              </div>

              <p
                className="lp-appear mt-4 text-xs text-muted-foreground"
                style={delay("0.34s")}
              >
                Демо-режим включён по умолчанию — ключи ИИ не нужны.
              </p>

              <ul
                className="lp-appear mt-8 flex flex-wrap gap-x-6 gap-y-2 text-sm text-muted-foreground"
                style={delay("0.4s")}
              >
                {["Ручное подтверждение", "Данные только у вас", "Не заменяет врача"].map(
                  (item) => (
                    <li key={item} className="flex items-center gap-2">
                      <CheckCircle2 className="h-4 w-4 text-success" />
                      {item}
                    </li>
                  ),
                )}
              </ul>
            </div>

            <div className="lp-appear" style={delay("0.3s")}>
              <SummaryPreview />
            </div>
          </div>
        </section>

        <section aria-label="Факты о сервисе" className="border-b border-border/60 bg-card/60">
          <div className="mx-auto grid max-w-6xl grid-cols-1 gap-6 px-6 py-8 sm:grid-cols-2 lg:grid-cols-4">
            {FACTS.map(({ icon: Icon, value, label }) => (
              <div key={label} className="flex items-center gap-3">
                <span className="flex h-10 w-10 flex-none items-center justify-center rounded-lg bg-primary/10 text-primary">
                  <Icon className="h-5 w-5" />
                </span>
                <div className="min-w-0">
                  <p className="truncate text-sm font-semibold text-foreground">
                    {value}
                  </p>
                  <p className="text-xs text-muted-foreground">{label}</p>
                </div>
              </div>
            ))}
          </div>
        </section>

        <section id="features" className="scroll-mt-24 py-16 sm:py-20">
          <div className="mx-auto max-w-6xl px-6">
            <SectionHeading
              eyebrow="Возможности"
              title="Всё, чтобы навести порядок в данных о здоровье"
              text="От загрузки бланка до личной сводки — без ручных таблиц и потерянных файлов."
            />

            <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
              {FEATURES.map(({ icon: Icon, title, text }) => (
                <article
                  key={title}
                  className="surface group p-6 transition-shadow duration-200 hover:shadow-md"
                >
                  <span className="mb-4 flex h-11 w-11 items-center justify-center rounded-xl bg-primary/10 text-primary transition-colors group-hover:bg-primary group-hover:text-primary-foreground">
                    <Icon className="h-5 w-5" />
                  </span>
                  <h3 className="font-display text-lg font-semibold text-foreground">
                    {title}
                  </h3>
                  <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
                    {text}
                  </p>
                </article>
              ))}
            </div>
          </div>
        </section>

        <section
          id="how-it-works"
          className="scroll-mt-24 border-y border-border/60 bg-card/60 py-16 sm:py-20"
        >
          <div className="mx-auto max-w-6xl px-6">
            <SectionHeading
              eyebrow="Как это работает"
              title="Четыре шага до понятной картины"
              text="Вы контролируете каждый показатель: до подтверждения он остаётся черновиком."
            />

            <ol className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
              {STEPS.map((step, index) => (
                <li key={step.title} className="surface relative p-6">
                  <span className="mb-4 flex h-10 w-10 items-center justify-center rounded-full bg-primary/10 font-display text-sm font-semibold text-primary">
                    {index + 1}
                  </span>
                  <h3 className="font-display text-base font-semibold text-foreground">
                    {step.title}
                  </h3>
                  <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
                    {step.text}
                  </p>
                </li>
              ))}
            </ol>
          </div>
        </section>

        <section id="security" className="scroll-mt-24 py-16 sm:py-20">
          <div className="mx-auto grid max-w-6xl gap-10 px-6 lg:grid-cols-2 lg:items-start">
            <div>
              <p className="mb-2 text-sm font-semibold uppercase tracking-wide text-primary">
                Безопасность
              </p>
              <h2 className="font-display text-3xl font-semibold tracking-tight text-foreground sm:text-4xl">
                Данные о здоровье — только ваши
              </h2>
              <p className="mt-4 text-muted-foreground">
                Доступ к записям идёт через подписанную cookie-сессию. Пароли
                хранятся как bcrypt-хеш, а каждая запись привязана к вашему
                аккаунту.
              </p>

              <ul className="mt-6 space-y-4">
                {SECURITY_POINTS.map(({ icon: Icon, text }) => (
                  <li key={text} className="flex items-start gap-3">
                    <span className="mt-0.5 flex h-6 w-6 flex-none items-center justify-center rounded-md bg-success/10 text-success">
                      <Icon className="h-3.5 w-3.5" />
                    </span>
                    <span className="text-sm leading-relaxed text-muted-foreground">
                      {text}
                    </span>
                  </li>
                ))}
              </ul>
            </div>

            <div className="surface p-6 sm:p-8">
              <div className="mb-4 flex items-center gap-2">
                <ShieldCheck className="h-5 w-5 text-primary" />
                <h3 className="font-display text-lg font-semibold text-foreground">
                  Важно понимать
                </h3>
              </div>
              <ul className="space-y-3">
                {NOT_DOING.map((item) => (
                  <li
                    key={item}
                    className="flex items-start gap-2.5 text-sm leading-relaxed text-muted-foreground"
                  >
                    <span
                      aria-hidden="true"
                      className="mt-1.5 h-1.5 w-1.5 flex-none rounded-full bg-warning"
                    />
                    {item}
                  </li>
                ))}
              </ul>
              <p className="mt-6 border-t border-border pt-4 text-xs leading-relaxed text-muted-foreground">
                AI MED — информационный сервис. Он не является медицинским
                изделием и не заменяет консультацию врача.
              </p>
            </div>
          </div>
        </section>

        <section
          id="faq"
          className="scroll-mt-24 border-t border-border/60 bg-card/60 py-16 sm:py-20"
        >
          <div className="mx-auto max-w-3xl px-6">
            <SectionHeading
              eyebrow="Вопросы"
              title="Частые вопросы"
              text="Коротко о том, как сервис работает с вашими данными."
            />

            <div className="divide-y divide-border rounded-xl border border-border bg-card px-5">
              {FAQ.map(({ q, a }) => (
                <details key={q} className="lp-faq group py-4">
                  <summary className="flex cursor-pointer items-center justify-between gap-4 text-sm font-semibold text-foreground transition-colors group-hover:text-primary">
                    {q}
                    <span
                      aria-hidden="true"
                      className="lp-faq-icon flex h-6 w-6 flex-none items-center justify-center rounded-md border border-border text-muted-foreground transition-transform duration-200"
                    >
                      <svg viewBox="0 0 16 16" className="h-3.5 w-3.5" fill="none" stroke="currentColor" strokeWidth="1.8">
                        <path d="M8 3v10M3 8h10" strokeLinecap="round" />
                      </svg>
                    </span>
                  </summary>
                  <p className="mt-2 pr-10 text-sm leading-relaxed text-muted-foreground">
                    {a}
                  </p>
                </details>
              ))}
            </div>
          </div>
        </section>

        <section className="py-16 sm:py-20">
          <div className="mx-auto max-w-6xl px-6">
            <div className="relative overflow-hidden rounded-2xl bg-gradient-to-br from-[#0e7490] to-[#075985] px-6 py-12 text-center text-white sm:px-12 sm:py-16">
              <div
                aria-hidden="true"
                className="pointer-events-none absolute -right-10 -top-10 h-48 w-48 rounded-full bg-white/10 blur-2xl"
              />
              <h2 className="font-display text-3xl font-semibold tracking-tight sm:text-4xl">
                Начните собирать свою сводку здоровья
              </h2>
              <p className="mx-auto mt-4 max-w-xl text-sm leading-relaxed text-white/80 sm:text-base">
                Регистрация занимает минуту. Демо-режим не требует ключей ИИ, а
                показатели попадают в сводку только после вашего подтверждения.
              </p>
              <div className="mt-7 flex flex-col justify-center gap-3 sm:flex-row">
                <Button size="lg" asChild className="bg-white text-[#0e7490] hover:bg-white/90">
                  <Link href="/register">
                    Создать аккаунт
                    <ArrowRight className="h-4 w-4" />
                  </Link>
                </Button>
                <Button
                  size="lg"
                  variant="outline"
                  asChild
                  className="border-white/30 bg-transparent text-white hover:bg-white/10 hover:text-white"
                >
                  <Link href="/login">У меня есть аккаунт</Link>
                </Button>
              </div>
            </div>
          </div>
        </section>
      </main>

      <footer className="border-t border-border bg-card">
        <div className="mx-auto grid max-w-6xl gap-8 px-6 py-10 md:grid-cols-3">
          <div className="space-y-3">
            <Brand />
            <p className="max-w-xs text-sm leading-relaxed text-muted-foreground">
              Единая сводка здоровья: анализы, измерения и история — в одном
              месте.
            </p>
          </div>

          <div className="space-y-3">
            <p className="text-sm font-semibold text-foreground">Важно</p>
            <p className="max-w-xs text-sm leading-relaxed text-muted-foreground">
              Сервис не ставит диагнозы, не назначает лечение и не заменяет
              консультацию врача. Сводка носит информационный характер.
            </p>
          </div>

          <div className="space-y-3 md:text-right">
            <p className="text-sm font-semibold text-foreground">Приватность</p>
            <p className="text-sm leading-relaxed text-muted-foreground md:ml-auto md:max-w-xs">
              Данные привязаны к вашему аккаунту и видны только вам.
            </p>
            <p className="pt-2 text-xs text-muted-foreground">
              © {new Date().getFullYear()} AI MED
            </p>
          </div>
        </div>
      </footer>
    </div>
  );
}
