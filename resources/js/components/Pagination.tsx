import { Link } from '@inertiajs/react';

import type { Paginator } from '../types/pagination';

const linkClass = 'rounded-md border border-zinc-700 px-3 py-1.5 hover:bg-zinc-800';
const disabledClass = 'rounded-md border border-zinc-800 px-3 py-1.5 text-zinc-600';

export default function Pagination<T>({ paginator }: { paginator: Paginator<T> }) {
    if (paginator.last_page <= 1) {
        return null;
    }

    // 先頭と末尾は前後のページへのリンクで、ラベルが英語のため自前で描画する
    const pages = paginator.links.slice(1, -1);

    return (
        <nav aria-label="ページ" className="flex flex-wrap items-center justify-center gap-1 text-sm">
            {paginator.prev_page_url ? (
                <Link href={paginator.prev_page_url} preserveState className={linkClass}>
                    前へ
                </Link>
            ) : (
                <span className={disabledClass}>前へ</span>
            )}
            {pages.map((link, index) =>
                link.url ? (
                    <Link
                        key={index}
                        href={link.url}
                        preserveState
                        aria-current={link.active ? 'page' : undefined}
                        className={`${linkClass} aria-[current=page]:bg-zinc-100 aria-[current=page]:text-zinc-900`}
                    >
                        {link.label}
                    </Link>
                ) : (
                    <span key={index} className="px-2 text-zinc-500">
                        {link.label}
                    </span>
                ),
            )}
            {paginator.next_page_url ? (
                <Link href={paginator.next_page_url} preserveState className={linkClass}>
                    次へ
                </Link>
            ) : (
                <span className={disabledClass}>次へ</span>
            )}
        </nav>
    );
}
