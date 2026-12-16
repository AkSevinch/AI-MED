"use client";

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from "@/components/ui/sidebar";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import {
  LayoutDashboard,
  FlaskConical,
  HeartPulse,
  Stethoscope,
  UserRound,
  LogOut,
} from "lucide-react";
import { useAuth } from "@/components/custom/AuthGate";

const NAV = [
  { href: "/", label: "Обзор", icon: LayoutDashboard },
  { href: "/summary", label: "Сводка", icon: HeartPulse },
  { href: "/doctor-summary", label: "Для врача", icon: Stethoscope },
  { href: "/analysis", label: "Анализы", icon: FlaskConical },
  { href: "/profile", label: "Профиль здоровья", icon: UserRound },
];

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

export function AppSidebar() {
  const pathname = usePathname();
  const router = useRouter();
  const { me } = useAuth();

  const handleLogout = async () => {
    try {
      await fetch("/api/auth/logout", {
        method: "POST",
        credentials: "include",
      });
    } catch {}
    router.replace("/login");
  };

  return (
    <Sidebar className="sidebar-ikat border-r border-sidebar-border/70">
      <SidebarHeader className="p-3">
        <Link
          href="/"
          className="flex items-center gap-3 rounded-2xl px-2 py-2 transition-colors hover:bg-white/5"
        >
          <BrandMark className="h-10 w-10 flex-shrink-0 rounded-[13px]" />
          <div className="leading-tight">
            <p className="font-display text-[0.95rem] font-black tracking-[0.16em] text-sidebar-foreground">
              AI MED
            </p>
            <p className="text-xs text-sidebar-foreground/55">
              агент здоровья
            </p>
          </div>
        </Link>
      </SidebarHeader>

      <SidebarContent className="px-2">
        <SidebarGroup>
          <SidebarGroupLabel className="text-[0.68rem] font-black uppercase tracking-[0.16em] text-sidebar-foreground/45">
            Навигация
          </SidebarGroupLabel>
          <SidebarMenu>
            {NAV.map((item) => {
              const Icon = item.icon;
              const active = pathname === item.href;
              return (
                <SidebarMenuItem key={item.href}>
                  <SidebarMenuButton
                    asChild
                    isActive={active}
                    className={
                      active
                        ? "h-10 rounded-full bg-[#a86a72] px-3 font-extrabold text-white shadow-[inset_0_1px_0_rgba(255,255,255,.2)] hover:bg-[#b8757d] hover:text-white data-[active=true]:bg-[#a86a72] data-[active=true]:text-white data-[active=true]:font-extrabold"
                        : "h-10 rounded-full px-3 text-sidebar-foreground/82 hover:bg-white/7 hover:text-white"
                    }
                  >
                    <Link href={item.href}>
                      <Icon className="h-[1.15rem] w-[1.15rem]" />
                      <span>{item.label}</span>
                    </Link>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              );
            })}
          </SidebarMenu>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter className="p-3">
        <div className="rounded-[1.25rem] border border-white/10 bg-white/[0.045] p-3">
          <p className="truncate text-xs font-bold text-sidebar-foreground">
            {me?.email ?? "Гость"}
          </p>
          <p className="text-[0.7rem] text-sidebar-foreground/50">Пациент</p>
          <button
            type="button"
            onClick={handleLogout}
            className="mt-3 flex w-full cursor-pointer items-center justify-center gap-2 rounded-full border border-white/10 bg-white/[0.055] px-3 py-2 text-xs font-bold text-sidebar-foreground/70 transition-colors duration-200 hover:border-[#d69aa0]/40 hover:text-white"
          >
            <LogOut className="h-3.5 w-3.5" />
            Выйти
          </button>
        </div>
      </SidebarFooter>
    </Sidebar>
  );
}
