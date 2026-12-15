"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import {
  ArrowRight,
  ClipboardCheck,
  FileCheck2,
  FileText,
  Lock,
  Menu,
  Play,
  Pause,
  ShieldCheck,
  Sparkles,
  Upload,
  UserCheck,
  X,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import ThemeToggle from "@/components/custom/ThemeToggle";
import Footer from "@/components/custom/Footer";
import "./landing.css";

const NAV = [
  { label: "Возможности", href: "#features" },
  { label: "Как это работает", href: "#how-it-works" },
  { label: "Вопросы", href: "#faq" },
];

const PROMO = [
  {
    label: "Анализы",
    title: "Анализы в одной сводке",
    cta: "Начать",
    href: "/register",
    image: "/brand/aivita/mascot.jpg",
    imageAlt: "AI MED",
    tone: "clay",
  },
  {
    label: "Распознавание",
    title: "Распознавание с проверкой",
    cta: "Загрузить бланк",
    href: "/register",
    image: "/brand/aivita/healthy-plate.svg",
    imageAlt: "",
    tone: "green",
  },
  {
    label: "Приватность",
    title: "Только ваши данные",
    cta: "Создать аккаунт",
    href: "/register",
    image: "/brand/aivita/khan-atlas.jpg",
    imageAlt: "",
    tone: "navy",
  },
];

const FEATURES = [
  {
    icon: Upload,
    title: "Загрузка",
    text: "PDF, фото или DOCX.",
  },
  {
    icon: Sparkles,
    title: "Распознавание",
    text: "Показатели, единицы, референсы.",
  },
  {
    icon: ClipboardCheck,
    title: "Проверка",
    text: "Вы подтверждаете каждое значение.",
  },
  {
    icon: FileText,
    title: "Сводка",
    text: "История и отклонения в одном месте.",
  },
];

const STEPS = [
  { title: "Создайте аккаунт" },
  { title: "Загрузите бланк" },
  { title: "Подтвердите показатели" },
];

const SAFETY = [
  {
    icon: UserCheck,
    title: "Ручное подтверждение",
  },
  {
    icon: Lock,
    title: "Только ваши данные",
  },
  {
    icon: ShieldCheck,
    title: "Без диагнозов",
  },
];

const FAQ = [
  {
    q: "AI MED заменяет врача?",
    a: "Нет. Это информационный сервис.",
  },
  {
    q: "Какие файлы можно загрузить?",
    a: "PDF, JPG, PNG и DOCX.",
  },
  {
    q: "Можно ли исправить показатели?",
    a: "Да, до подтверждения.",
  },
  {
    q: "Кто видит мои данные?",
    a: "Только вы.",
  },
];

function Brand() {
  return (
    <Link href="#top" className="flex items-center gap-3" aria-label="AI MED">
      <img
        src="/brand/aivita/icon.png"
        alt=""
        width={42}
        height={42}
        className="h-[42px] w-[42px] rounded-[13px]"
      />
      <span className="text-[1.15rem] font-black tracking-[0.16em] text-foreground">
        AI MED
      </span>
    </Link>
  );
}

function ChatPhone() {
  return (
    <div className="chat-phone" aria-label="Пример диалога с AI MED">
      <div className="chat-phone-head">
        <img
          src="/brand/aivita/mascot-128.jpg"
          alt=""
          width={128}
          height={128}
        />
        <div>
          <b>AI MED</b>
          <span>на связи</span>
        </div>
      </div>
      <div className="chat-phone-body">
        <div className="chat-me">
          Что значит «холестерин ЛПНП 4,1»?
        </div>
        <div className="chat-row">
          <img
            src="/brand/aivita/mascot-128.jpg"
            alt=""
            width={128}
            height={128}
          />
          <div className="chat-ai">
            Референс до 3,4 ммоль/л. Значение выше нормы.
            Это не диагноз. Обсудите результат с врачом.
          </div>
        </div>
        <div className="chat-row">
          <img
            src="/brand/aivita/mascot-128.jpg"
            alt=""
            width={128}
            height={128}
          />
          <div className="chat-ai warn">
            При боли в груди, одышке или слабости обратитесь за помощью.
          </div>
        </div>
      </div>
      <div className="chat-input">
        <span>Спросите о здоровье…</span>
        <i />
      </div>
    </div>
  );
}

