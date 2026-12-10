"use client";

import type { ReactNode } from "react";
import { Link, usePathname } from "@/i18n/navigation";
import styles from "./Header.module.css";

type Props = {
  href: string;
  children: ReactNode;
};

// Link of the main navigation; the link of the current section is highlighted, as in the prototype.
export function NavLink({ href, children }: Props) {
  const pathname = usePathname();
  const active = pathname === href || pathname.startsWith(`${href}/`);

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
