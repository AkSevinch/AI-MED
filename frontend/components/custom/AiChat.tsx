"use client";

import { useEffect, useRef, useState } from "react";
import { Send, Sparkles, Bot, User, AlertTriangle, ShieldCheck } from "lucide-react";
import { api, type ChatMessage, type ChatResponse } from "@/lib/api";

const SUGGESTIONS = [
  "Что вне нормы?",
  "Что обсудить с врачом?",
  "Объясни показатели",
];

export function AiChat({ className }: { className?: string }) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState("");
  const [busy, setBusy] = useState(false);
  const scrollRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    scrollRef.current?.scrollTo({
      top: scrollRef.current.scrollHeight,
      behavior: "smooth",
    });
  }, [messages, busy]);

  const send = async (text: string) => {
    const question = text.trim();
    if (!question || busy) return;

    const history = messages
      .filter((m) => !m.content.startsWith("__error__"))
      .map((m) => ({
        role: m.role,
        content: m.content.startsWith("__redflag__")
          ? m.content.slice("__redflag__".length)
          : m.content,
      }))
      .slice(-10);
    setMessages((prev) => [...prev, { role: "user", content: question }]);
    setInput("");
    setBusy(true);

    try {
      const res = await api.post<ChatResponse>("/api/chat", {
        question,
        history,
      });
      setMessages((prev) => [
        ...prev,
        {
          role: "assistant",
          content: res.red_flag ? `__redflag__${res.answer}` : res.answer,
        },
      ]);
    } catch (e) {
      const message = e instanceof Error ? e.message : "Не удалось получить ответ";
      setMessages((prev) => [
        ...prev,
        { role: "assistant", content: `__error__${message}` },
      ]);
    } finally {
      setBusy(false);
    }
  };

  const empty = messages.length === 0;

  return (
    <div className={`surface grain flex flex-col overflow-hidden ${className ?? ""}`}>
      <div className="flex items-center gap-2.5 border-b border-border/50 bg-[#f0e8de]/45 px-5 py-4 dark:bg-white/[0.03]">
        <span className="well flex h-10 w-10 items-center justify-center rounded-2xl bg-primary/10">
          <Bot className="h-4 w-4 text-primary" />
        </span>
        <div>
          <h2 className="font-display text-lg font-black tracking-[-0.02em] text-foreground">
            ИИ-ассистент
          </h2>
          <p className="text-xs font-bold text-muted-foreground">
            Только по вашим данным
          </p>
        </div>
      </div>

      <div
        ref={scrollRef}
        className="hide-scrollbar flex-1 space-y-4 overflow-y-auto px-5 py-4"
      >
        {empty && (
          <div className="flex flex-col items-center gap-4 py-6 text-center">
            <span className="well flex h-14 w-14 items-center justify-center rounded-full bg-primary/10">
              <Sparkles className="h-5 w-5 text-primary" />
            </span>
            <p className="max-w-sm text-sm text-muted-foreground">
              Спросите о показателях или отклонениях.
            </p>
            <div className="flex flex-wrap justify-center gap-2">
              {SUGGESTIONS.map((s) => (
                <button
                  key={s}
                  type="button"
                  onClick={() => void send(s)}
                  className="cursor-pointer rounded-full bg-white/55 px-3.5 py-2 text-xs font-extrabold text-foreground shadow-[inset_0_0_0_1px_rgba(150,134,116,.16)] transition-colors hover:bg-white/85 dark:bg-white/[0.05] dark:hover:bg-white/[0.08]"
                >
                  {s}
                </button>
              ))}
            </div>
          </div>
        )}

        {messages.map((m, i) => {
          const isError = m.content.startsWith("__error__");
          const isRedFlag = m.content.startsWith("__redflag__");
          const text = isError
            ? m.content.slice("__error__".length)
            : isRedFlag
              ? m.content.slice("__redflag__".length)
              : m.content;
          const isUser = m.role === "user";
          return (
            <div
              key={i}
              className={`flex gap-2.5 ${isUser ? "flex-row-reverse" : ""}`}
            >
              <span
                className={`flex h-7 w-7 flex-shrink-0 items-center justify-center rounded-lg ${
                  isUser ? "bg-muted" : "bg-primary/10"
                }`}
              >
                {isUser ? (
                  <User className="h-3.5 w-3.5 text-muted-foreground" />
                ) : (
                  <Bot className="h-3.5 w-3.5 text-primary" />
                )}
              </span>
              <div
                className={`max-w-[82%] rounded-2xl px-4 py-2.5 text-sm leading-relaxed ${
                  isUser
                    ? "bg-primary text-primary-foreground"
                    : isRedFlag
                      ? "border border-destructive/30 bg-destructive/10 text-destructive"
                      : isError
                        ? "border border-warning/25 bg-warning/10 text-warning"
                        : "bg-[#f0e8de]/70 font-medium text-foreground shadow-[inset_0_0_0_1px_rgba(150,134,116,.12)] dark:bg-white/[0.06]"
                }`}
              >
                {(isError || isRedFlag) && (
                  <span className="mb-1 flex items-center gap-1.5 text-xs font-medium">
                    <AlertTriangle className="h-3.5 w-3.5" />
                    {isRedFlag ? "Срочно" : "ИИ недоступен"}
                  </span>
                )}
                <p className="whitespace-pre-line">{text}</p>
              </div>
            </div>
          );
        })}

        {busy && (
          <div className="flex gap-2.5">
            <span className="flex h-7 w-7 flex-shrink-0 items-center justify-center rounded-lg bg-primary/10">
              <Bot className="h-3.5 w-3.5 text-primary" />
            </span>
            <div className="flex items-center gap-1 rounded-2xl bg-[#f0e8de]/70 px-4 py-3 dark:bg-white/[0.06]">
              <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-muted-foreground [animation-delay:-0.3s]" />
              <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-muted-foreground [animation-delay:-0.15s]" />
              <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-muted-foreground" />
            </div>
          </div>
        )}
      </div>

      <form
        onSubmit={(e) => {
          e.preventDefault();
          void send(input);
        }}
        className="border-t border-border/50 p-3"
      >
        <div className="flex items-end gap-2">
          <textarea
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                void send(input);
              }
            }}
            rows={1}
            placeholder="Задайте вопрос о своём здоровье…"
            className="max-h-32 min-h-[2.75rem] flex-1 resize-none rounded-2xl bg-[#f0e8de]/70 px-3.5 py-3 text-sm text-foreground outline-none shadow-[inset_0_0_0_1px_rgba(150,134,116,.18)] transition-shadow placeholder:text-muted-foreground focus:ring-2 focus:ring-ring/35 dark:bg-white/[0.05]"
          />
          <button
            type="submit"
            disabled={busy || !input.trim()}
            className="flex h-11 w-11 flex-shrink-0 cursor-pointer items-center justify-center rounded-full bg-[#A86A72] text-white shadow-[0_10px_20px_-12px_rgba(42,37,64,.8)] transition-transform hover:-translate-y-0.5 disabled:cursor-default disabled:opacity-50"
            aria-label="Отправить"
          >
            <Send className="h-4 w-4" />
          </button>
        </div>
        <p className="mt-2 flex items-center gap-1.5 text-[0.68rem] font-bold leading-relaxed text-muted-foreground">
          <ShieldCheck className="h-3 w-3 text-success" />
          Не диагноз и не лечение. При тревожных симптомах звоните 103.
        </p>
      </form>
    </div>
  );
}
