"use client";

import type { ReactNode } from "react";
import { Link, usePathname } from "@/i18n/navigation";
import styles from "./Header.module.css";

type Props = {
  href: string;
  // Another section that belongs to this link.
  also?: string;
  children: ReactNode;
};

// Link of the main navigation; the link of the current section is highlighted, as in the prototype.
export function NavLink({ href, also, children }: Props) {
  const pathname = usePathname();
  const active = [href, also].some((path) => path && (pathname === path || pathname.startsWith(`${path}/`)));

  return (
    <Link
      href={href}
      aria-current={active ? "page" : undefined}
      className={active ? `${styles.navLink} ${styles.navLinkActive}` : styles.navLink}
    >
      {children}
    </Link>
  );
}
