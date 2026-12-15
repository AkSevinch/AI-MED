import { ShieldCheck } from "lucide-react";
import ThemeToggle from "@/components/custom/ThemeToggle";

function BrandMark({ className }: { className?: string }) {
  return (
    <img
      src="/brand/aivita/icon.png"
      alt=""
      width={40}
      height={40}
      className={className}
    />
  );
}

export default function AuthLayout({
  title,
  subtitle,
  points,
  children,
}: {
  title: string;
  subtitle: string;
  points: string[];
  children: React.ReactNode;
}) {
  return (
    <div className="relative grid min-h-screen lg:grid-cols-[1.05fr_0.95fr]">
      <div className="absolute right-5 top-6 z-20">
        <ThemeToggle />
      </div>

      <div className="ikat-night panel grain relative hidden min-h-screen overflow-hidden rounded-none p-10 text-white lg:flex lg:flex-col lg:justify-between">
        <div className="relative z-[3] flex items-center gap-3">
          <BrandMark className="h-11 w-11 rounded-[14px]" />
          <div className="leading-tight">
            <p className="text-lg font-black tracking-[0.16em]">AI MED</p>
            <p className="text-xs text-white/55">агент здоровья</p>
          </div>
        </div>

        <div className="relative z-[3] max-w-md space-y-7">
          <h2 className="text-4xl font-black leading-[1.08] tracking-[-0.035em]">
            {title}
          </h2>
          <ul className="space-y-3.5">
            {points.map((p) => (
              <li key={p} className="flex items-start gap-3 text-sm text-white/72">
                <ShieldCheck className="mt-0.5 h-4 w-4 flex-shrink-0 text-[#d69aa0]" />
                <span className="leading-relaxed">{p}</span>
              </li>
            ))}
          </ul>
        </div>

        <div className="relative z-[3] flex items-end justify-between gap-6">
          <p className="max-w-xs text-xs leading-relaxed text-white/40">
            Не заменяет врача.
          </p>
          <img
            src="/brand/aivita/mascot.jpg"
            alt=""
            width={180}
            height={180}
            className="h-32 w-32 rounded-[2rem] object-cover object-[50%_20%] shadow-[0_0_0_1px_rgba(255,255,255,.12)]"
          />
        </div>

        <img
          src="/brand/aivita/silk-ribbon.png"
          alt=""
          aria-hidden="true"
          className="silk-ribbon-bottom"
        />
      </div>

      <div className="flex items-center justify-center bg-background px-5 py-12 sm:px-10">
        <div className="w-full max-w-md">
          <div className="mb-8 flex items-center gap-3 lg:hidden">
            <BrandMark className="h-11 w-11 rounded-[14px]" />
            <div className="leading-tight">
              <p className="text-lg font-black tracking-[0.16em] text-foreground">
                AI MED
              </p>
              <p className="text-xs text-muted-foreground">{subtitle}</p>
            </div>
          </div>
          <div className="surface grain p-6 sm:p-8">{children}</div>
        </div>
      </div>
    </div>
  );
}
