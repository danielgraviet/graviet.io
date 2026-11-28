"use client";

import { useRouter } from "next/navigation";
import Link from "next/link";
import type { MouseEvent, ReactNode } from "react";

type ViewTransitionDocument = Document & {
  startViewTransition?: (callback: () => void) => unknown;
};

export default function BlogPostLink({
  href,
  className,
  children,
  ariaLabel,
}: {
  href: string;
  className: string;
  children: ReactNode;
  ariaLabel?: string;
}) {
  const router = useRouter();

  function handleClick(event: MouseEvent<HTMLAnchorElement>) {
    if (
      event.defaultPrevented ||
      event.button !== 0 ||
      event.metaKey ||
      event.ctrlKey ||
      event.shiftKey ||
      event.altKey
    ) {
      return;
    }

    const transitionDocument = document as ViewTransitionDocument;
    if (!transitionDocument.startViewTransition) return;

    event.preventDefault();
    const navigate = () => router.push(href);

    try {
      transitionDocument.startViewTransition(navigate);
    } catch {
      navigate();
    }
  }

  return (
    <Link href={href} className={className} aria-label={ariaLabel} onClick={handleClick}>
      {children}
    </Link>
  );
}
