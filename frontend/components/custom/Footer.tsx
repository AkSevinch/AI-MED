import Link from "next/link";

const Footer: React.FC = () => {
  return (
    <footer className="px-4 pb-7 pt-10 sm:px-6">
      <div className="ikat-night panel grain relative mx-auto max-w-[1440px] overflow-hidden px-6 py-7 sm:px-9">
        <img
          src="/brand/aivita/silk-ribbon.png"
          alt=""
          aria-hidden="true"
          className="silk-ribbon-bottom"
        />
        <div className="relative z-[3] flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <Link href="/" className="flex items-center gap-3">
            <img
              src="/brand/aivita/icon.png"
              alt=""
              width={36}
              height={36}
              className="h-9 w-9 rounded-[12px]"
            />
            <span className="text-base font-black tracking-[0.16em] text-white">
              AI MED
            </span>
          </Link>
          <p className="text-sm leading-relaxed text-white/55">
            Информационный сервис. Не заменяет врача.
          </p>
          <p className="text-xs font-bold text-white/35">
            © {new Date().getFullYear()} AI MED
          </p>
        </div>
      </div>
    </footer>
  );
};

export default Footer;
