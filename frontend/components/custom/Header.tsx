"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { SidebarTrigger } from "@/components/ui/sidebar";
import ThemeToggle from "@/components/custom/ThemeToggle";

type Me = {
  authenticated: boolean;
  email?: string;
};

const Header: React.FC = () => {
  const [me, setMe] = useState<Me>({ authenticated: false });

  useEffect(() => {
    fetch("/api/auth/me", { credentials: "include" })
      .then((r) => r.json())
      .then((data) => setMe(data))
      .catch(() => setMe({ authenticated: false }));
  }, []);

  const initials = me.email ? me.email.slice(0, 2).toUpperCase() : "??";

  return (
    <header className="sticky top-0 z-30 flex h-[4.5rem] items-center justify-between gap-4 border-b border-border/55 bg-background/78 px-4 backdrop-blur-xl sm:px-6">
      <div className="flex items-center gap-3">
        <SidebarTrigger className="rounded-full md:hidden" />
      </div>

      <div className="flex items-center gap-3">
        <ThemeToggle />
        <Link
          href="/profile"
          className="flex items-center gap-3 rounded-full bg-white/45 py-1.5 pl-1.5 pr-4 shadow-[inset_0_0_0_1px_rgba(150,134,116,.16)] transition-colors hover:bg-white/70 dark:bg-white/[0.06] dark:shadow-[inset_0_0_0_1px_rgba(255,255,255,.1)] dark:hover:bg-white/[0.1]"
        >
          <Avatar className="h-8 w-8">
            <AvatarFallback className="bg-[#a86a72] text-xs font-extrabold text-white">
              {initials}
            </AvatarFallback>
          </Avatar>
          <div className="hidden max-w-[180px] leading-tight sm:block">
            <p className="truncate text-sm font-extrabold text-foreground">
              {me.email ?? "Гость"}
            </p>
            <p className="text-[0.7rem] text-muted-foreground">Пациент</p>
          </div>
        </Link>
      </div>
    </header>
  );
};

export default Header;