export default function Landing() {
  const [menuOpen, setMenuOpen] = useState(false);
  const [slide, setSlide] = useState(0);
  const [paused, setPaused] = useState(false);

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
    const mq = window.matchMedia("(min-width: 900px)");
    const onChange = () => {
      if (mq.matches) setMenuOpen(false);
    };
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, []);

  useEffect(() => {
    if (paused) return;
    const id = window.setInterval(
      () => setSlide((i) => (i + 1) % PROMO.length),
      7000,
    );
    return () => window.clearInterval(id);
  }, [paused]);

  return (
    <div id="top" className="lp min-h-screen bg-background text-foreground">
      <header className="lp-header">
        <div className="mx-auto flex h-[4.75rem] max-w-[1440px] items-center justify-between gap-4 px-4 sm:px-6 lg:px-10">
          <Brand />

          <nav aria-label="Основная навигация" className="hidden xl:block">
            <ul className="flex items-center gap-7">
              {NAV.map((item) => (
                <li key={item.href}>
                  <a
                    href={item.href}
                    className="text-sm font-extrabold text-foreground/72 transition-colors hover:text-primary"
                  >
                    {item.label}
                  </a>
                </li>
              ))}
            </ul>
          </nav>

          <div className="hidden items-center gap-2.5 xl:flex">
            <ThemeToggle />
            <Button variant="ghost" asChild>
              <Link href="/login">Войти</Link>
            </Button>
            <Button asChild>
              <Link href="/register">
                Начать
                <ArrowRight className="h-4 w-4" />
              </Link>
            </Button>
          </div>

          <div className="flex items-center gap-2 xl:hidden">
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
            className="border-t border-border/60 bg-background/95 backdrop-blur-xl xl:hidden"
          >
            <nav aria-label="Мобильная навигация" className="px-4 py-4">
              <ul className="space-y-1">
                {NAV.map((item) => (
                  <li key={item.href}>
                    <a
                      href={item.href}
                      onClick={() => setMenuOpen(false)}
                      className="flex h-11 items-center rounded-full px-4 text-base font-extrabold text-foreground transition-colors hover:bg-accent"
                    >
                      {item.label}
                    </a>
                  </li>
                ))}
              </ul>
              <div className="mt-4 grid gap-2 border-t border-border/60 pt-4">
                <Button variant="outline" asChild>
                  <Link href="/login">Войти</Link>
                </Button>
                <Button asChild>
                  <Link href="/register">Начать</Link>
                </Button>
              </div>
            </nav>
          </div>
        )}
      </header>

      <main>
        <section className="px-3 pt-4 sm:px-6 lg:px-10">
          <div className="tile grain promo-tray mx-auto max-w-[1440px] p-2.5 sm:p-3.5">
            <div className="well promo-screen">
              {PROMO.map((item, i) => (
                <article
                  key={item.label}
                  className={`promo-slide ${i === slide ? "is-on" : ""} promo-${item.tone}`}
                  aria-hidden={i !== slide}
                >
                  <div className="promo-art">
                    <img src={item.image} alt={item.imageAlt} />
                  </div>
                  <div className="promo-copy">
                    <h2>{item.title}</h2>
                    <Link href={item.href} className="promo-cta">
                      {item.cta}
                      <ArrowRight className="h-4 w-4" />
                    </Link>
                  </div>
                </article>
              ))}

              <button
                type="button"
                className="promo-arrow prev"
                aria-label="Предыдущий слайд"
                onClick={() =>
                  setSlide((i) => (i - 1 + PROMO.length) % PROMO.length)
                }
              >
                <span aria-hidden="true">‹</span>
              </button>
              <button
                type="button"
                className="promo-arrow next"
                aria-label="Следующий слайд"
                onClick={() => setSlide((i) => (i + 1) % PROMO.length)}
              >
                <span aria-hidden="true">›</span>
              </button>

              <div className="promo-bar">
                <div className="promo-dots" role="tablist" aria-label="Слайды">
                  {PROMO.map((item, i) => (
                    <button
                      key={item.label}
                      type="button"
                      role="tab"
                      aria-selected={i === slide}
                      aria-label={item.label}
                      className={i === slide ? "on" : ""}
                      onClick={() => setSlide(i)}
                    >
                      <i />
                    </button>
                  ))}
                </div>
                <button
                  type="button"
                  className="promo-pause"
                  aria-label={paused ? "Продолжить слайды" : "Пауза"}
                  onClick={() => setPaused((v) => !v)}
                >
                  {paused ? <Play className="h-3.5 w-3.5" /> : <Pause className="h-3.5 w-3.5" />}
                </button>
              </div>
            </div>
          </div>
        </section>

        <section className="hero-intro mx-auto grid max-w-[1440px] items-center gap-10 px-4 py-14 sm:px-6 lg:grid-cols-[1.02fr_0.98fr] lg:gap-16 lg:px-10 lg:py-20">
          <div>
            <h1 className="title-display">
              AI MED
              <br />
              <span className="serif-accent">помощник по анализам</span>
            </h1>
            <p className="copy-soft mt-6 max-w-xl">
              Загрузите бланк. Соберу показатели и покажу отклонения.
            </p>
            <div className="mt-8">
              <Button size="lg" asChild>
                <Link href="/register">
                  Начать
                  <ArrowRight className="h-4 w-4" />
                </Link>
              </Button>
            </div>
          </div>

          <div className="hero-visual">
            <div className="hero-portrait panel grain">
              <img
                src="/brand/aivita/mascot.jpg"
                alt="AI MED"
                width={1024}
                height={1024}
                className="hero-portrait-img"
              />
            </div>
          </div>
        </section>

        <section id="assistant" className="px-4 pb-4 sm:px-6 lg:px-10">
          <div className="ikat-night panel grain mx-auto flex max-w-[1440px] flex-col gap-10 px-6 py-10 sm:px-10 lg:flex-row lg:items-center lg:gap-14 lg:px-14 lg:py-14">
            <div className="flex-1">
              <h2 className="title-section text-white">
                Простые ответы{" "}
                <span className="serif-accent">по вашим данным</span>
              </h2>
              <p className="mt-5 max-w-2xl text-[1.05rem] leading-relaxed text-white/72">
                Разберу показатели и подскажу, что обсудить с врачом.
              </p>
              <Button size="lg" className="mt-7" asChild>
                <Link href="/register">
                  Спросить AI MED
                  <ArrowRight className="h-4 w-4" />
                </Link>
              </Button>
            </div>
            <ChatPhone />
          </div>
        </section>

        <section id="features" className="px-4 py-14 sm:px-6 lg:px-10 lg:py-20">
          <div className="tile grain mx-auto max-w-[1440px] p-5 sm:p-8 lg:p-12">
            <h2 className="title-section max-w-4xl">
              Что AI MED делает{" "}
              <span className="serif-accent">для вас</span>
            </h2>

            <div className="hooks-grid mt-8">
              {FEATURES.map(({ icon: Icon, title, text }) => (
                <article key={title} className="hook-card">
                  <span className="hook-icon well">
                    <Icon className="h-5 w-5" />
                  </span>
                  <h3>{title}</h3>
                  <p>{text}</p>
                </article>
              ))}
            </div>
          </div>
        </section>

        <section
          id="how-it-works"
          className="px-4 pb-14 sm:px-6 lg:px-10 lg:pb-20"
        >
          <div className="tile grain mx-auto flex max-w-[1440px] flex-col items-center gap-8 p-6 sm:p-9 lg:flex-row lg:gap-14 lg:p-12">
            <div className="flex-1">
              <h2 className="title-section">
                Три шага{" "}
                <span className="serif-accent serif-accent-green">до сводки</span>
              </h2>
              <ol className="steps-list mt-6">
                {STEPS.map((step, index) => (
                  <li key={step.title}>
                    <span className="step-num">{index + 1}</span>
                    <div>
                      <h3>{step.title}</h3>
                    </div>
                  </li>
                ))}
              </ol>
            </div>
            <div className="nutrition-art">
              <img
                src="/brand/aivita/healthy-plate.svg"
                alt="Иллюстрация здоровья: тарелка, вода и полезные продукты"
                width={520}
                height={440}
              />
            </div>
          </div>
        </section>

        <section id="security" className="px-4 pb-14 sm:px-6 lg:px-10 lg:pb-20">
          <div className="ikat-night panel grain mx-auto max-w-[1440px] px-6 py-10 sm:px-10 lg:px-14 lg:py-14">
            <h2 className="title-section max-w-3xl text-white">
              Данные остаются{" "}
              <span className="serif-accent">вашими</span>
            </h2>
            <div className="mt-8 grid gap-3 sm:grid-cols-3">
              {SAFETY.map(({ icon: Icon, title }) => (
                <div
                  key={title}
                  className="rounded-[1.35rem] border border-white/10 bg-[#17142e]/55 p-5 shadow-[inset_0_1px_0_rgba(255,255,255,.08)]"
                >
                  <Icon className="h-5 w-5 text-[#d69aa0]" />
                  <h3 className="mt-4 text-base font-extrabold text-white">
                    {title}
                  </h3>
                </div>
              ))}
            </div>
          </div>
        </section>

        <section id="faq" className="px-4 pb-14 sm:px-6 lg:px-10 lg:pb-20">
          <div className="mx-auto max-w-4xl">
            <h2 className="title-section">
              Частые вопросы
            </h2>
            <div className="faq-list mt-7">
              {FAQ.map(({ q, a }, i) => (
                <details key={q} className="lp-faq tile" open={i === 0}>
                  <summary>
                    {q}
                    <span aria-hidden="true">
                      <svg viewBox="0 0 24 24" fill="none">
                        <path
                          d="M6 9l6 6 6-6"
                          stroke="currentColor"
                          strokeWidth="2.4"
                          strokeLinecap="round"
                          strokeLinejoin="round"
                        />
                      </svg>
                    </span>
                  </summary>
                  <p>{a}</p>
                </details>
              ))}
            </div>
          </div>
        </section>

        <section className="px-4 pb-16 sm:px-6 lg:px-10 lg:pb-20">
          <div className="clay-cta mx-auto flex max-w-[1440px] flex-col gap-6 overflow-hidden p-7 sm:p-10 lg:flex-row lg:items-center lg:justify-between lg:p-12">
            <div className="flex items-center gap-5">
              <img
                src="/brand/aivita/mascot-128.jpg"
                alt=""
                width={128}
                height={128}
                className="hidden h-20 w-20 rounded-[1.6rem] object-cover object-[50%_18%] shadow-[0_0_0_1px_rgba(255,255,255,.25)] sm:block"
              />
              <div>
                <h2 className="text-3xl font-black tracking-[-0.03em] text-white sm:text-4xl">
                  Соберите здоровье в{" "}
                  <span className="serif-accent serif-accent-on-clay">одну сводку</span>
                </h2>
              </div>
            </div>
            <Button
              size="lg"
              asChild
              className="bg-white text-[#8c555c] hover:bg-white/90"
            >
              <Link href="/register">
                Создать аккаунт
                <ArrowRight className="h-4 w-4" />
              </Link>
            </Button>
          </div>
        </section>
      </main>

      <Footer />
    </div>
  );
}
